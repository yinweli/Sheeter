// Package build 串接讀取, 檢查, 產生與寫入
package build

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yinweli/Sheeter/v4/Source/internal/config"
	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
	"github.com/yinweli/Sheeter/v4/Source/internal/output"
	"github.com/yinweli/Sheeter/v4/Source/internal/render"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// Option 執行的選項
type Option struct {
	Config string // 設定檔的路徑
	Tag    string // 取代設定檔的標籤, 空字串表示不取代
}

// Result 執行的結果
type Result struct {
	Config     *config.Config   // 設定, 設定檔有錯時是 nil
	Table      int              // 表格數量
	Record     int              // 資料筆數
	Change     []*output.Change // 各輸出目錄的改變
	Issue      []report.Issue   // 錯誤, 已排序
	Unreadable bool             // 有設定檔或 Excel 檔案無法讀取, 可能是正在寫入
	Blocked    bool             // 表格沒有錯誤, 但是輸出目錄有問題, 排除後不需要修改表格
	Partial    bool             // 寫入時失敗, 檔案可能只更新了一部分
	Elapsed    time.Duration    // 花費的時間
}

// Run 檢查表格並產生檔案; write 是 false 時只比較, 不寫入檔案
func Run(option Option, write bool) (result Result) {
	start := time.Now()
	defer func() { result.Elapsed = time.Since(start) }()
	result.Config, result.Issue = config.Load(option.Config, option.Tag)

	if result.Config == nil {
		if _, err := os.ReadFile(option.Config); err != nil && errors.Is(err, fs.ErrNotExist) == false {
			result.Unreadable = true
		} // if

		report.Sort(result.Issue)
		return result
	} // if

	group := result.read()
	report.Sort(result.Issue)
	result.Issue = slices.Compact(result.Issue) // 檔名有錯時, 每張工作表都會回報

	if len(result.Issue) == 0 {
		result.output(group, write)
		result.Blocked = len(result.Issue) > 0
		report.Sort(result.Issue)
	} // if

	return result
}

// add 新增錯誤
func (this *Result) add(path, message string) {
	this.Issue = append(this.Issue, report.Issue{File: this.Config.Relative(path), Message: message})
}

// read 讀取並檢查所有表格, 回傳各組輸出的表格
func (this *Result) read() [][]*table.Table {
	type part struct {
		item  []*table.Table
		issue []report.Issue
		err   error
	}

	file, issue := this.Config.Find()
	this.Issue = append(this.Issue, issue...)
	tag := []string{}

	for _, itor := range this.Config.Output {
		tag = append(tag, itor.Tag)
	} // for

	list := make([]part, len(file)) // 每個檔案只寫入自己的位置, 結果的順序與檔案相同
	each(len(file), func(i int) {
		sheet, err := excel.Read(file[i], func(name string) bool { return strings.HasPrefix(name, "_") })

		if err != nil {
			list[i].err = err
			return
		} // if

		for _, itor := range sheet {
			item, issue := table.Parse(this.Config.Relative(file[i]), itor, tag...)
			list[i].issue = append(list[i].issue, issue...)

			if item != nil {
				list[i].item = append(list[i].item, item)
			} // if
		} // for
	})
	item := []*table.Table{}

	for i, itor := range list {
		item = append(item, itor.item...)
		this.Issue = append(this.Issue, itor.issue...)

		if itor.err != nil {
			this.Unreadable = true
			this.add(file[i], itor.err.Error())
		} // if
	} // for

	complete := len(issue) == 0 && this.Unreadable == false
	this.Issue = append(this.Issue, table.Check(item, complete)...)
	group := this.group(item)
	this.Issue = append(this.Issue, this.checkLanguage(group)...)

	if complete == false || slices.ContainsFunc(item, func(itor *table.Table) bool { return itor.Vague }) {
		return group // 不能確定各組有哪些表格
	} // if

	if len(item) == 0 {
		this.add(this.Config.Path, "找不到任何表格")
		return group
	} // if

	for i, itor := range this.Config.Output {
		if slices.ContainsFunc(group[i], func(itor *table.Table) bool { return len(itor.Column) > 1 }) {
			continue
		} // if

		message := "所有表格都沒有欄位符合標籤「" + itor.Tag + "」"

		if len(this.Config.Output) > 1 {
			message = this.Config.Name(i) + "：" + message
		} // if

		this.Issue = append(this.Issue, report.Issue{File: this.Config.Relative(this.Config.Path), Row: itor.Line, Message: message})
	} // for

	return group
}

