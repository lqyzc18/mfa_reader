package ui

import (
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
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

	r := &liveRefresher{
		gate:    gate,
		refresh: func(time.Time) { t.Fatal("窗口隐藏时不应刷新") },
	}
	r.tick(func() bool { return false })
}

func TestRefreshResumesAndStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		gate := newRefreshGate()
		gate.setHidden(true)
		stop := make(chan struct{})
		var calls atomic.Int32
		r := &liveRefresher{gate: gate, refresh: func(time.Time) { calls.Add(1) }}
		go r.run(stop, func() bool { return false })
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if calls.Load() != 0 {
			close(stop)
			t.Fatal("隐藏时不应刷新")
		}
		gate.setHidden(false)
		synctest.Wait()
		if calls.Load() != 1 {
			close(stop)
			t.Fatal("显示后应立即刷新一次")
		}
		time.Sleep(time.Second)
		synctest.Wait()
		close(stop)
		synctest.Wait()
		time.Sleep(2 * time.Second)
		if n := calls.Load(); n != 2 {
			t.Fatalf("关闭前应再刷新一次，关闭后应停止，共刷新 %d 次", n)
		}
	})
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
