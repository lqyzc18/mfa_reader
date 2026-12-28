//go:build windows

package singleinstance

import (
	"log"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32        = windows.NewLazySystemDLL("kernel32.dll")
	procCreateMutex = kernel32.NewProc("CreateMutexW")
)

// Acquire 用命名互斥量保证同一时间只有一个实例在运行，返回释放函数。
// 名称带 "Local\" 前缀：同一登录会话内互斥，不同用户会话互不干扰。
func Acquire(name string) (func(), error) {
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	handle, _, callErr := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(ptr)))
	if handle == 0 {
		return nil, callErr
	}
	if callErr == windows.ERROR_ALREADY_EXISTS {
		windows.CloseHandle(windows.Handle(handle))
		return nil, ErrAlreadyRunning
	}

	var once sync.Once
	return func() {
		once.Do(func() {
			windows.CloseHandle(windows.Handle(handle))
		})
	}, nil
}

// Notify 通知原进程恢复窗口。仅还原原生窗口不会恢复 Fyne 的绘制和倒计时。
func Notify(name string) error {
	ptr, err := windows.UTF16PtrFromString(name + ".activate")
	if err != nil {
		return err
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, ptr)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	return windows.SetEvent(event)
}

// Listen 用自动复位事件接收重复启动通知。停止时先唤醒等待线程，再释放句柄。
func Listen(name string, activate func()) (func(), error) {
	ptr, err := windows.UTF16PtrFromString(name + ".activate")
	if err != nil {
		return nil, err
	}
	event, err := windows.CreateEvent(nil, 0, 0, ptr)
	if err != nil {
		if event != 0 {
			windows.CloseHandle(event)
		}
		return nil, err
	}

	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, err := windows.WaitForSingleObject(event, windows.INFINITE); err != nil {
				log.Printf("[singleinstance] 等待唤醒失败: %v", err)
				return
			}
			select {
			case <-stop:
				return
			default:
				activate()
			}
		}
	}()
	return sync.OnceFunc(func() {
		close(stop)
		windows.SetEvent(event)
		<-done
		windows.CloseHandle(event)
	}), nil
}
