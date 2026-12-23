package config

import (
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

		// 使用 DirFS 是因為 source 可能是指向目錄的捷徑, filepath.WalkDir 不會進入
		_ = fs.WalkDir(os.DirFS(itor), ".", func(path string, entry fs.DirEntry, err error) error {
			target := filepath.Join(itor, filepath.FromSlash(path))

			if err != nil {
				add(target, fmt.Sprintf("無法讀取目錄（%v）", err))
				return nil
			} // if

			if entry.IsDir() == false && excel(path) && skip(entry.Name()) == false {
				file = append(file, target)
			} // if

			return nil
		})
	} // for

	slices.SortFunc(file, func(l, r string) int { return strings.Compare(this.Relative(l), this.Relative(r)) })
	file = unique(file)

	if len(file) == 0 && len(issue) == 0 {
		add(this.Path, "找不到任何表格")
	} // if

	return file, issue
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
