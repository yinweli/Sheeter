package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/inconshreveable/mousetrap"
)

func main() {
	if len(os.Args) > 1 || mousetrap.StartedByExplorer() == false {
		os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
	} // if

	// 企劃在檔案總管雙擊執行檔時直接開始監看; 視窗會隨程式關閉, 所以失敗時等使用者看完訊息
	code := run([]string{"watch"}, os.Stdout, os.Stderr)

	if code != 0 {
		fmt.Print("\n按 Enter 關閉視窗")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	} // if

	os.Exit(code)
}
