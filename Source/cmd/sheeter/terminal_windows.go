package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// enable 讓終端機支援控制碼; 舊版的 Windows 終端機預設不支援
func enable(file *os.File) bool {
	handle, mode := windows.Handle(file.Fd()), uint32(0)

	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return false
	} // if

	return windows.SetConsoleMode(handle, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) == nil
}

// steady 關閉快速編輯模式, 回傳還原的函式; 開啟時在視窗內點一下就會選取文字, 輸出會停住, 監看也跟著停止
func steady() (restore func()) {
	handle, mode := windows.Handle(os.Stdin.Fd()), uint32(0)

	if err := windows.GetConsoleMode(handle, &mode); err != nil {
		return func() {}
	} // if

	_ = windows.SetConsoleMode(handle, mode&^windows.ENABLE_QUICK_EDIT_MODE|windows.ENABLE_EXTENDED_FLAGS)
	return func() { _ = windows.SetConsoleMode(handle, mode) }
}
