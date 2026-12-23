// Package workbook 以文字描述產生 Excel 檔案, 只供測試使用
package workbook

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Sheet 工作表
//
// 儲存格可以是 nil, string, int, float64, bool, Cell 或內容與 Cell 相同的 map; nil 與空字串不產生儲存格
type Sheet struct {
	Name  string   `yaml:"sheet"`
	Row   [][]any  `yaml:"row"`
	Merge []string `yaml:"merge"`
}

// Cell 需要指定格式, 公式或錯誤值的儲存格
type Cell struct {
	Value   any    // 內容; 有公式而沒有內容時, 表示公式沒有計算結果
	Format  string // 數字格式, 例如 0%
	Formula string // 公式
	Error   string // 錯誤值, 例如 #N/A
}

const (
	namespace    = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	relationship = "http://schemas.openxmlformats.org/officeDocument/2006/relationships"
	packages     = "http://schemas.openxmlformats.org/package/2006/relationships"
	header       = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
)

// builtin Excel 內建的數字格式
var builtin = map[string]int{"": 0, "General": 0, "0": 1, "#,##0": 3, "0%": 9, "yyyy/m/d": 14, "@": 49}

// Write 產生 Excel 檔案
func Write(path string, sheet []Sheet) error {
	part, err := Part(sheet)

	if err != nil {
		return err
	} // if

	return WritePart(path, part)
}

// WritePart 以各部分的內容產生檔案, 用來製作特殊或損壞的檔案
func WritePart(path string, part map[string]string) error {
	file, err := os.Create(path)

	if err != nil {
		return err
	} // if

	defer func() { _ = file.Close() }()
	archive := zip.NewWriter(file)

	for _, itor := range slices.Sorted(maps.Keys(part)) {
		writer, err := archive.Create(itor)

		if err != nil {
			return err
		} // if

		if _, err = writer.Write([]byte(part[itor])); err != nil {
			return err
		} // if
	} // for

	return archive.Close()
}

