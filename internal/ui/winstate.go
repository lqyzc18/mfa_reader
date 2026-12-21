package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"

	"mfa_reader/internal/winpos"
)

// WindowTitle 是主窗口标题：窗口创建、标题栏与 winpos 的按标题定位共用同一取值。
const WindowTitle = "虚拟MFA"

// appAuthor 是关于对话框里的作者。打包元数据未带 Author 时用它。
const appAuthor = "lqyzc18"

// appSource 是项目开源地址。打包元数据未带 Source 时用它。
const appSource = "https://github.com/lqyzc18/mfa_reader"

// aboutMessage 拼关于对话框的正文：版本来自应用元数据，作者和开源地址优先用元数据。
func aboutMessage(meta fyne.AppMetadata) string {
	version := strings.TrimSpace(meta.Version)
	if version == "" {
		version = "未知"
	}
	if meta.Build > 0 {
		version = fmt.Sprintf("%s (%d)", version, meta.Build)
	}
	author := appAuthor
	source := appSource
	if meta.Custom != nil {
		if v := strings.TrimSpace(meta.Custom["Author"]); v != "" {
			author = v
		}
		if v := strings.TrimSpace(meta.Custom["Source"]); v != "" {
			source = v
		}
	}
	return "版本：" + version + "\n作者：" + author + "\n开源：" + source + "\n\n全局快捷键 Ctrl+Alt+M 显示或隐藏窗口；关闭窗口即退出程序。"
}

const (
	prefWidth  = "window.width"
	prefHeight = "window.height"
	prefX      = "window.x"
	prefY      = "window.y"
	prefHasPos = "window.hasPos"
)

func restoreWindowSize(w fyne.Window, p fyne.Preferences) {
	width := float32(p.FloatWithFallback(prefWidth, 400))
	height := float32(p.FloatWithFallback(prefHeight, 700))
	if width < 320 {
		width = 320
	}
	if height < 400 {
		height = 400
	}
	w.Resize(fyne.NewSize(width, height))
}

func restoreWindowPos(p fyne.Preferences) {
	if !p.Bool(prefHasPos) {
		return
	}
	x := int(p.Float(prefX))
	y := int(p.Float(prefY))
	if x < -100 || y < -100 || x > 20000 || y > 20000 {
		return
	}
	winpos.Set(WindowTitle, x, y)
}

func saveWindowState(w fyne.Window, p fyne.Preferences) {
	if w == nil || p == nil {
		return
	}
	sz := w.Canvas().Size()
	if sz.Width >= 320 && sz.Height >= 400 {
		p.SetFloat(prefWidth, float64(sz.Width))
		p.SetFloat(prefHeight, float64(sz.Height))
	}
	if x, y, ok := winpos.Get(WindowTitle); ok {
		p.SetFloat(prefX, float64(x))
		p.SetFloat(prefY, float64(y))
		p.SetBool(prefHasPos, true)
	}
}
