package render

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// reserveGDScript 不能當成變數的名稱
var reserveGDScript = strings.Fields(`
	if elif else for while break continue pass return class class_name extends is in as self super signal func static const enum var
	breakpoint preload await yield assert void and or not null true false namespace trait
	int float bool
	script script_changed property_list_changed
`)

var (
	wordGDScript    = regexp.MustCompile(`([a-z0-9])([A-Z])`)   // 小寫字母或數字後面接大寫字母
	acronymGDScript = regexp.MustCompile(`([A-Z])([A-Z][a-z])`) // 連續的大寫字母後面接小寫字母
)

// renderGDScript 產生讀取資料的 GDScript 程式碼
func renderGDScript(item []*table.Table) (file []File, err error) {
	return coder{
		directory: "gdscript",
		function: template.FuncMap{
			"array":    func(name string) table.Type { return table.Type{Name: name, Array: true} },
			"comment":  commentGDScript,
			"empty":    emptyGDScript,
			"kind":     kindGDScript,
			"name":     nameGDScript,
			"read":     readGDScript,
			"single":   func(name string) table.Type { return table.Type{Name: name} },
			"typeName": table.TypeName,
		},
		all:    "sheeter.gd",
		format: keep,
	}.render(item)
}

// checkGDScript 檢查名稱的限制, 見 Design/1.6.GDScript程式碼「名稱的限制」
func checkGDScript(item *table.Table) []report.Issue {
	var issue []report.Issue

	if item.Name == "ZIP" { // ZIPReader 是 Godot 的類別
		issue = append(issue, report.Issue{File: item.File, Sheet: item.Sheet, Message: "輸出 GDScript 時，表格不可命名為 ZIP"})
	} // if

	exist := map[string]string{} // 轉換後的名稱與原本的名稱

	for _, itor := range item.Column {
		if itor.Name == "" { // 已經回報過
			continue
		} // if

		name := nameGDScript(itor.Name)
		other, ok := exist[name]

		if ok == false {
			exist[name] = itor.Name
			continue
		} // if

		if other != itor.Name { // 原本的名稱相同時已經回報過
			position := itor.Position(item)
			position.Message = fmt.Sprintf("輸出 GDScript 時，欄位的名稱與「%s」相同，都是 %s", other, name)
			issue = append(issue, position)
		} // if
	} // for

	return issue
}

// nameGDScript 轉換名稱, 見 Design/1.6.GDScript程式碼「名稱的轉換」
func nameGDScript(name string) string {
	name = wordGDScript.ReplaceAllString(name, "${1}_${2}")
	name = strings.ToLower(acronymGDScript.ReplaceAllString(name, "${1}_${2}"))

	if slices.Contains(reserveGDScript, name) {
		return name + "_"
	} // if

	return name
}

// kindGDScript 取得對應的型別
func kindGDScript(kind table.Type) string {
	name := map[string]string{"bool": "bool", "int": "int", "long": "int", "float": "float", "double": "float", "string": "String"}[kind.Name]

	if kind.Array {
		return "Array[" + name + "]"
	} // if

	return name
}

// emptyGDScript 取得初始值
func emptyGDScript(kind table.Type) string {
	if kind.Array {
		return "[]"
	} // if

	return map[string]string{"bool": "false", "int": "0", "float": "0.0", "String": `""`}[kindGDScript(kind)]
}

// readGDScript 取得讀取這個型別的函式, 定義在 sheeter.tmpl
func readGDScript(kind table.Type) string {
	if kind.Array {
		return "read_" + kind.Name + "_list"
	} // if

	return "read_" + kind.Name
}

// commentGDScript 整理註解; 方括號會被當成格式標記
func commentGDScript(text string) string {
	text = strings.ReplaceAll(oneLine(text), "[", "[lb]")

	if strings.HasPrefix(text, "@") { // Godot 會把它當成標記, 例如 @deprecated
		return "註解：" + text
	} // if

	return text
}
