package render

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"path"
	"slices"
	"strings"
	"text/template"
	"unicode"

	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

//go:embed *.tmpl
var source embed.FS

// Go 產生讀取資料的 Go 程式碼, 依檔名排序
func Go(item []*table.Table) (file []File, err error) {
	code, err := template.New("").Funcs(template.FuncMap{
		"comment": comment,
		"file":    table.FileName,
		"source":  func(item *table.Table) string { return path.Base(item.File) + " › " + item.Sheet },
	}).ParseFS(source, "*.tmpl")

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

		content, err := format.Source(buffer.Bytes())

		if err != nil {
			return fmt.Errorf("無法產生 %s：%w", name, err)
		} // if

		file = append(file, File{Name: name, Content: content})
		return nil
	}

	for _, itor := range item {
		if err = render(table.FileName(itor.Name)+".go", "table.tmpl", itor); err != nil {
			return nil, err
		} // if
	} // for

	if err = render("sheeter.go", "sheeter.tmpl", item); err != nil {
		return nil, err
	} // if

	slices.SortFunc(file, func(l, r File) int { return strings.Compare(l.Name, r.Name) })
	return file, nil
}

// comment 整理成一行註解; 換行改為空格, 並移除 Go 原始碼不允許的字元
func comment(text string) string {
	text = strings.Join(strings.Fields(text), " ")

	if strings.HasPrefix(text, "+build") { // Go 會把它當成編譯條件
		text = "註解：" + text
	} // if

	return strings.Map(func(itor rune) rune {
		if unicode.IsControl(itor) || itor == '\uFEFF' {
			return -1
		} // if

		return itor
	}, text)
}
