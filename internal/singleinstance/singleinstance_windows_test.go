//go:build windows

package singleinstance

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// 互斥量必须真正互斥：第二次获取返回 ErrAlreadyRunning，释放后可再次获取。
func TestAcquireIsExclusive(t *testing.T) {
	const name = `Local\mfa_reader_test_singleinstance`

	release, err := Acquire(name)
	if err != nil {
		t.Fatalf("首次获取失败: %v", err)
	}

	if _, err := Acquire(name); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("第二次获取应返回 ErrAlreadyRunning，实际: %v", err)
	}

	release()

	release2, err := Acquire(name)
	if err != nil {
		t.Fatalf("释放后应能重新获取: %v", err)
	}
	release2()

	// 重复调用释放函数不应 panic。
	release()
}

func TestActivationAcrossProcesses(t *testing.T) {
	const env = "MFA_TEST_ACTIVATION_NAME"
	if name := os.Getenv(env); name != "" {
		if _, err := Acquire(name); !errors.Is(err, ErrAlreadyRunning) {
			t.Fatalf("子进程未检测到原实例: %v", err)
		}
		if err := Notify(name); err != nil {
			t.Fatal(err)
		}
		return
	}

	name := fmt.Sprintf(`Local\mfa_reader_test_activation_%d`, os.Getpid())
	release, err := Acquire(name)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	wake := make(chan struct{}, 2)
	stop, err := Listen(name, func() { wake <- struct{}{} })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	cmd := exec.Command(os.Args[0], "-test.run=^TestActivationAcrossProcesses$")
	cmd.Env = append(os.Environ(), env+"="+name)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("子进程启动失败: %v, %s", err, out)
	}
	for i := 0; i < 2; i++ {
		select {
		case <-wake:
		case <-time.After(5 * time.Second):
			t.Fatal("原实例未收到唤醒通知")
		}
		if i == 0 {
			if err := Notify(name); err != nil {
				t.Fatal(err)
			}
		}
	}
	stop()
	if err := Notify(name); err == nil || len(wake) != 0 {
		t.Fatal("停止监听后应释放事件，且不再唤醒窗口")
	}
}

// 不同名称互不影响，避免误判为「已在运行」。
func TestAcquireDifferentNames(t *testing.T) {
	releaseA, err := Acquire(`Local\mfa_reader_test_a`)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseA()

	releaseB, err := Acquire(`Local\mfa_reader_test_b`)
	if err != nil {
		t.Fatalf("不同名称不应互斥: %v", err)
	}
	releaseB()
}
