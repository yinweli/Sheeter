package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
)

const usage = `Sheeter 把 Excel 表格轉成 JSON 資料，並產生 Go、C#、TypeScript、Python、GDScript 與 C++ 的讀取程式碼

用法：
  sheeter <命令> [旗標]

命令：
  build     檢查表格並產生檔案
  check     檢查表格，並確認產生的檔案是最新的，不寫入檔案
  watch     監看表格，每次存檔後自動產生檔案
  version   顯示版本

查看命令的說明：
  sheeter build --help
`

const usageFlag = `
旗標：
  --config <路徑>   設定檔的路徑，省略時使用目前目錄的 sheeter.yaml
  --tag <標籤>      取代設定檔的標籤，設定檔有兩組以上的輸出時不可使用
  --help            顯示這份說明
`

const usageBuild = `檢查表格並產生檔案，有任何錯誤時不更新檔案

用法：
  sheeter build [旗標]
` + usageFlag + `
範例：
  sheeter build
  sheeter build --config game/sheeter.yaml --tag BS
`

const usageCheck = `檢查表格，並確認產生的檔案是最新的，不寫入任何檔案，適合在 CI 使用

用法：
  sheeter check [旗標]
` + usageFlag + `
範例：
  sheeter check
  sheeter check --config game/sheeter.yaml
`

const usageWatch = `監看表格與設定檔，每次存檔後自動檢查並產生檔案，按 Ctrl+C 結束

在 Windows 的檔案總管雙擊 sheeter.exe 時，也會執行這個命令。

用法：
  sheeter watch [旗標]
` + usageFlag + `
範例：
  sheeter watch
  sheeter watch --config game/sheeter.yaml
`

const usageVersion = `顯示 Sheeter 的版本

用法：
  sheeter version

範例：
  sheeter version
`

// run 執行命令並回傳結束碼
func run(arg []string, stdout, stderr io.Writer) int {
	if len(arg) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 1
	} // if

	help := map[string]string{"build": usageBuild, "check": usageCheck, "watch": usageWatch, "version": usageVersion}
	name, arg := arg[0], arg[1:]

	if name == "help" || name == "--help" || name == "-h" {
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	} // if

	text, ok := help[name]

	if ok == false {
		_, _ = fmt.Fprintf(stderr, "沒有「%s」這個命令\n\n%s", name, usage)
		return 1
	} // if

	option, show, err := parse(name, arg)

	if err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n\n%s", err, text)
		return 1
	} // if

	if show {
		_, _ = fmt.Fprint(stdout, text)
		return 0
	} // if

	screen := &screen{stdout: stdout, stderr: stderr}

	switch name {
	case "build":
		return screen.execute(context.Background(), option, true)

	case "check":
		return screen.execute(context.Background(), option, false)

	case "watch":
		if _, ok := terminal(stdout); ok == false { // 避免 CI 卡住
			_, _ = fmt.Fprintln(stderr, "watch 只能在終端機使用，CI 請使用 build 或 check")
			return 1
		} // if

		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		screen.watch(ctx, option)
		return 0

	default:
		_, _ = fmt.Fprintln(stdout, "sheeter "+version())
		return 0
	} // switch
}

// parse 解析旗標; help 表示要顯示說明
func parse(name string, arg []string) (option build.Option, help bool, err error) {
	option.Config = "sheeter.yaml"
	target := map[string]*string{"--config": &option.Config, "--tag": &option.Tag}

	if name == "version" {
		clear(target)
	} // if

	for i := 0; i < len(arg); i++ {
		if arg[i] == "--help" || arg[i] == "-h" {
			return option, true, nil
		} // if

		flag, value, inline := strings.Cut(arg[i], "=")

		if strings.HasPrefix(flag, "-") == false {
			return option, false, fmt.Errorf("不認得的參數「%s」", arg[i])
		} // if

		item, ok := target[flag]

		if ok == false {
			return option, false, fmt.Errorf("不認得的旗標「%s」", flag)
		} // if

		if inline == false && i+1 < len(arg) && strings.HasPrefix(arg[i+1], "--") == false {
			i++
			value = arg[i]
		} // if

		if value == "" {
			return option, false, fmt.Errorf("旗標「%s」需要內容", flag)
		} // if

		*item = value
	} // for

	return option, false, nil
}

// version 取得版本; Go 會在編譯時依標籤或 commit 寫入
func version() string {
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	} // if

	return "(devel)"
}