// Part 產生 Excel 檔案中各部分的內容
func Part(sheet []Sheet) (part map[string]string, err error) {
	build := &builder{index: map[string]int{}, format: []string{""}}
	part = map[string]string{
		"_rels/.rels": header + `<Relationships xmlns="` + packages + `"><Relationship Id="rId1" Type="` + relationship + `/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
	}
	content := `<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`
	list, relation := "", ""

	for i, itor := range sheet {
		text, err := build.sheet(itor)

		if err != nil {
			return nil, fmt.Errorf("%s: %w", itor.Name, err)
		} // if

		number := strconv.Itoa(i + 1)
		part["xl/worksheets/sheet"+number+".xml"] = text
		content += `<Override PartName="/xl/worksheets/sheet` + number + `.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`
		list += `<sheet name="` + escape(itor.Name) + `" sheetId="` + number + `" r:id="rId` + number + `"/>`
		relation += `<Relationship Id="rId` + number + `" Type="` + relationship + `/worksheet" Target="worksheets/sheet` + number + `.xml"/>`
	} // for

	relation += `<Relationship Id="rId1001" Type="` + relationship + `/styles" Target="styles.xml"/><Relationship Id="rId1002" Type="` + relationship + `/sharedStrings" Target="sharedStrings.xml"/>`
	content += `<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/><Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>`
	part["[Content_Types].xml"] = header + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` + content + `</Types>`
	part["xl/workbook.xml"] = header + `<workbook ` + namespace + ` xmlns:r="` + relationship + `"><sheets>` + list + `</sheets></workbook>`
	part["xl/_rels/workbook.xml.rels"] = header + `<Relationships xmlns="` + packages + `">` + relation + `</Relationships>`
	part["xl/sharedStrings.xml"] = build.sharedString()
	part["xl/styles.xml"] = build.style()
	return part, nil
}

// builder 收集所有工作表共用的文字與格式
type builder struct {
	text   []string
	index  map[string]int
	format []string
}

// sheet 產生工作表
func (this *builder) sheet(sheet Sheet) (result string, err error) {
	text := strings.Builder{}
	text.WriteString(header + `<worksheet ` + namespace + `><sheetData>`)

	for i, row := range sheet.Row {
		text.WriteString(`<row r="` + strconv.Itoa(i+1) + `">`)

		for j, itor := range row {
			reference := Reference(i+1, j+1)
			cell, err := this.cell(reference, itor)

			if err != nil {
				return "", fmt.Errorf("%s: %w", reference, err)
			} // if

			text.WriteString(cell)
		} // for

		text.WriteString(`</row>`)
	} // for

	text.WriteString(`</sheetData>`)

	if len(sheet.Merge) > 0 {
		text.WriteString(`<mergeCells>`)

		for _, itor := range sheet.Merge {
			text.WriteString(`<mergeCell ref="` + itor + `"/>`)
		} // for

		text.WriteString(`</mergeCells>`)
	} // if

	text.WriteString(`</worksheet>`)
	return text.String(), nil
}

// cell 產生儲存格
func (this *builder) cell(reference string, value any) (result string, err error) {
	cell := Cell{Value: value}

	switch v := value.(type) {
	case Cell:
		cell = v

	case map[string]any: // 由 YAML 讀取的 Cell
		cell = Cell{Value: v["value"]}
		text := map[string]*string{"format": &cell.Format, "formula": &cell.Formula, "error": &cell.Error}

		for k, itor := range v {
			if target, ok := text[k]; ok {
				*target = fmt.Sprint(itor)
			} else if k != "value" {
				return "", fmt.Errorf("不認得的項目 %s", k)
			} // if
		} // for
	} // switch

	if (cell.Value == nil || cell.Value == "") && cell.Formula == "" && cell.Error == "" && cell.Format == "" {
		return "", nil
	} // if

	kind, text := "", ""

	switch v := cell.Value.(type) {
	case nil:

	case string:
		if cell.Formula != "" {
			kind, text = "str", escape(v)
			break
		} // if

		if _, ok := this.index[v]; ok == false {
			this.index[v] = len(this.text)
			this.text = append(this.text, v)
		} // if

		kind, text = "s", strconv.Itoa(this.index[v])

	case int:
		text = strconv.Itoa(v)

	case float64:
		text = strconv.FormatFloat(v, 'G', -1, 64)

	case bool:
		kind, text = "b", "0"

		if v {
			text = "1"
		} // if

	default:
		return "", fmt.Errorf("不支援的內容 %T", v)
	} // switch

	if cell.Error != "" {
		kind, text = "e", cell.Error
	} // if

	style := slices.Index(this.format, cell.Format)

	if style < 0 {
		style = len(this.format)
		this.format = append(this.format, cell.Format)
	} // if

	result = `<c r="` + reference + `" s="` + strconv.Itoa(style) + `"`

	if kind != "" {
		result += ` t="` + kind + `"`
	} // if

	result += `>`

	if cell.Formula != "" {
		result += `<f>` + escape(cell.Formula) + `</f>`
	} // if

	if text != "" {
		result += `<v>` + text + `</v>`
	} // if

	return result + `</c>`, nil
}

// sharedString 產生共用文字
func (this *builder) sharedString() string {
	text := strings.Builder{}
	text.WriteString(header + `<sst ` + namespace + `>`)

	for _, itor := range this.text {
		text.WriteString(`<si><t xml:space="preserve">` + escape(itor) + `</t></si>`)
	} // for

	text.WriteString(`</sst>`)
	return text.String()
}

// style 產生格式
func (this *builder) style() string {
	custom, list := "", ""

	for i, itor := range this.format {
		id, ok := builtin[itor]

		if ok == false {
			id = 164 + i
			custom += `<numFmt numFmtId="` + strconv.Itoa(id) + `" formatCode="` + escape(itor) + `"/>`
		} // if

		list += `<xf numFmtId="` + strconv.Itoa(id) + `"/>`
	} // for

	if custom != "" {
		custom = `<numFmts>` + custom + `</numFmts>`
	} // if

	return header + `<styleSheet ` + namespace + `>` + custom + `<cellXfs>` + list + `</cellXfs></styleSheet>`
}

// Reference 取得儲存格位置, 例如第 12 列第 4 欄是 D12
func Reference(row, column int) string {
	name := ""

	for column > 0 {
		column--
		name = string(rune('A'+column%26)) + name
		column /= 26
	} // for

	return name + strconv.Itoa(row)
}

// escape 轉換 XML 的特殊字元
func escape(text string) string {
	result := strings.Builder{}
	_ = xml.EscapeText(&result, []byte(text))
	return result.String()
}
