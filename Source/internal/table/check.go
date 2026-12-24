package table

import (
	"fmt"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

// Check 檢查表格之間的規則: 表格名稱與跨表引用; complete 是 false 時表示有檔案無法讀取, 不回報找不到表格
func Check(item []*Table, complete bool) []report.Issue {
	var issue []report.Issue

	exist := map[string][]*Table{} // 以小寫的名稱為索引
	exact := map[string]*Table{}

	for _, itor := range item {
		if itor.Name == "" { // 名稱有錯, 已經回報過
			complete = false
			continue
		} // if

		exist[strings.ToLower(itor.Name)] = append(exist[strings.ToLower(itor.Name)], itor)
		exact[itor.Name] = itor
	} // for

	for _, itor := range item {
		if itor.Name == "" {
			continue
		} // if

		same := exist[strings.ToLower(itor.Name)]
		message := ""

		if len(same) > 1 {
			other := same[0]

			if other == itor {
				other = same[1]
			} // if

			message = fmt.Sprintf("表格名稱 %s 與 %s › %s 重複", itor.Name, other.File, other.Sheet)
		} else if strings.EqualFold(itor.Name, "Sheeter") || strings.EqualFold(itor.Name, "Load") {
			message = fmt.Sprintf("表格不可命名為 %s", itor.Name)
		} else if other, ok := strings.CutSuffix(itor.Name, "Reader"); ok && exact[other] != nil {
			message = fmt.Sprintf("表格 %s 與表格 %s 產生的程式碼衝突，請改用其他名稱", itor.Name, other)
		} // if

		if message != "" {
			issue = append(issue, report.Issue{File: itor.File, Sheet: itor.Sheet, Message: message})
		} // if
	} // for

	for _, itor := range item {
		for i, column := range itor.Column {
			if target := checkType(itor, column, exist, complete, &issue); target != nil {
				checkValue(itor, i, target, &issue)
			} // if
		} // for

		for _, column := range itor.Hidden {
			checkType(itor, column, exist, complete, &issue)
		} // for
	} // for

	return issue
}

// checkType 檢查欄位引用的表格, 回傳可以用來檢查資料的表格
func checkType(item *Table, column Column, exist map[string][]*Table, complete bool, issue *[]report.Issue) *Table {
	name := column.Type.Reference

	if name == "" {
		return nil
	} // if

	target := exist[strings.ToLower(name)]
	message := ""

	switch {
	case len(target) == 0 || (len(target) == 1 && target[0].Name != name):
		if complete || len(target) > 0 {
			message = fmt.Sprintf("找不到表格「%s」", name)
		} // if

	case len(target) > 1 || target[0].Column[0].Type == (Type{}): // 已經回報過其他錯誤

	case target[0].Column[0].Type.Name != column.Type.Name:
		message = fmt.Sprintf("表格 %s 的索引是 %s，不能用 %s 引用", name, target[0].Column[0].Type.Name, column.Type.Name)

	default:
		return target[0]
	} // switch

	if message != "" {
		*issue = append(*issue, report.Issue{File: item.File, Sheet: item.Sheet, Row: rowType, Column: column.Index, Field: column.Name, Message: message})
	} // if

	return nil
}

// checkValue 檢查引用的內容; index 是欄位在輸出欄位中的順序
func checkValue(item *Table, index int, target *Table, issue *[]report.Issue) {
	if target.Unsure { // 已經回報過索引的錯誤, 找不到的可能就是那一個
		return
	} // if

	column := item.Column[index]

	for _, itor := range item.Record {
		for _, value := range element(itor.Value[index]) {
			if _, ok := target.Key[value]; ok || unspecified(value) {
				continue
			} // if

			*issue = append(*issue, report.Issue{
				File:    item.File,
				Sheet:   item.Sheet,
				Row:     itor.Row,
				Column:  column.Index,
				Field:   column.Name,
				Message: fmt.Sprintf("找不到「%v」，表格 %s 沒有這個索引", value, target.Name),
			})
		} // for
	} // for
}

// element 取得可以引用的內容, 陣列時是所有元素
func element(value any) []any {
	switch v := value.(type) {
	case nil:
		return nil

	case []int32:
		return convert(v)

	case []int64:
		return convert(v)

	case []string:
		return convert(v)

	default:
		return []any{v}
	} // switch
}

func convert[T any](value []T) []any {
	result := make([]any, 0, len(value))

	for _, itor := range value {
		result = append(result, itor)
	} // for

	return result
}
