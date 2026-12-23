//go:build !windows

package main

import (
	"os"
)

// enable 讓終端機支援控制碼; Windows 以外的終端機都支援
func enable(*os.File) bool {
	return true
}
