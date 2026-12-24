// Package table 實作表格的規則: 表頭, 型別, 資料列與跨表引用
package table

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

const (
	rowTag  = 1 // 標籤列
	rowType = 2 // 型別列
	rowName = 3 // 名稱列
	rowNote = 4 // 註解列
	rowData = 5 // 資料開始的列

	columnOutput = 1 // 輸出欄
	columnKey    = 2 // 索引欄
)

// Table 表格
type Table struct {
	Name   string      // 表格名稱, 空字串表示檔名或工作表名稱不正確
	Vague  bool        // 有標籤不正確, 不能確定輸出到哪些組
	File   string      // 檔案路徑
	Sheet  string      // 工作表名稱
	Unsure bool        // 有索引無法解析, 不能確定缺少哪些索引
	Column []Column    // 輸出到任何一組的欄位, 第一個是索引; 表頭有錯的欄位也在內
	Hidden []Column    // 有標籤但不輸出到任何一組的欄位
	Record []Record    // 輸出的資料
	Key    map[any]int // 索引所在的列, 包含其他欄位有錯的資料
}

// Column 欄位
type Column struct {
	Index int    // 欄號, 從 1 開始
	Name  string // 名稱
	Note  string // 註解
	Tag   string // 標籤; 只有一組輸出時, 索引欄是空字串
	Type  Type   // 型別, 不正確時是零值
}

// Position 取得名稱列的位置, 供其他套件回報錯誤
func (this Column) Position(item *Table) report.Issue {
	return report.Issue{File: item.File, Sheet: item.Sheet, Row: rowName, Column: this.Index, Field: this.Name}
}

// Record 一筆資料
type Record struct {
	Row   int   // 列號, 從 1 開始
	Value []any // 與輸出的欄位順序相同, nil 表示內容有錯; 陣列有錯時只有正確的元素
}

// Parse 解析工作表; tag 是各組輸出的標籤; 工作表完全空白時 result 是 nil
func Parse(file string, sheet excel.Sheet, tag ...string) (result *Table, issue []report.Issue) {
	if slices.ContainsFunc(sheet.Row, func(row excel.Row) bool {
		return slices.ContainsFunc(row.Cell, func(cell excel.Cell) bool { return blank(cell) == false })
	}) == false {
		return nil, nil
	} // if

	parse := &parser{
		sheet: sheet,
		tag:   strings.Join(tag, ""),
		many:  len(tag) > 1,
		table: &Table{File: file, Sheet: sheet.Name, Key: map[any]int{}},
		field: map[int]string{},
	}
	parse.name()
	parse.header()
	parse.record()
	return parse.table, parse.issue
}

// Select 取出輸出到一組的欄位與資料, 不輸出到這一組時回傳 nil; tag 是這一組的標籤, only 表示只有一組輸出
//
// 見 Design/1.0.表格規則「表格輸出到哪一組」
func (this *Table) Select(tag string, only bool) *Table {
	index := []int{} // 這一組的欄位在 Column 中的順序
	match := only

	for i, itor := range this.Column {
		ok := strings.ContainsAny(itor.Tag, tag)
		match = match || ok

		if ok || itor.Index == columnKey {
			index = append(index, i)
		} // if
	} // for

	if match == false {
		return nil
	} // if

	if len(index) == len(this.Column) {
		return this
	} // if

	result := &Table{Name: this.Name, File: this.File, Sheet: this.Sheet, Record: make([]Record, 0, len(this.Record))}

	for _, itor := range index {
		result.Column = append(result.Column, this.Column[itor])
	} // for

	for _, itor := range this.Record {
		value := make([]any, 0, len(index))

		for _, i := range index {
			value = append(value, itor.Value[i])
		} // for

		result.Record = append(result.Record, Record{Row: itor.Row, Value: value})
	} // for

	return result
}

// parser 解析一張工作表
type parser struct {
	sheet excel.Sheet
	tag   string // 所有組別的標籤
	many  bool   // 是否有兩組以上的輸出
	table *Table
	field map[int]string // 有標籤的欄位與索引欄, 名稱有錯時是空字串
	issue []report.Issue
}

// add 新增錯誤
func (this *parser) add(row, column int, message string) {
	this.issue = append(this.issue, report.Issue{
		File:    this.table.File,
		Sheet:   this.table.Sheet,
		Row:     row,
		Column:  column,
		Field:   this.field[column],
		Message: message,
	})
}

// name 檢查檔名與工作表名稱, 並組成表格名稱
func (this *parser) name() {
	file, sheet := baseName(this.table.File), this.table.Sheet
	valid := true

	if nameFile.MatchString(file) == false {
		valid = false
		this.issue = append(this.issue, report.Issue{File: this.table.File, Message: "檔名只能使用英文字母、數字與底線，並以英文字母開頭"})
	} // if

	if nameSheet.MatchString(sheet) == false {
		valid = false
		this.issue = append(this.issue, report.Issue{File: this.table.File, Sheet: sheet, Message: "工作表名稱只能使用英文字母、數字與底線"})
	} // if

	if valid {
		this.table.Name = joinName(file, sheet)
	} // if
}

