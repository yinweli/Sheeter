package table

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

// TestSelect 測試兩組輸出各取得自己的欄位
func TestSelect(t *testing.T) {
	item, issue := Parse("Card.xlsx", sheet("Card", [][]any{
		{nil, nil, "SC", "S", "C", "X"},
		{nil, "int", "string", "double", "string", "int"},
		{nil, "ID", "Name", "Rate", "Icon", "Hide"},
		{nil},
		{nil, 101, "招牌定食", 0.5, "card_101", "不檢查"},
		{nil, 102, "暖胃湯品", 0.2, "card_102"},
	}), "S", "C")
	require.Empty(t, issue)
	require.Len(t, item.Column, 4)
	require.Len(t, item.Hidden, 1)
	server := item.Select("S", false)
	require.Equal(t, "Card", server.Name)
	require.Equal(t, []string{"ID", "Name", "Rate"}, name(server))
	require.Equal(t, []Record{{Row: 5, Value: []any{int32(101), "招牌定食", 0.5}}, {Row: 6, Value: []any{int32(102), "暖胃湯品", 0.2}}}, server.Record)
	client := item.Select("C", false)
	require.Equal(t, []string{"ID", "Name", "Icon"}, name(client))
	require.Equal(t, []Record{{Row: 5, Value: []any{int32(101), "招牌定食", "card_101"}}, {Row: 6, Value: []any{int32(102), "暖胃湯品", "card_102"}}}, client.Record)
	require.Nil(t, item.Select("G", false))
	require.Equal(t, []string{"ID"}, name(item.Select("G", true))) // 只有一組輸出時, 所有表格都輸出
	require.Same(t, item, item.Select("SC", false))
}

// TestSelectKey 測試有兩組以上的輸出時, 索引欄的標籤也列入判斷
func TestSelectKey(t *testing.T) {
	parse := func(tag, column any, group ...string) (*Table, []report.Issue) {
		return Parse("Card.xlsx", sheet("Card", [][]any{{nil, tag, column}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, 1, 5}}), group...)
	}
	item, issue := parse("S", nil, "S", "C")
	require.Empty(t, issue)
	require.Equal(t, []string{"ID"}, name(item.Select("S", false)))
	require.Nil(t, item.Select("C", false))
	item, issue = parse("SC", "S", "S", "C")
	require.Empty(t, issue)
	require.Equal(t, []string{"ID", "Cost"}, name(item.Select("S", false)))
	require.Equal(t, []string{"ID"}, name(item.Select("C", false)))
	item, issue = parse(nil, "S", "S", "C")
	require.Empty(t, issue)
	require.Nil(t, item.Select("C", false))

	_, issue = parse(nil, nil, "S", "C")
	require.Equal(t, []report.Issue{at("B1", "ID", "所有欄位都沒有標籤，無法決定輸出到哪一組")}, issue)
	_, issue = parse("編號", nil, "S", "C")
	require.Equal(t, []report.Issue{at("B1", "ID", "標籤「編號」只能使用英文字母與數字")}, issue)
	_, issue = parse(nil, nil, "S")
	require.Empty(t, issue)
	_, issue = parse("編號", nil, "S")
	require.Empty(t, issue)
}

// TestSelectMerge 測試有兩組以上的輸出時, 索引欄的標籤不可合併
func TestSelectMerge(t *testing.T) {
	item := sheet("Card", [][]any{{"S", nil, "S"}, {nil, "int", "int"}, {nil, "ID", "Cost"}})
	item.Merge = []excel.Range{{Top: 1, Left: 1, Bottom: 1, Right: 2}}
	_, issue := Parse("Card.xlsx", item, "S")
	require.Empty(t, issue)
	_, issue = Parse("Card.xlsx", item, "S", "C")
	require.Equal(t, []report.Issue{at("A1", "", "不可使用合併儲存格")}, issue)
}

// TestSelectCovered 測試索引欄的標籤被合併儲存格蓋住時, 只回報合併儲存格
func TestSelectCovered(t *testing.T) {
	item := sheet("Card", [][]any{{"S"}, {nil, "int"}, {nil, "ID"}})
	item.Merge = []excel.Range{{Top: 1, Left: 1, Bottom: 1, Right: 2}}
	_, issue := Parse("Card.xlsx", item, "S", "C")
	require.Equal(t, []report.Issue{at("A1", "", "不可使用合併儲存格")}, issue)
}

// TestSelectHidden 測試不輸出到任何一組的表格, 仍要檢查輸出欄, 索引欄與空白列
func TestSelectHidden(t *testing.T) {
	_, issue := Parse("Card.xlsx", sheet("Card", [][]any{
		{nil, nil, "X"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil},
		{nil, 7, "不檢查"}, {nil, 7}, {"亂填", 0}, {nil}, {nil, 9},
	}), "S", "C")
	report.Sort(issue)
	require.Equal(t, []report.Issue{
		at("B6", "ID", "索引「7」與第 5 列重複"),
		at("A7", "", "輸出欄只能空白或填 ignore"),
		at("B7", "ID", "索引不可為 0"),
		at("B9", "ID", "前面有空白列，這裡以後的資料不會輸出"),
	}, issue)
}

// name 取得表格的欄位名稱
func name(item *Table) []string {
	result := []string{}

	for _, itor := range item.Column {
		result = append(result, itor.Name)
	} // for

	return result
}
