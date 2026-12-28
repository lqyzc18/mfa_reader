package ui

import (
	"context"
	"image/color"
	"strings"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	fyneTheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"mfa_reader/internal/model"
	"mfa_reader/internal/storage"
	"mfa_reader/internal/theme"
)

type appContext struct {
	app           fyne.App
	window        fyne.Window
	store         *storage.Store
	searchEntry   *widget.Entry
	refreshNow    func()
	resumeList    func()
	showToast     func(string)
	gate          *refreshGate
	closed        atomic.Bool
	cancelCapture context.CancelFunc
}

func (ctx *appContext) currentFilter() string {
	if ctx.searchEntry == nil {
		return ""
	}
	return ctx.searchEntry.Text
}

func SetupMainWindow(a fyne.App, w fyne.Window, store *storage.Store) {
	restoreWindowSize(w, a.Preferences())
	ctx := &appContext{app: a, window: w, store: store, gate: newRefreshGate()}
	buildMainUI(ctx)
	attachDesktop(ctx)
}

func buildMainUI(ctx *appContext) {
	a, myWindow := ctx.app, ctx.window
	stopCh := make(chan struct{})

	myWindow.SetOnClosed(func() {
		ctx.stopWindow()
		saveWindowState(myWindow, a.Preferences())
		close(stopCh)
	})

	headerBg := canvas.NewRectangle(theme.PrimaryBlue)
	headerBg.CornerRadius = 0

	title := canvas.NewText(WindowTitle, color.White)
	title.TextSize = 26
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	subtitle := canvas.NewText("您的两步验证码", color.White)
	subtitle.TextSize = 13
	subtitle.Alignment = fyne.TextAlignCenter

	titleContainer := container.NewVBox(title, subtitle)
	navBar := container.NewStack(headerBg, container.NewPadded(titleContainer))

	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("搜索账号...")

	clearSearchBtn := widget.NewButtonWithIcon("", fyneTheme.ContentClearIcon(), func() {
		searchEntry.SetText("")
	})
	clearSearchBtn.Importance = widget.LowImportance
	clearSearchBtn.Hide()
	searchEntry.ActionItem = clearSearchBtn

	toastLabel := canvas.NewText("", color.White)
	toastLabel.TextSize = 13
	toastLabel.Alignment = fyne.TextAlignCenter
	toastLabel.Hide()

	toastBg := canvas.NewRectangle(color.RGBA{R: 33, G: 33, B: 33, A: 220})
	toastBg.CornerRadius = 8
	toastBg.Hide()

	toastBox := container.NewStack(toastBg, container.NewPadded(toastLabel))
	toastBox.Hide()

	var toastSeq atomic.Uint64
	showToast := func(msg string) {
		if ctx.closed.Load() {
			return
		}
		seq := toastSeq.Add(1)
		toastLabel.Text = msg
		toastLabel.Show()
		toastBg.Show()
		toastBox.Show()
		toastBox.Refresh()

		time.AfterFunc(1200*time.Millisecond, func() {
			fyne.Do(func() {
				if ctx.closed.Load() || toastSeq.Load() != seq {
					return
				}
				toastBox.Hide()
				toastLabel.Hide()
				toastBg.Hide()
			})
		})
	}

	ctx.searchEntry = searchEntry
	ctx.showToast = showToast

	list := newAccountList(ctx)
	ctx.resumeList = list.layoutRows
	ctx.refreshNow = func() {
		list.reload(ctx.store.Snapshot(), ctx.currentFilter())
	}

	addBtn := widget.NewButtonWithIcon("添加", fyneTheme.ContentAddIcon(), func() {
		showAddAccountDialog(ctx)
	})
	addBtn.Importance = widget.HighImportance

	var menuBtn *widget.Button
	menuBtn = widget.NewButtonWithIcon("", fyneTheme.MenuIcon(), func() {
		m := fyne.NewMenu("",
			fyne.NewMenuItem("导入...", func() { showImportDialog(ctx) }),
			fyne.NewMenuItem("导出...", func() { showExportDialog(ctx) }),
			fyne.NewMenuItem("关于", func() {
				dialog.NewInformation(WindowTitle, aboutMessage(a.Metadata()), myWindow).Show()
			}),
		)
		widget.ShowPopUpMenuAtRelativePosition(m, myWindow.Canvas(), fyne.NewPos(0, menuBtn.Size().Height), menuBtn)
	})

	ctx.refreshNow()

	searchEntry.OnChanged = func(s string) {
		if strings.TrimSpace(s) == "" {
			clearSearchBtn.Hide()
		} else {
			clearSearchBtn.Show()
		}
		list.render(s)
	}

	searchContainer := container.NewPadded(searchEntry)
	rightBtns := container.NewHBox(addBtn)
	topBar := container.NewBorder(nil, nil, menuBtn, rightBtns, searchContainer)
	topBarContainer := container.NewPadded(topBar)

	topArea := container.NewVBox(navBar, topBarContainer)
	if ctx.store.ReadOnly() {
		topArea.Add(readOnlyBanner())
	}

	toastBar := container.NewPadded(toastBox)

	mainContent := container.NewBorder(
		topArea,
		toastBar,
		nil, nil,
		list.view,
	)

	myWindow.SetContent(mainContent)

	refresher := &liveRefresher{gate: ctx.gate, refresh: list.tick}
	go refresher.run(stopCh, ctx.closed.Load)
}

