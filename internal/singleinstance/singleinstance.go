package singleinstance

import "errors"

// Name 用于同一登录会话内的实例互斥和窗口唤醒，与应用 ID 保持一致。
const Name = `Local\com.lqyzc18.mfa_reader`

// ErrAlreadyRunning 表示同名实例已在运行。
var ErrAlreadyRunning = errors.New("已有实例在运行")
