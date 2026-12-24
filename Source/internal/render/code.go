package render

import (
	"bytes"
	"embed"
	"fmt"
	"path"
	"slices"
	"strings"
	"text/template"
	"unicode"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

//go:embed template
var source embed.FS

// Language 一種語言的程式碼
type Language struct {
	Short  string                                             // 語言的名稱, 只有不能正確表示所有長整數的語言才有, 見 CheckInteger
	Check  func(item *table.Table) []report.Issue             // 檢查名稱與內容的限制
	Render func(item []*table.Table) (file []File, err error) // 產生程式碼, 依檔名排序
}

// Find 取得語言; name 是設定檔中的名稱, 由 config 確認過
func Find(name string) Language {
	return map[string]Language{
		"go":         {Check: checkGo, Render: renderGo},
		"csharp":     {Check: checkCSharp, Render: renderCSharp},
		"typescript": {Short: "TypeScript", Check: checkTypeScript, Render: renderTypeScript},
		"python":     {Check: checkPython, Render: renderPython},
		"gdscript":   {Short: "GDScript", Check: checkGDScript, Render: renderGDScript},
		"cpp":        {Check: checkCpp, Render: renderCpp},
	}[name]
}

// coder 以模板產生一種語言的程式碼
type coder struct {
	directory string                                       // 模板的目錄
	function  template.FuncMap                             // 模板使用的函式
	name      func(name string) string                     // 取得表格的檔名, nil 表示所有內容放在同一個檔案
	all       string                                       // 所有表格的集合的檔名
	format    func(data []byte) (result []byte, err error) // 整理排版
}

// render 產生程式碼; 每張表格使用 table.tmpl, 所有表格的集合使用 sheeter.tmpl. 放在同一個檔案時只使用 sheeter.tmpl
func (this coder) render(item []*table.Table) (file []File, err error) {
	code, err := template.New("").Funcs(template.FuncMap{
		"file":   table.FileName,
		"source": func(item *table.Table) string { return path.Base(item.File) + " › " + item.Sheet },
	}).Funcs(this.function).ParseFS(source, path.Join("template", this.directory, "*.tmpl"))

	if err != nil {
		return nil, fmt.Errorf("程式碼模板錯誤：%w", err)
	} // if

	item = slices.Clone(item)
	slices.SortFunc(item, func(l, r *table.Table) int { return strings.Compare(l.Name, r.Name) })
	render := func(name, template string, data any) error {
		buffer := bytes.Buffer{}

		if err := code.ExecuteTemplate(&buffer, template, data); err != nil {
			return fmt.Errorf("無法產生 %s：%w", name, err)
		} // if

		content, err := this.format(buffer.Bytes())

		if err != nil {
			return fmt.Errorf("無法產生 %s：%w", name, err)
		} // if

		file = append(file, File{Name: name, Content: content})
		return nil
	}

	if this.name != nil {
		for _, itor := range item {
			if err = render(this.name(itor.Name), "table.tmpl", itor); err != nil {
				return nil, err
			} // if
		} // for
	} // if

	if err = render(this.all, "sheeter.tmpl", item); err != nil {
		return nil, err
	} // if

	slices.SortFunc(file, func(l, r File) int { return strings.Compare(l.Name, r.Name) })
	return file, nil
}

// keep 模板的內容已經排版, 不需要整理
func keep(data []byte) (result []byte, err error) {
	return data, nil
}

// oneLine 把註解整理成一行; 連續的空白字元改為一個空格, 並移除控制字元
func oneLine(text string) string {
	return strings.Map(func(itor rune) rune {
		if unicode.IsControl(itor) || itor == '\uFEFF' { // Go 原始碼不允許 BOM
			return -1
		} // if

		return itor
	}, strings.Join(strings.Fields(text), " "))
}