// group 取得各組輸出的表格, 並計算表格與資料的數量; 輸出到多組的表格只算一次
func (this *Result) group(item []*table.Table) [][]*table.Table {
	result := make([][]*table.Table, len(this.Config.Output))

	for _, itor := range item {
		exist := false

		for i, output := range this.Config.Output {
			if target := itor.Select(output.Tag, len(this.Config.Output) == 1); target != nil {
				result[i] = append(result[i], target)
				exist = true
			} // if
		} // for

		if exist {
			this.Table++
			this.Record += len(itor.Record)
		} // if
	} // for

	return result
}

// checkLanguage 檢查各語言對名稱與內容的限制, 只檢查有輸出這種語言的組別
func (this *Result) checkLanguage(group [][]*table.Table) []report.Issue {
	var issue []report.Issue

	for i, itor := range this.Config.Output {
		short := []string{} // 不能正確表示所有長整數的語言

		for _, code := range itor.Code {
			language := render.Find(code.Language)

			for _, target := range group[i] {
				issue = append(issue, language.Check(target)...)
			} // for

			if language.Short != "" {
				short = append(short, language.Short)
			} // if
		} // for

		if len(short) > 0 {
			for _, target := range group[i] {
				issue = append(issue, render.CheckInteger(target, short)...)
			} // for
		} // if
	} // for

	return issue
}

// output 產生內容, 並寫入或比較輸出目錄
func (this *Result) output(group [][]*table.Table, write bool) {
	compare := output.Compare

	if write {
		compare = output.Prepare
	} // if

	prepare := func(directory string, file []render.File) {
		change, err := compare(directory, file)

		if list, ok := err.(interface{ Unwrap() []error }); ok { // 一次回報所有的檔案
			for _, itor := range list.Unwrap() {
				this.add(directory, itor.Error())
			} // for

			return
		} // if

		if err != nil {
			this.add(directory, err.Error())
			return
		} // if

		this.Change = append(this.Change, change)
	}

	for i, itor := range this.Config.Output {
		item := group[i]

		for _, code := range itor.Code {
			file, err := render.Find(code.Language).Render(item)

			if err != nil {
				this.add(code.Directory, err.Error())
				return
			} // if

			prepare(code.Directory, file)
		} // for

		file := make([]render.File, len(item))
		each(len(item), func(i int) { file[i] = render.JSON(item[i]) })
		prepare(itor.Data, file)
	} // for

	if write == false || len(this.Issue) > 0 { // 所有目錄都準備好才寫入
		return
	} // if

	// 目錄存在後才能確認是否相同, 例如 Windows 會忽略檔名結尾的點
	for _, itor := range this.Change {
		if err := os.MkdirAll(itor.Directory, 0o755); err != nil {
			this.add(itor.Directory, fmt.Sprintf("無法建立輸出目錄（%v）", err))
			return
		} // if
	} // for

	if issue := this.Config.Shared(); len(issue) > 0 {
		this.Issue = append(this.Issue, issue...)
		return
	} // if

	for _, itor := range this.Change {
		if err := itor.Apply(); err != nil {
			this.add(itor.Directory, err.Error())
			this.Partial = true
			return
		} // if
	} // for
}

// each 同時執行多個工作, 數量不超過處理器的數量
func each(count int, run func(i int)) {
	group := sync.WaitGroup{}
	limit := make(chan struct{}, runtime.GOMAXPROCS(0))

	for i := range count {
		limit <- struct{}{}
		group.Go(func() {
			defer func() { <-limit }()
			run(i)
		})
	} // for

	group.Wait()
}

// path 取得輸出檔案相對於設定檔目錄的路徑
func (this *Result) path(directory, name string) string {
	return this.Config.Relative(filepath.Join(directory, name))
}

// Path 列出要寫入與刪除的檔案, 使用相對於設定檔目錄的路徑
func (this *Result) Path() (write, remove []string) {
	for _, itor := range this.Change {
		for _, name := range itor.Write {
			write = append(write, this.path(itor.Directory, name))
		} // for

		for _, name := range itor.Delete {
			remove = append(remove, this.path(itor.Directory, name))
		} // for
	} // for

	return write, remove
}
