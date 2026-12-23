package table

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
)

// record 解析資料列
func (this *parser) record() {
	check := append([]int{columnOutput}, slices.Sorted(maps.Keys(this.field))...) // 判斷空白列的欄
	line := make([]excel.Cell, check[len(check)-1]+1)                             // 以欄號為索引
	output := map[int]bool{}                                                      // 輸出的列
	next, ended := rowData, false

	for _, row := range this.sheet.Row {
		if row.Index < rowData {
			continue
		} // if

		clear(line)

		for _, itor := range row.Cell {
			if itor.Column < len(line) {
				line[itor.Column] = itor
			} // if
		} // for

		first := slices.IndexFunc(check, func(itor int) bool { return blank(line[itor]) == false })

		if first < 0 {
			continue
		} // if

		for ended == false && next < row.Index {
			if slices.ContainsFunc(check, func(itor int) bool { return this.covered(next, itor) }) == false {
				ended = true
				this.add(row.Index, check[first], "前面有空白列，這裡以後的資料不會輸出")
			} // if

			next++
		} // for

		next = row.Index + 1
		mode := strings.TrimSpace(line[columnOutput].Text)

		if strings.EqualFold(mode, "ignore") {
			continue
		} // if

		if ended { // 已經回報過, 只留下索引, 避免引用這些資料的表格也出現錯誤
			if key, err := this.key(line); err == nil {
				this.table.Key[key] = row.Index
			} else {
				this.table.Unsure = true
			} // if

			continue
		} // if

		if blank(line[columnOutput]) == false {
			this.add(row.Index, columnOutput, "輸出欄只能空白或填 ignore")
		} // if

		output[row.Index] = true
		this.line(row.Index, line)
	} // for

	for _, itor := range this.sheet.Merge {
		if itor.Bottom < rowData || this.touch(itor, func(column int) bool {
			return column == columnOutput || slices.ContainsFunc(this.table.Column, func(itor Column) bool { return itor.Index == column })
		}) == false {
			continue
		} // if

		for i := max(itor.Top, rowData); i <= min(itor.Bottom, next-1); i++ {
			if output[i] {
				this.add(itor.Top, itor.Left, "不可使用合併儲存格")
				break
			} // if
		} // for
	} // for
}

// line 解析一筆資料
func (this *parser) line(row int, line []excel.Cell) {
	record := Record{Row: row, Value: make([]any, len(this.table.Column))}
	key, err := this.key(line)

	if err != nil {
		this.table.Unsure = true

		if blank(line[columnKey]) == false || this.covered(row, columnKey) == false {
			this.add(row, columnKey, err.Error())
		} // if
	} else if other, ok := this.table.Key[key]; ok {
		this.add(row, columnKey, fmt.Sprintf("索引「%v」與第 %d 列重複", key, other))
	} else {
		this.table.Key[key] = row
		record.Value[0] = key
	} // if

	for i, itor := range this.table.Column[1:] {
		value, err := itor.Type.Parse(line[itor.Index])

		if err != nil {
			this.add(row, itor.Index, err.Error())
			continue
		} // if

		record.Value[i+1] = value
	} // for

	this.table.Record = append(this.table.Record, record)
}

// key 解析索引
func (this *parser) key(line []excel.Cell) (result any, err error) {
	if blank(line[columnKey]) {
		return nil, fmt.Errorf("索引不可空白")
	} // if

	if result, err = this.table.Column[0].Type.Parse(line[columnKey]); err != nil {
		return nil, err
	} // if

	if unspecified(result) {
		return nil, fmt.Errorf("索引不可為 0")
	} // if

	return result, nil
}

// unspecified 引用的內容是否表示沒有指定: 整數 0 或空字串
func unspecified(value any) bool {
	return value == int32(0) || value == int64(0) || value == ""
}
