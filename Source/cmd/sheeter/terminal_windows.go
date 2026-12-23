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