// header 解析表頭
func (this *parser) header() {
	head := [rowData]map[int]excel.Cell{}
	width := columnKey

	for i := range head {
		head[i] = map[int]excel.Cell{}
	} // for

	for _, row := range this.sheet.Row {
		if row.Index >= rowData {
			break
		} // if

		for _, itor := range row.Cell {
			head[row.Index][itor.Column] = itor
			width = max(width, itor.Column)
		} // for
	} // for

	exist := map[string]int{} // 名稱所在的欄

	for column := columnKey; column <= width; column++ {
		if column != columnKey && blank(head[rowTag][column]) {
			continue
		} // if

		this.column(column, head, exist)
	} // for

	if this.many && len(this.field) == 1 && blank(head[rowTag][columnKey]) && this.covered(rowTag, columnKey) == false {
		this.table.Vague = true
		this.add(rowTag, columnKey, "所有欄位都沒有標籤，無法決定輸出到哪一組")
	} // if

	for _, itor := range this.sheet.Merge {
		if this.many == false && itor.Bottom == rowTag && itor.Right <= columnKey { // 輸出欄與索引欄的標籤列不檢查
			continue
		} // if

		if itor.Top < rowData && this.touch(itor, func(column int) bool { _, ok := this.field[column]; return ok }) {
			this.table.Vague = this.table.Vague || itor.Top == rowTag
			this.add(itor.Top, itor.Left, "不可使用合併儲存格")
		} // if
	} // for
}

// column 解析一個欄位的表頭
func (this *parser) column(column int, head [rowData]map[int]excel.Cell, exist map[string]int) {
	this.field[column] = ""
	name, nameErr := text(head[rowName][column])

	if nameErr == nil {
		switch {
		case name == "":
			nameErr = fmt.Errorf("名稱不可空白")

		case nameFile.MatchString(name) == false:
			nameErr = fmt.Errorf("名稱「%s」只能使用英文字母、數字與底線，並以英文字母開頭", name)

		default:
			name = capital(name)
			this.field[column] = name

			if other, ok := exist[name]; ok {
				nameErr = fmt.Errorf("名稱「%s」與 %s 欄重複", name, report.ColumnName(other))
			} else {
				exist[name] = column
			} // if
		} // switch
	} // if

	if nameErr != nil && (name != "" || this.covered(rowName, column) == false) {
		this.add(rowName, column, nameErr.Error())
	} // if

	tag := ""
	if column != columnKey || this.many { // 只有一組輸出時, 不檢查索引欄的標籤
		var err error
		tag, err = text(head[rowTag][column])

		if err == nil && tag != "" && nameTag.MatchString(tag) == false {
			err = fmt.Errorf("標籤「%s」只能使用英文字母與數字", tag)
		} // if

		if err != nil {
			this.table.Vague = true
			this.add(rowTag, column, err.Error())
		} // if
	} // if

	kind := Type{}
	kindText, err := text(head[rowType][column])

	if err == nil {
		kind, err = ParseType(kindText)
	} // if

	if err == nil && column == columnKey && kind.Key() == false {
		err = fmt.Errorf("索引的型別只能是 int、long 或 string")
	} // if

	if err != nil {
		kind = Type{}

		if kindText != "" || this.covered(rowType, column) == false {
			this.add(rowType, column, err.Error())
		} // if
	} // if

	note, noteErr := text(head[rowNote][column])

	if noteErr != nil {
		this.add(rowNote, column, noteErr.Error())
	} // if

	result := Column{Index: column, Name: name, Note: note, Tag: tag, Type: kind}

	if column == columnKey || strings.ContainsAny(tag, this.tag) {
		this.table.Column = append(this.table.Column, result)
	} else {
		this.table.Hidden = append(this.table.Hidden, result)
	} // if
}

// touch 合併儲存格是否包含指定的欄
func (this *parser) touch(area excel.Range, match func(column int) bool) bool {
	for i := area.Left; i <= area.Right; i++ {
		if match(i) {
			return true
		} // if
	} // for

	return false
}

// covered 是否被合併儲存格蓋住; 內容在合併範圍的左上角, 所以空白是合併造成的, 不必再回報
func (this *parser) covered(row, column int) bool {
	return slices.ContainsFunc(this.sheet.Merge, func(itor excel.Range) bool {
		inside := row >= itor.Top && row <= itor.Bottom && column >= itor.Left && column <= itor.Right
		return inside && (row != itor.Top || column != itor.Left)
	})
}

// text 取得表頭的文字
func text(cell excel.Cell) (result string, err error) {
	value, err := Type{Name: "string"}.Parse(cell)

	if err != nil {
		return "", err
	} // if

	return value.(string), nil
}

// blank 儲存格是否空白; 只有空白字元也是空白
func blank(cell excel.Cell) bool {
	return cell.Kind != excel.KindError && cell.Kind != excel.KindNoResult && strings.TrimSpace(cell.Text) == ""
}
