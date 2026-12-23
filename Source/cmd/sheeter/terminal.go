package main

import (
	"io"
	"os"

	"golang.org/x/term"
)

const (
	red   = "\x1b[31m"
	green = "\x1b[32m"
	reset = "\x1b[0m"
)

// terminal 取得終端機; 輸出到檔案或管線時 ok 是 false
func terminal(writer io.Writer) (file *os.File, ok bool) {
	file, ok = writer.(*os.File)
	return file, ok && term.IsTerminal(int(file.Fd()))
}

// wipe 取得清除畫面的控制碼; 不支援時不清除
func wipe(writer io.Writer) string {
	if file, ok := terminal(writer); ok && enable(file) {
		return "\x1b[2J\x1b[H"
	} // if

	return ""
}

// paint 加上顏色; 不是終端機或設定了 NO_COLOR 時不加
func paint(writer io.Writer, color, text string) string {
	if file, ok := terminal(writer); ok && os.Getenv("NO_COLOR") == "" && enable(file) {
		return color + text + reset
	} // if

	return text
}
