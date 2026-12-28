package ui

import (
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
)

// refreshGate 在窗口被快捷键或托盘收起时停掉每秒的界面刷新。
// 卡片不在屏幕上时继续重绘只会占用 UI 线程；重新显示时立刻补一次。
type refreshGate struct {
	hidden atomic.Bool
	wake   chan struct{}
}

func newRefreshGate() *refreshGate {
	return &refreshGate{wake: make(chan struct{}, 1)}
}

func (g *refreshGate) setHidden(hidden bool) {
	g.hidden.Store(hidden)
	if !hidden {
		select {
		case g.wake <- struct{}{}:
		default:
		}
	}
}

// 定时器只负责唤醒。卡片可能已被复用，在 UI 线程按当前时间更新可见行。
type liveRefresher struct {
	gate    *refreshGate
	refresh func(time.Time)
	pending atomic.Bool
}

func (r *liveRefresher) run(stop <-chan struct{}, windowClosed func() bool) {
	timer := time.NewTimer(untilNextSecond(time.Now()))
	defer timer.Stop()

	for {
		select {
		case <-stop:
			return
		case <-r.gate.wake:
		case <-timer.C:
		}
		if r.gate.hidden.Load() {
			timer.Stop()
			continue
		}
		r.tick(windowClosed)
		timer.Reset(untilNextSecond(time.Now()))
	}
}

func (r *liveRefresher) tick(windowClosed func() bool) {
	if windowClosed() || r.gate.hidden.Load() || r.pending.Swap(true) {
		return
	}
	fyne.Do(func() {
		r.pending.Store(false)
		if !windowClosed() && !r.gate.hidden.Load() {
			r.refresh(time.Now())
		}
	})
}

// untilNextSecond 返回距离下一个整秒的时长，用于把唤醒点对齐到墙钟秒边界。
func untilNextSecond(now time.Time) time.Duration {
	return time.Second - time.Duration(now.Nanosecond())*time.Nanosecond
}
