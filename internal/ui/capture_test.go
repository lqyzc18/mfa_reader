package ui

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

type captureWindow struct {
	fyne.Window
	hidden bool
	shows  int
	focus  int
}

func (w *captureWindow) Hide()         { w.hidden = true }
func (w *captureWindow) Show()         { w.hidden = false; w.shows++ }
func (w *captureWindow) RequestFocus() { w.focus++ }

func TestCapturePausesAndResumes(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	for _, tc := range []struct {
		name     string
		failures int
	}{
		{"首次成功", 0}, {"重试后成功", 1}, {"全部失败", captureAttempts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				window := &captureWindow{}
				ctx := &appContext{window: window, gate: newRefreshGate()}
				failure := errors.New("测试截图失败")
				attempts, completed := 0, 0
				start := time.Now()
				ctx.startCapture(func() (string, error) {
					if !ctx.gate.hidden.Load() || !window.hidden {
						t.Error("截图前应隐藏窗口并暂停刷新")
					}
					if time.Since(start) < captureHideDelay {
						t.Error("未等待窗口隐藏就开始截图")
					}
					attempts++
					if attempts <= tc.failures {
						return "", failure
					}
					return "test", nil
				}, func(text string, err error) {
					completed++
					if window.hidden || ctx.gate.hidden.Load() || ctx.cancelCapture != nil {
						t.Error("处理截图结果前应恢复窗口和刷新")
					}
					if tc.failures == captureAttempts {
						if err != failure {
							t.Errorf("错误未传递: %v", err)
						}
					} else if text != "test" || err != nil {
						t.Errorf("结果异常: %q %v", text, err)
					}
				})
				if !ctx.gate.hidden.Load() {
					t.Fatal("点击截图后应立即暂停刷新")
				}
				want := min(tc.failures+1, captureAttempts)
				time.Sleep(captureHideDelay + time.Duration(want-1)*captureRetryDelay)
				synctest.Wait()
				if attempts != want || completed != 1 || window.shows != 1 || window.focus != 1 || len(ctx.gate.wake) != 1 {
					t.Fatalf("尝试 %d 次，回调 %d 次，显示 %d 次，聚焦 %d 次，唤醒 %d 次", attempts, completed, window.shows, window.focus, len(ctx.gate.wake))
				}
			})
		})
	}
}

func TestCaptureCancelledByShowOrClose(t *testing.T) {
	for _, closeWindow := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			window := &captureWindow{}
			ctx := &appContext{window: window, gate: newRefreshGate()}
			inFlight := make(chan struct{})
			done := make(chan struct{})
			ctx.startCapture(func() (string, error) {
				close(inFlight)
				<-done
				return "late", nil
			}, func(string, error) { t.Error("已取消的截图不应触发导入") })
			<-inFlight
			wantShows := 1
			if closeWindow {
				ctx.stopWindow()
				wantShows = 0
			}
			ctx.showWindow()
			close(done)
			synctest.Wait()
			if ctx.cancelCapture != nil || window.shows != wantShows || ctx.gate.hidden.Load() != closeWindow {
				t.Fatal("过期的截图结果改变了用户选择的窗口状态")
			}
		})
	}
}
