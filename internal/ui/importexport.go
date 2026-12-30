package ui

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fynestorage "fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"mfa_reader/internal/model"
	"mfa_reader/internal/qrscan"
	"mfa_reader/internal/storage"
)

// 截图导入的等待策略：窗口隐藏后等待一次合成器刷新，失败再重试两次。
const (
	captureHideDelay  = 250 * time.Millisecond
	captureRetryDelay = 200 * time.Millisecond
	captureAttempts   = 3
)

func showImportDialog(ctx *appContext) {
	area := widget.NewMultiLineEntry()
	area.SetPlaceHolder("粘贴 otpauth:// 链接，或明文 JSON 数组")
	area.Wrapping = fyne.TextWrapWord

	var d dialog.Dialog

	doImportText := func(text string) {
		accs, err := storage.ParseImportText(text)
		if err != nil {
			dialog.NewInformation("导入失败", err.Error(), ctx.window).Show()
			return
		}
		finishImport(ctx, d, accs)
	}

	pasteBtn := widget.NewButton("导入文本", func() {
		doImportText(area.Text)
	})
	pasteBtn.Importance = widget.HighImportance

	fileBtn := widget.NewButton("从图片导入二维码", func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			// 解码在后台做：大图上的 TRY_HARDER 会卡几秒，不能占着 UI 线程。
			go func() {
				defer rc.Close()
				text, decErr := qrscan.FromReader(rc)
				fyne.Do(func() {
					// 文件解码在后台进行，窗口可能已在此期间关闭。
					// 丢弃迟到结果，避免退出后弹窗或继续写入数据。
					if ctx.closed.Load() {
						return
					}
					if decErr != nil {
						dialog.NewInformation("导入失败", decErr.Error(), ctx.window).Show()
						return
					}
					accs, parseErr := storage.ParseQRText(text)
					if parseErr != nil {
						dialog.NewInformation("导入失败", parseErr.Error(), ctx.window).Show()
						return
					}
					finishImport(ctx, d, accs)
				})
			}()
		}, ctx.window)
		fd.SetFilter(fynestorage.NewExtensionFileFilter([]string{".png", ".jpg", ".jpeg", ".bmp", ".gif"}))
		fd.Show()
	})

	shotBtn := widget.NewButton("从屏幕截图导入二维码", func() {
		d.Hide()
		ctx.startCapture(qrscan.FromDisplays, ctx.importCapture)
	})

	bakBtn := widget.NewButton("从 JSON 备份导入", func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			path := rc.URI().Path()
			rc.Close()
			accs, err := storage.LoadBackup(path)
			if err != nil {
				dialog.NewInformation("导入失败", err.Error(), ctx.window).Show()
				return
			}
			finishImport(ctx, d, accs)
		}, ctx.window)
		fd.SetFilter(fynestorage.NewExtensionFileFilter([]string{".json"}))
		fd.Show()
	})

	hint := widget.NewLabel("支持 otpauth://totp 链接、JSON 账号数组、authenticator 二维码（图片或截图），以及本应用的 JSON 备份。")
	hint.Wrapping = fyne.TextWrapWord
	hint.Importance = widget.LowImportance

	body := container.NewPadded(container.NewVBox(
		area,
		pasteBtn,
		fileBtn,
		shotBtn,
		bakBtn,
		hint,
	))
	d = dialog.NewCustom("导入账号", "关闭", body, ctx.window)
	d.Resize(fyne.NewSize(400, 420))
	d.Show()
}

// finishImport 统一收尾：写入账号、关闭父对话框并提示结果。
func finishImport(ctx *appContext, parent dialog.Dialog, accs []model.MFAAccount) {
	if ctx.closed.Load() {
		return
	}
	added, skipped, err := ctx.store.Import(accs)
	if err != nil {
		dialog.NewInformation("导入失败", err.Error(), ctx.window).Show()
		return
	}
	if parent != nil {
		parent.Hide()
	}
	ctx.refreshNow()
	ctx.showToast(formatImportResult(added, skipped))
}

// 截图期间用户主动唤回或关闭窗口时，停止重试并丢弃迟到的结果。
func (ctx *appContext) stopCapture() {
	if ctx.cancelCapture != nil {
		ctx.cancelCapture()
		ctx.cancelCapture = nil
	}
}

// 在 UI 线程先隐藏窗口，再开始计算截图等待时间。
func (ctx *appContext) startCapture(capture func() (string, error), complete func(string, error)) {
	if ctx.closed.Load() || ctx.cancelCapture != nil {
		return
	}
	scan, cancel := context.WithCancel(context.Background())
	ctx.cancelCapture = cancel
	ctx.hideWindow()
	go func() {
		var text string
		var err error
		delay := captureHideDelay
		for attempt := 0; attempt < captureAttempts; attempt++ {
			select {
			case <-scan.Done():
				return
			case <-time.After(delay):
			}
			if text, err = capture(); err == nil {
				break
			}
			delay = captureRetryDelay
		}
		if scan.Err() != nil {
			return
		}
		fyne.Do(func() {
			if scan.Err() != nil || ctx.closed.Load() {
				return
			}
			ctx.showWindow()
			complete(text, err)
		})
	}()
}

func (ctx *appContext) importCapture(text string, err error) {
	if err != nil {
		dialog.NewInformation("导入失败", err.Error(), ctx.window).Show()
		return
	}
	accs, err := storage.ParseQRText(text)
	if err != nil {
		dialog.NewInformation("导入失败", err.Error(), ctx.window).Show()
		return
	}
	finishImport(ctx, nil, accs)
}

func showExportDialog(ctx *appContext) {
	var d dialog.Dialog

	otpBtn := widget.NewButton("导出 otpauth 文本", func() {
		snapshot := ctx.store.Snapshot()
		saveBytesFile(ctx, "mfa-otpauth.txt", []byte(storage.ExportOTPAuth(snapshot)))
		d.Hide()
	})

	bakBtn := widget.NewButton("导出 JSON 备份", func() {
		data, err := json.MarshalIndent(ctx.store.Snapshot(), "", "\t")
		if err != nil {
			dialog.NewInformation("导出失败", err.Error(), ctx.window).Show()
			return
		}
		saveBytesFile(ctx, "mfa-backup.json", data)
		d.Hide()
	})

	hint := widget.NewLabel("otpauth 与 JSON 备份都含明文密钥，请妥善保管。")
	hint.Wrapping = fyne.TextWrapWord
	hint.Importance = widget.LowImportance

	body := container.NewPadded(container.NewVBox(otpBtn, bakBtn, hint))
	d = dialog.NewCustom("导出账号", "关闭", body, ctx.window)
	d.Resize(fyne.NewSize(400, 280))
	d.Show()
}

// saveBytesFile 让用户选择保存位置并写入内容。
func saveBytesFile(ctx *appContext, name string, content []byte) {
	fd := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		defer wc.Close()
		if _, err := wc.Write(content); err != nil {
			dialog.NewInformation("导出失败", err.Error(), ctx.window).Show()
			return
		}
		ctx.showToast("已导出")
	}, ctx.window)
	fd.SetFileName(name)
	fd.Show()
}

func formatImportResult(added, skipped int) string {
	switch {
	case added == 0 && skipped == 0:
		return "没有可导入的账号"
	case skipped == 0:
		return "已导入 " + strconv.Itoa(added) + " 个账号"
	default:
		return "已导入 " + strconv.Itoa(added) + " 个，跳过重复 " + strconv.Itoa(skipped) + " 个"
	}
}
