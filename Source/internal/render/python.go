package render

import (
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// renderPython 產生讀取資料的 Python 程式碼
func renderPython(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "python",
		function:  template.FuncMap{"comment": commentPython, "kind": kindPython, "read": readPython},
		all:       "sheeter.py",
		format:    keep,
	}.render(item)
}

// checkPython 檢查名稱的限制, 見 Design/1.5.Python程式碼「名稱的限制」
func checkPython(item *table.Table) []report.Issue {
	var issue []report.Issue

	keyword := []string{"None", "True", "False"} // 其他保留字都以小寫字母開頭

	if slices.Contains(keyword, item.Name) {
		issue = append(issue, report.Issue{File: item.File, Sheet: item.Sheet, Message: fmt.Sprintf("輸出 Python 時，表格不可命名為 %s", item.Name)})
	} // if

	for _, itor := range item.Column {
		if slices.Contains(keyword, itor.Name) {
			position := itor.Position(item)
			position.Message = fmt.Sprintf("輸出 Python 時，欄位不可命名為 %s", itor.Name)
			issue = append(issue, position)
		} // if
	} // for

	return issue
}

// kindPython 取得對應的型別
func kindPython(kind table.Type) string {
	name := map[string]string{"bool": "bool", "int": "int", "long": "int", "float": "float", "double": "float", "string": "str"}[kind.Name]

	if kind.Array {
		return "list[" + name + "]"
	} // if

	return name
}

// readPython 取得讀取這個型別的函式, 定義在 sheeter.tmpl
func readPython(kind table.Type) string {
	if kind.Array {
		return "read_" + kind.Name + "_list"
	} // if

	return "read_" + kind.Name
}

// commentPython 整理註解; 內容會放在文件字串中
func commentPython(text string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(oneLine(text))
}
