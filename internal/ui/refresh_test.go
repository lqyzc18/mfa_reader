package ui

import (
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
)

func TestRefreshGateWakesOnShow(t *testing.T) {
	g := newRefreshGate()
	if g.hidden.Load() {
		t.Fatal("初始应为可见")
	}

	g.setHidden(true)
	if !g.hidden.Load() {
		t.Fatal("隐藏后应为不可见")
	}
	select {
	case <-g.wake:
		t.Fatal("隐藏不应唤醒刷新")
	default:
	}

	g.setHidden(false)
	select {
	case <-g.wake:
	case <-time.After(time.Second):
		t.Fatal("重新显示应唤醒刷新")
	}
	if g.hidden.Load() {
		t.Fatal("显示后应为可见")
	}
}

func TestTickSkipsWhenHidden(t *testing.T) {
	gate := newRefreshGate()
	gate.setHidden(true)

	// 若隐藏检查失效，循环会碰到这张空卡片并 panic。
	cards := []*accountCard{nil}
	var mu sync.RWMutex
	r := &liveRefresher{
		cardsMu: &mu,
		cards:   &cards,
		gen:     newCodeGen(),
		gate:    gate,
	}
	r.tick(func() bool { return false })
}

func TestAboutMessage(t *testing.T) {
	got := aboutMessage(fyne.AppMetadata{
		Version: "2.9.0",
		Build:   20,
		Custom: map[string]string{
			"Author": "lqyzc18",
			"Source": "https://github.com/lqyzc18/mfa_reader",
		},
	})
	want := "版本：2.9.0 (20)\n作者：lqyzc18\n开源：https://github.com/lqyzc18/mfa_reader\n\n全局快捷键 Ctrl+Alt+M 显示或隐藏窗口；关闭窗口即退出程序。"
	if got != want {
		t.Fatalf("aboutMessage() = %q, want %q", got, want)
	}

	fallback := aboutMessage(fyne.AppMetadata{Version: "2.9.0", Build: 3})
	if !strings.Contains(fallback, "作者："+appAuthor) || !strings.Contains(fallback, "开源："+appSource) {
		t.Fatalf("missing default author or source: %q", fallback)
	}
}
