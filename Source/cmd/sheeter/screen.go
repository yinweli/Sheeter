package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

// screen 執行命令並顯示結果
type screen struct {
	stdout io.Writer
	stderr io.Writer
}

// execute 執行 build 或 check, 回傳結束碼
func (this *screen) execute(option build.Option, write bool) int {
	start := time.Now()
	result := build.Run(option, write)
	second := time.Since(start).Seconds()

	if len(result.Issue) > 0 {
		this.failed(fmt.Sprintf("%d 個錯誤", len(result.Issue)), report.Text(result.Issue))
		this.github(option, result.Issue)
		return 1
	} // if

	update, remove := result.Path()

	if write == false && len(update)+len(remove) > 0 {
		this.failed(fmt.Sprintf("%d 個檔案不是最新的，請執行 sheeter build", len(update)+len(remove)), list(update, remove, "（應該刪除）"))
		issue := []report.Issue{}

		for _, itor := range append(update, remove...) {
			issue = append(issue, report.Issue{File: itor, Message: "檔案不是最新的，請執行 sheeter build"})
		} // for

		this.github(option, issue)
		return 1
	} // if

	this.success(result, write, second)

	if err := build.After(result.Config, this.stdout, this.stderr); err != nil {
		message := "後續檢查失敗"

		if write {
			message += "，檔案已經更新"
		} // if

		message += fmt.Sprintf("（%v）", err)
		_, _ = fmt.Fprintln(this.stderr) // 後續檢查的輸出不一定以換行結尾
		this.failed(message, "")

		if os.Getenv("GITHUB_ACTIONS") == "true" { // 註記必須在行首
			_, _ = fmt.Fprintln(this.stdout)
		} // if

		this.github(option, []report.Issue{{Message: message}})
		return 1
	} // if

	return 0
}

// success 顯示成功的摘要
func (this *screen) success(result build.Result, write bool, second float64) {
	update, remove := result.Path()
	state := []string{}

	if write == false {
		state = append(state, "產生的檔案都是最新的")
	} else if len(update)+len(remove) == 0 {
		state = append(state, "沒有檔案需要更新")
	} // if

	if len(update) > 0 {
		state = append(state, fmt.Sprintf("更新 %d 個檔案", len(update)))
	} // if

	if len(remove) > 0 {
		state = append(state, fmt.Sprintf("刪除 %d 個檔案", len(remove)))
	} // if

	_, _ = fmt.Fprintf(this.stdout, "%s %d 張表格，%d 筆資料，%s（%.2f 秒）\n", paint(this.stdout, green, "✓"), result.Table, result.Record, strings.Join(state, "，"), second)

	if text := list(update, remove, "（已刪除）"); text != "" {
		_, _ = fmt.Fprintf(this.stdout, "\n%s", text)
	} // if
}

// failed 顯示失敗的原因
func (this *screen) failed(title, text string) {
	_, _ = fmt.Fprintf(this.stderr, "%s %s\n", paint(this.stderr, red, "✗"), title)

	if text != "" {
		_, _ = fmt.Fprintf(this.stderr, "\n%s", text)
	} // if
}

// github 在 GitHub Actions 執行時, 以註記的格式輸出錯誤
func (this *screen) github(option build.Option, issue []report.Issue) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		return
	} // if

	root := os.Getenv("GITHUB_WORKSPACE") // 註記的路徑以專案根目錄為準

	if root == "" {
		root = "."
	} // if

	directory, err := filepath.Abs(filepath.Dir(option.Config))

	if err == nil {
		if root, err = filepath.Abs(root); err == nil {
			directory, err = filepath.Rel(root, directory)
		} // if
	} // if

	if err != nil {
		directory = "."
	} // if

	_, _ = fmt.Fprint(this.stdout, report.GitHub(issue, filepath.ToSlash(directory)))
}

// list 列出檔案, 每行一個
func list(update, remove []string, note string) string {
	result := strings.Builder{}

	for _, itor := range update {
		result.WriteString("  " + itor + "\n")
	} // for

	for _, itor := range remove {
		result.WriteString("  " + itor + note + "\n")
	} // for

	return result.String()
}
