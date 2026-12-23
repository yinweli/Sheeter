package main

import (
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

const usage = `Sheeter 把 Excel 表格轉成 JSON 資料與 Go 程式碼

用法：
  sheeter <命令>

命令：
  version   顯示版本
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run 執行命令並回傳結束碼
func run(arg []string, stdout, stderr io.Writer) int {
	if len(arg) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 1
	} // if

	switch arg[0] {
	case "help", "--help", "-h":
		_, _ = fmt.Fprint(stdout, usage)
		return 0

	case "version", "--version":
		_, _ = fmt.Fprintln(stdout, "sheeter "+version())
		return 0

	default:
		_, _ = fmt.Fprintf(stderr, "沒有「%s」這個命令\n\n%s", arg[0], usage)
		return 1
	} // switch
}

// version 取得版本; Go 會在編譯時依標籤或 commit 寫入
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	} // if

	return "(devel)"
}
