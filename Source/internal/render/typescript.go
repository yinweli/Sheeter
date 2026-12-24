package render

import (
	"fmt"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// safeInteger number 能正確表示的最大整數
const safeInteger = 1<<53 - 1

// renderTypeScript 產生讀取資料的 TypeScript 程式碼
func renderTypeScript(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "typescript",
		function:  template.FuncMap{"comment": commentTypeScript, "kind": kindTypeScript, "read": readTypeScript},
		all:       "sheeter.ts",
		format:    keep,
	}.render(item)
}

// checkTypeScript 檢查 number 能不能正確表示內容, 見 Design/1.4.TypeScript程式碼「整數的範圍」
func checkTypeScript(item *table.Table) []report.Issue {
	var issue []report.Issue

	for i, column := range item.Column {
		if column.Type.Name != "long" {
			continue
		} // if

		for _, record := range item.Record {
			value, ok := record.Value[i].([]int64)

			if one, single := record.Value[i].(int64); single {
				value, ok = []int64{one}, true
			} // if

			if ok == false { // 內容有錯, 已經回報過
				continue
			} // if

			for _, itor := range value {
				if itor >= -safeInteger && itor <= safeInteger {
					continue
				} // if

				position := column.Position(item)
				position.Row = record.Row
				position.Message = fmt.Sprintf("「%d」超出 TypeScript 能正確表示的整數範圍（%d 到 %d），請把型別改為 string，或不輸出到 TypeScript", itor, -safeInteger, safeInteger)
				issue = append(issue, position)
			} // for
		} // for
	} // for

	return issue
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
