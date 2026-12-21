package ui

import (
	"sync"
	"testing"
	"time"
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
