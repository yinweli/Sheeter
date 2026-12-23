package render

import (
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// renderCSharp 產生讀取資料的 C# 程式碼
func renderCSharp(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "csharp",
		function: template.FuncMap{
			"comment": commentCSharp,
			"empty":   emptyCSharp,
			"hide":    hideCSharp,
			"kind":    kindCSharp,
			"read":    readCSharp,
		},
		name:   func(name string) string { return name + ".cs" },
		all:    "Sheeter.cs",
		format: func(data []byte) (result []byte, err error) { return data, nil },
	}.render(item)
}

// checkCSharp 檢查名稱的限制, 見 Design/1.3.CSharp程式碼「名稱的限制」
func checkCSharp(item *table.Table) []report.Issue {
	var issue []report.Issue

	if strings.EqualFold(item.Name, "FileName") {
		issue = append(issue, report.Issue{File: item.File, Sheet: item.Sheet, Message: fmt.Sprintf("輸出 C# 時，表格不可命名為 %s", item.Name)})
	} // if

	for _, itor := range item.Column {
		if itor.Name == item.Name {
			position := itor.Position(item)
			position.Message = fmt.Sprintf("輸出 C# 時，欄位不可與表格同名「%s」", itor.Name)
			issue = append(issue, position)
		} // if
	} // for

	return issue
}

// kindCSharp 取得對應的型別
func kindCSharp(kind table.Type) string {
	name := map[string]string{"bool": "bool", "int": "int", "long": "long", "float": "float", "double": "double", "string": "string"}[kind.Name]

	if kind.Array {
		return name + "[]"
	} // if

	return name
}

// emptyCSharp 取得初始值; 啟用 nullable 時, 不可是 null 的內容都要有初始值
func emptyCSharp(kind table.Type) string {
	if kind.Array {
		kind.Array = false
		return " = global::System.Array.Empty<" + kindCSharp(kind) + ">();"
	} // if

	if kind.Name == "string" {
		return ` = "";`
	} // if

	return ""
}

// readCSharp 取得讀取這個型別的函式, 定義在 sheeter.tmpl
func readCSharp(kind table.Type) string {
	name := "read" + strings.ToUpper(kind.Name[:1]) + kind.Name[1:]

	if kind.Array {
		return "readArray(json." + name + ")"
	} // if

	return name + "()"
}

// hideCSharp 與 object 的成員同名時, 必須註明是刻意隱藏, 否則會出現警告
func hideCSharp(name string) string {
	if slices.Contains([]string{"Equals", "GetHashCode", "GetType", "MemberwiseClone", "ReferenceEquals", "ToString"}, name) {
		return "new "
	} // if

	return ""
}

// commentCSharp 整理註解; 內容會放在 XML 中
func commentCSharp(text string) string {
	text = strings.Map(func(itor rune) rune {
		if itor == '\uFFFE' || itor == '\uFFFF' { // XML 不允許的字元
			return -1
		} // if

		return itor
	}, oneLine(text))
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}
