package render

import (
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// macroCpp 標準函式庫的巨集中, 較可能成為表格或欄位名稱的部分
var macroCpp = []string{"NULL", "EOF", "NAN", "INFINITY", "DOMAIN", "SING", "OVERFLOW", "UNDERFLOW", "TLOSS", "PLOSS"}

// renderCpp 產生讀取資料的 C++ 程式碼
func renderCpp(item []*table.Table) (file []File, err error) {
	for _, itor := range []struct{ directory, name string }{{"cpp/source", "sheeter.cpp"}, {"cpp/header", "sheeter.h"}} {
		result, err := coder{
			directory: itor.directory,
			function:  template.FuncMap{"comment": commentCpp, "empty": emptyCpp, "key": keyCpp, "kind": kindCpp, "text": textCpp},
			all:       itor.name,
			format:    markCpp,
		}.render(item)

		if err != nil {
			return nil, err
		} // if

		file = append(file, result...)
	} // for

	return file, nil
}

// checkCpp 檢查名稱的限制, 見 Design/1.7.Cpp程式碼「名稱的限制」
func checkCpp(item *table.Table) []report.Issue {
	var issue []report.Issue

	if slices.Contains(macroCpp, item.Name) {
		issue = append(issue, report.Issue{File: item.File, Sheet: item.Sheet, Message: fmt.Sprintf("輸出 C++ 時，表格不可命名為 %s", item.Name)})
	} // if

	for _, itor := range item.Column {
		position := itor.Position(item)

		if slices.Contains(macroCpp, itor.Name) {
			position.Message = fmt.Sprintf("輸出 C++ 時，欄位不可命名為 %s", itor.Name)
			issue = append(issue, position)
			continue
		} // if

		if itor.Name != "" && itor.Name == item.Name { // 名稱都空白時已經回報過
			position.Message = fmt.Sprintf("輸出 C++ 時，欄位不可與表格同名「%s」", itor.Name)
			issue = append(issue, position)
		} // if
	} // for

	return issue
}

// markCpp 加上 BOM; 沒有 BOM 時 MSVC 會以系統的編碼讀取, 中文註解會讓後面的程式碼失去作用
func markCpp(data []byte) (result []byte, err error) {
	return append([]byte("\uFEFF"), data...), nil
}

// kindCpp 取得對應的型別
func kindCpp(kind table.Type) string {
	name := map[string]string{
		"bool": "bool", "int": "::std::int32_t", "long": "::std::int64_t", "float": "float", "double": "double", "string": "::std::string",
	}[kind.Name]

	if kind.Array {
		return "::std::vector<" + name + ">"
	} // if

	return name
}

// keyCpp 取得以索引查詢時的參數型別
func keyCpp(kind table.Type) string {
	if kind.Name == "string" {
		return "const " + kindCpp(kind) + "&"
	} // if

	return kindCpp(kind)
}

// emptyCpp 取得初始值; 文字與陣列原本就是空的
func emptyCpp(kind table.Type) string {
	if kind.Array || kind.Name == "string" {
		return ""
	} // if

	if kind.Name == "bool" {
		return " = false"
	} // if

	return " = 0"
}

// commentCpp 整理註解; 結尾是反斜線時, 下一行也會變成註解. 反斜線後面有空白, 或以 ??/ 表示時也一樣
func commentCpp(text string) string {
	text = strings.Map(func(itor rune) rune {
		if itor >= '\u202A' && itor <= '\u202E' || itor >= '\u2066' && itor <= '\u2069' { // 控制文字方向的字元會產生警告
			return -1
		} // if

		return itor
	}, oneLine(text))

	for {
		short := strings.TrimSuffix(strings.TrimRight(text, `\ `), "??/")

		if short == text {
			return text
		} // if

		text = short
	} // for
}

// textCpp 以跳脫字元寫出 UTF-8 的文字, 不受編譯器的編碼設定影響. 八進位固定是 3 個數字, 不會與後面的文字混在一起
func textCpp(text string) string {
	result := strings.Builder{}
	result.WriteByte('"')

	for i := range len(text) {
		if itor := text[i]; itor >= ' ' && itor <= '~' && itor != '"' && itor != '\\' {
			result.WriteByte(itor)
		} else {
			fmt.Fprintf(&result, `\%03o`, itor)
		} // if
	} // for

	result.WriteByte('"')
	return result.String()
}
