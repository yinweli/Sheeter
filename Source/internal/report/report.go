// Package report 定義錯誤的資料結構, 並轉成終端機與 GitHub 的格式
package report

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Issue 一個錯誤; 不知道的位置留空
type Issue struct {
	File    string // 相對於設定檔目錄的路徑, 使用 /
	Sheet   string // 工作表名稱
	Row     int    // 列, 從 1 開始; 設定檔是行號
	Column  int    // 欄, 從 1 開始
	Field   string // 欄位名稱
	Message string // 訊息
}

// cell 取得儲存格位置, 例如 D12; 沒有欄時是行號
func (this *Issue) cell() string {
	switch {
	case this.Row <= 0:
		return ""

	case this.Column <= 0:
		return fmt.Sprintf("第 %d 行", this.Row)

	default:
		return ColumnName(this.Column) + strconv.Itoa(this.Row)
	} // switch
}

// ColumnName 取得 Excel 的欄名, 1 是 A
func ColumnName(column int) string {
	result := ""

	for column > 0 {
		column--
		result = string(rune('A'+column%26)) + result
		column /= 26
	} // for

	return result
}

// Sort 依檔案, 工作表, 列, 欄, 訊息排序
func Sort(issue []Issue) {
	slices.SortStableFunc(issue, func(l, r Issue) int {
		return cmp.Or(
			cmp.Compare(l.File, r.File),
			cmp.Compare(l.Sheet, r.Sheet),
			cmp.Compare(l.Row, r.Row),
			cmp.Compare(l.Column, r.Column),
			cmp.Compare(l.Message, r.Message),
		)
	})
}

// Text 轉成終端機的格式
func Text(issue []Issue) string {
	block := []string{}

	for _, itor := range issue {
		message := strings.Split(itor.Message, "\n")
		position := join(" › ", itor.File, itor.Sheet, itor.cell())

		if position == "" {
			block = append(block, "  "+strings.Join(message, "\n  ")+"\n")
			continue
		} // if

		block = append(block, "  "+join("   ", position, itor.Field)+"\n    "+strings.Join(message, "\n    ")+"\n")
	} // for

	return strings.Join(block, "\n")
}

// GitHub 轉成 GitHub Actions 的錯誤註記; directory 是設定檔目錄相對於工作目錄的路徑
func GitHub(issue []Issue, directory string) string {
	escape := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	escapeProperty := strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C")
	result := strings.Builder{}

	for _, itor := range issue {
		property := []string{}

		if itor.File != "" {
			property = append(property, "file="+escapeProperty.Replace(path.Join(directory, itor.File)))
		} // if

		if itor.Row > 0 && itor.Column <= 0 {
			property = append(property, "line="+strconv.Itoa(itor.Row))
		} else if title := join(" ", join(" › ", itor.Sheet, itor.cell()), itor.Field); title != "" {
			property = append(property, "title="+escapeProperty.Replace(title))
		} // if

		result.WriteString(join(" ", "::error", strings.Join(property, ",")) + "::" + escape.Replace(itor.Message) + "\n")
	} // for

	return result.String()
}

// join 以分隔字串連接不是空白的內容
func join(separator string, text ...string) string {
	return strings.Join(slices.DeleteFunc(text, func(itor string) bool { return itor == "" }), separator)
}
