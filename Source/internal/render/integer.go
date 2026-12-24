package render

import (
	"fmt"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// safeInteger 64 位元浮點數能正確表示的最大整數
const safeInteger = 1<<53 - 1

// CheckInteger 檢查以浮點數讀取整數的語言能不能正確表示內容; language 是這一組輸出的這些語言, 每個內容只回報一次
//
// 見 Design/1.4.TypeScript程式碼「整數的範圍」與 Design/1.6.GDScript程式碼「數值的精確度」
func CheckInteger(item *table.Table, language []string) []report.Issue {
	var issue []report.Issue

	name := strings.Join(language, " 與 ")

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
				position.Message = fmt.Sprintf("「%d」超出 %s 能正確表示的整數範圍（%d 到 %d），請把型別改為 string，或不輸出到 %s", itor, name, -safeInteger, safeInteger, name)
				issue = append(issue, position)
			} // for
		} // for
	} // for

	return issue
}