func (ctx *appContext) copyCode(code string, upcoming bool) {
	ctx.app.Clipboard().SetContent(strings.ReplaceAll(code, " ", ""))
	if upcoming {
		ctx.showToast("即将刷新，已复制下一组 " + code)
		return
	}
	ctx.showToast("已复制 " + code)
}

// 菜单打开时固定操作的账号，滚动或搜索后卡片可能已被其他账号复用。
func (ctx *appContext) accountMenu(acc model.MFAAccount) *fyne.Menu {
	pinLabel := "置顶"
	if acc.Pinned {
		pinLabel = "取消置顶"
	}
	return fyne.NewMenu("",
		fyne.NewMenuItem(pinLabel, func() {
			if err := ctx.store.TogglePin(acc.AccountName, acc.Secret); err != nil {
				dialog.NewInformation("错误", err.Error(), ctx.window).Show()
				return
			}
			ctx.refreshNow()
		}),
		fyne.NewMenuItem("上移", func() { moveAccount(ctx, acc, -1, "已在分组顶部") }),
		fyne.NewMenuItem("下移", func() { moveAccount(ctx, acc, 1, "已在分组底部") }),
		fyne.NewMenuItem("编辑", func() { showEditAccountDialog(ctx, acc) }),
		fyne.NewMenuItem("删除", func() {
			dialog.ShowConfirm("删除确认", "确定要删除账号「"+acc.AccountName+"」吗？", func(ok bool) {
				if !ok {
					return
				}
				if err := ctx.store.Delete(acc.AccountName, acc.Secret); err != nil {
					dialog.NewInformation("错误", "保存失败: "+err.Error(), ctx.window).Show()
					return
				}
				ctx.showToast("已删除「" + acc.AccountName + "」")
				ctx.refreshNow()
			}, ctx.window)
		}),
	)
}

// moveAccount 在同一置顶分组内移动账号；已在边界或跨分组时给出轻提示，避免「点了没反应」。
func moveAccount(ctx *appContext, acc model.MFAAccount, delta int, boundaryHint string) {
	moved, err := ctx.store.Move(acc.AccountName, acc.Secret, delta)
	if err != nil {
		dialog.NewInformation("错误", err.Error(), ctx.window).Show()
		return
	}
	if !moved {
		ctx.showToast(boundaryHint)
		return
	}
	ctx.refreshNow()
}

// readOnlyBanner 只在只读模式（数据文件读取失败的降级启动）下显示，说明修改不会落盘。
func readOnlyBanner() fyne.CanvasObject {
	label := canvas.NewText("只读模式：数据文件未能读取，本次修改不会写入磁盘", theme.AlertRed)
	label.TextSize = 12
	label.Alignment = fyne.TextAlignCenter
	return container.NewPadded(label)
}
