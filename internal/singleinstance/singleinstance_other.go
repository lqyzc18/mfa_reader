//go:build !windows

package singleinstance

// Acquire 在非 Windows 平台不做单实例限制，始终允许启动。
func Acquire(string) (func(), error) {
	return func() {}, nil
}

func Notify(string) error { return nil }

func Listen(string, func()) (func(), error) { return func() {}, nil }
