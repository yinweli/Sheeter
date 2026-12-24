package render

import (
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// renderTypeScript 產生讀取資料的 TypeScript 程式碼
func renderTypeScript(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "typescript",
		function:  template.FuncMap{"comment": commentTypeScript, "kind": kindTypeScript, "read": readTypeScript},
		all:       "sheeter.ts",
		format:    keep,
	}.render(item)
}

// checkTypeScript 檢查名稱的限制; TypeScript 只有整數的範圍有限制, 見 CheckInteger
func checkTypeScript(*table.Table) []report.Issue {
	return nil
}

// kindTypeScript 取得對應的型別
func kindTypeScript(kind table.Type) string {
	name := map[string]string{"bool": "boolean", "int": "number", "long": "number", "float": "number", "double": "number", "string": "string"}[kind.Name]

	if kind.Array {
		return name + "[]"
	} // if

	return name
}

// readTypeScript 取得讀取這個型別的函式, 定義在 sheeter.tmpl
func readTypeScript(kind table.Type) string {
	name := "read" + strings.ToUpper(kind.Name[:1]) + kind.Name[1:]

	if kind.Array {
		return name + "Array"
	} // if

	return name
}

// commentTypeScript 整理註解
func commentTypeScript(text string) string {
	text = strings.ReplaceAll(oneLine(text), "*/", "* /")

	if strings.HasPrefix(text, "@") { // TypeScript 會把它當成指示, 例如 @ts-ignore
		return "註解：" + text
	} // if

	return text
}
