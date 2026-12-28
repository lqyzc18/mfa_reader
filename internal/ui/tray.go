package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"mfa_reader/internal/hotkey"
	"mfa_reader/internal/singleinstance"
)

// 窗口和刷新状态只在 UI 线程切换，截图、托盘和重复启动共用同一条路径。
func (ctx *appContext) showWindow() {
	if ctx.closed.Load() {
		return
	}
	ctx.stopCapture()
	wasHidden := ctx.gate.hidden.Load()
	ctx.gate.setHidden(false)
	if wasHidden && ctx.resumeList != nil {
		ctx.resumeList()
	}
	ctx.window.Show()
	ctx.window.RequestFocus()
}

func (ctx *appContext) hideWindow() {
	ctx.gate.setHidden(true)
	ctx.window.Hide()
}

func (ctx *appContext) stopWindow() {
	if ctx.closed.Swap(true) {
		return
	}
	ctx.stopCapture()
}

func (ctx *appContext) toggleWindow() {
	if ctx.closed.Load() {
		return
	}
	if ctx.gate.hidden.Load() {
		ctx.showWindow()
		return
	}
	saveWindowState(ctx.window, ctx.app.Preferences())
	ctx.hideWindow()
}

func attachDesktop(ctx *appContext) {
	a, w := ctx.app, ctx.window
	if desk, ok := a.(desktop.App); ok {
		// 托盘就绪后 Fyne 会自动使用应用图标。
		desk.SetSystemTrayMenu(fyne.NewMenu(WindowTitle,
			fyne.NewMenuItem("显示", ctx.showWindow),
			fyne.NewMenuItem("退出", func() {
				ctx.stopWindow()
				saveWindowState(w, a.Preferences())
				a.Quit()
			}),
		))
	}

	stopHotkey, err := hotkey.Start(func() { fyne.Do(ctx.toggleWindow) })
	if err != nil {
		log.Printf("[hotkey] 注册 Ctrl+Alt+M 失败: %v", err)
		stopHotkey = func() {}
	}
	stopListener, err := singleinstance.Listen(singleinstance.Name, func() { fyne.Do(ctx.showWindow) })
	if err != nil {
		log.Printf("[singleinstance] 监听窗口唤醒失败: %v", err)
		stopListener = func() {}
	}

	a.Lifecycle().SetOnStarted(func() {
		restoreWindowPos(a.Preferences())
	})
	a.Lifecycle().SetOnStopped(func() {
		ctx.stopWindow()
		stopListener()
		saveWindowState(w, a.Preferences())
		stopHotkey()
	})
}
