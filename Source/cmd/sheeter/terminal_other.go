//go:build !windows

package main

import (
	"os"
)

// enable 讓終端機支援控制碼; Windows 以外的終端機都支援
func enable(*os.File) bool {
	return true
}

// steady 只有 Windows 需要處理快速編輯模式
func steady() (restore func()) {
	return func() {}
}
