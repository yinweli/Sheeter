package config

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

// Find 找出要讀取的 Excel 檔案, 依相對路徑排序, 不重複
func (this *Config) Find() (file []string, issue []report.Issue) {
	add := func(path, message string) {
		issue = append(issue, report.Issue{File: this.Relative(path), Message: message})
	}

	link := []fs.FileInfo{} // 已經由連結進入的目錄

	for _, itor := range this.Source {
		info, err := os.Stat(itor)

		if err != nil {
			add(itor, "找不到檔案或目錄，請確認設定檔的「source」")
			continue
		} // if

		if info.IsDir() == false {
			if excel(itor) == false {
				add(itor, "只能使用 .xlsx 檔案")
			} else if skip(filepath.Base(itor)) == false {
				file = append(file, itor)
			} // if

			continue
		} // if

		this.walk(itor, nil, &link, func(path string) { file = append(file, path) }, add)
	} // for

	slices.SortFunc(file, func(l, r string) int { return strings.Compare(this.Relative(l), this.Relative(r)) })
	file = unique(file)

	if len(file) == 0 && len(issue) == 0 {
		add(this.Path, "找不到任何表格")
	} // if

	return file, issue
}

// walk 找出目錄與所有子目錄的 Excel 檔案, 包含目錄的連結
//
// parent 是上層的目錄, link 是已經由連結進入的目錄; 連結指向它們時不再進入, 避免無限循環與重複走訪
func (this *Config) walk(directory string, parent []fs.FileInfo, link *[]fs.FileInfo, find func(path string), add func(path, message string)) {
	info, err := os.Stat(directory)

	entry, failed := os.ReadDir(directory)

	if err = cmp.Or(err, failed); err != nil {
		add(directory, fmt.Sprintf("無法讀取目錄（%v）", err))
		return
	} // if

	parent = append(slices.Clip(parent), info)

	for _, itor := range entry {
		path := filepath.Join(directory, itor.Name())
		child := itor.IsDir()

		if child == false && itor.Type().IsRegular() == false { // 可能是連結
			target, err := os.Stat(path)

			if err != nil {
				if skip(itor.Name()) == false {
					add(path, "連結指向的位置不存在")
				} // if

				continue
			} // if

			child = target.IsDir()

			if child {
				exist := func(itor fs.FileInfo) bool { return os.SameFile(itor, target) }

				if slices.ContainsFunc(parent, exist) || slices.ContainsFunc(*link, exist) {
					continue
				} // if

				*link = append(*link, target)
			} // if
		} // if

		if child {
			this.walk(path, parent, link, find, add)
		} else if excel(path) && skip(itor.Name()) == false {
			find(path)
		} // if
	} // for
}

// excel 是否為 Excel 檔案
func excel(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".xlsx")
}

// skip 是否為要略過的檔案: 企劃的筆記, Excel 的暫存檔, 系統的隱藏檔
func skip(name string) bool {
	return strings.HasPrefix(name, "_") || strings.HasPrefix(name, "~$") || strings.HasPrefix(name, ".")
}

// unique 移除重複的檔案; 路徑只有大小寫不同時, 可能是同一個檔案
func unique(file []string) []string {
	result := []string{}
	exist := map[string][]string{} // 以小寫的路徑為索引

	for _, itor := range file {
		key := strings.ToLower(itor)

		if slices.ContainsFunc(exist[key], func(other string) bool { return other == itor || same(other, itor) }) {
			continue
		} // if

		exist[key] = append(exist[key], itor)
		result = append(result, itor)
	} // for

	return result
}

// same 是否為磁碟上的同一個檔案
func same(l, r string) bool {
	left, err := os.Stat(l)

	if err != nil {
		return false
	} // if

	right, err := os.Stat(r)
	return err == nil && os.SameFile(left, right)
}
