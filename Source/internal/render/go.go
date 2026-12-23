package render

import (
	"go/format"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// renderGo 產生讀取資料的 Go 程式碼
func renderGo(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "go",
		function:  template.FuncMap{"comment": commentGo, "kind": kindGo},
		name:      func(name string) string { return table.FileName(name) + ".go" },
		all:       "sheeter.go",
		format:    format.Source,
	}.render(item)
}

// checkGo 檢查名稱的限制; 所有表格都要遵守的限制由 table 檢查, Go 沒有其他限制
func checkGo(*table.Table) []report.Issue {
	return nil
}

// kindGo 取得對應的型別
func kindGo(kind table.Type) string {
	name := map[string]string{"bool": "bool", "int": "int32", "long": "int64", "float": "float32", "double": "float64", "string": "string"}[kind.Name]

	if kind.Array {
		return "[]" + name
	} // if

	return name
}

// commentGo 整理註解
func commentGo(text string) string {
	text = oneLine(text)

	if strings.HasPrefix(text, "+build") { // Go 會把它當成編譯條件
		return "註解：" + text
	} // if

	return text
}
