package table

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

func TestParse(t *testing.T) {
	result, issue := Parse("gamedata/Card.xlsx", sheet("Card", [][]any{
		{nil, nil, "B", "BC", "C", nil, "S"},
		{nil, "int", "string", "int>Skill", "bool", "亂填", "string[]"},
		{nil, "ID", "name", "skillID", "Hide", "亂填", "Tag"},
		{"輸出", "編號", "名稱", "技能", "隱藏", "企劃筆記", "第一行\n第二行"},
		{nil, 101, "招牌定食", 311, "不檢查", "開場就有", "主食, 熱食"},
		{"ignore", 102, "暖胃湯品", "還沒想好"},
		{nil, 103},
	}), "BS")
	require.Empty(t, issue)
	require.Equal(t, &Table{
		Name:  "Card",
		File:  "gamedata/Card.xlsx",
		Sheet: "Card",
		Column: []Column{
			{Index: 2, Name: "ID", Note: "編號", Type: Type{Name: "int"}},
			{Index: 3, Name: "Name", Note: "名稱", Tag: "B", Type: Type{Name: "string"}},
			{Index: 4, Name: "SkillID", Note: "技能", Tag: "BC", Type: Type{Name: "int", Reference: "Skill"}},
			{Index: 7, Name: "Tag", Note: "第一行\n第二行", Tag: "S", Type: Type{Name: "string", Array: true}},
		},
		Hidden: []Column{{Index: 5, Name: "Hide", Note: "隱藏", Tag: "C", Type: Type{Name: "bool"}}},
		Record: []Record{
			{Row: 5, Value: []any{int32(101), "招牌定食", int32(311), []string{"主食", "熱食"}}},
			{Row: 7, Value: []any{int32(103), "", int32(0), []string{}}},
		},
		Key: map[any]int{int32(101): 5, int32(103): 7},
	}, result)
}

func TestParseBlank(t *testing.T) {
	result, issue := Parse("Card.xlsx", sheet("工作表1", nil), "B")
	require.Nil(t, result)
	require.Empty(t, issue)
	result, issue = Parse("Card.xlsx", sheet("工作表1", [][]any{{"  "}}), "B")
	require.Nil(t, result)
	require.Empty(t, issue)
}

func TestParseName(t *testing.T) {
	row := [][]any{{nil, nil}, {nil, "int"}, {nil, "ID"}}
	file := "檔名只能使用英文字母、數字與底線，並以英文字母開頭"

	for _, itor := range []string{"1Card.xlsx", "卡牌.xlsx", "My Card.xlsx", "Card.v2.xlsx"} {
		result, issue := Parse("a/"+itor, sheet("Card", row), "B")
		require.Equal(t, []report.Issue{{File: "a/" + itor, Message: file}}, issue)
		require.Empty(t, result.Name)
	} // for

	result, issue := Parse("Card.XLSX", sheet("Card", row), "B")
	require.Empty(t, issue)
	require.Equal(t, "Card", result.Name)
	_, issue = Parse("Card.xlsx", sheet("my data", row), "B")
	require.Equal(t, []report.Issue{{File: "Card.xlsx", Sheet: "my data", Message: "工作表名稱只能使用英文字母、數字與底線"}}, issue)
}

func TestParseHeader(t *testing.T) {
	merge := func(row [][]any, area excel.Range) excel.Sheet {
		result := sheet("Card", row)
		result.Merge = []excel.Range{area}
		return result
	}
	testcase := []struct {
		name     string
		sheet    excel.Sheet
		expected []report.Issue
	}{
		{"索引欄的標籤不檢查", sheet("Card", [][]any{{"亂填", "亂填"}, {"亂填", "long"}, {nil, "ID"}}), nil},
		{"多餘的空白與換行", sheet("Card", [][]any{{nil, nil, " B "}, {nil, " int ", "int\n"}, {nil, "ID", "Cost\n"}}), nil},
		{"以數值儲存的標籤", sheet("Card", [][]any{{nil, nil, 1}, {nil, "int", "亂填"}, {nil, "ID", "Cost"}}), []report.Issue{
			at("C2", "Cost", "不認得型別「亂填」"),
		}},
		{"標籤", sheet("Card", [][]any{{nil, nil, "B-"}, {nil, "int", "int"}, {nil, "ID", "Cost"}}), []report.Issue{
			at("C1", "Cost", "標籤「B-」只能使用英文字母與數字"),
		}},
		{"不輸出的欄位仍要檢查表頭", sheet("Card", [][]any{{nil, nil, "b", "C"}, {nil, "int", "Int", "int"}, {nil, "ID", "Cost", nil}}), []report.Issue{
			at("C2", "Cost", "不認得型別「Int」"),
			at("D3", "", "名稱不可空白"),
		}},
		{"名稱", sheet("Card", [][]any{{nil, nil, "B", "B", "B"}, {nil, "int", "int", "int", "int"}, {nil, "ID", "技能", "1st", "My Cost"}}), []report.Issue{
			at("C3", "", "名稱「技能」只能使用英文字母、數字與底線，並以英文字母開頭"),
			at("D3", "", "名稱「1st」只能使用英文字母、數字與底線，並以英文字母開頭"),
			at("E3", "", "名稱「My Cost」只能使用英文字母、數字與底線，並以英文字母開頭"),
		}},
		{"名稱重複", sheet("Card", [][]any{{nil, nil, "B", "B", "C"}, {nil, "int", "int", "int", "int"}, {nil, "ID", "cost", "COST", "Cost"}}), []report.Issue{
			at("E3", "Cost", "名稱「Cost」與 C 欄重複"),
		}},
		{"沒有索引欄", sheet("Card", [][]any{{nil, nil, "B"}, {nil, nil, "int"}, {nil, nil, "Cost"}}), []report.Issue{
			at("B2", "", "型別不可空白"),
			at("B3", "", "名稱不可空白"),
		}},
		{"索引的型別", sheet("Card", [][]any{{nil}, {nil, "float"}, {nil, "ID"}}), []report.Issue{
			at("B2", "ID", "索引的型別只能是 int、long 或 string"),
		}},
		{"索引不可是陣列", sheet("Card", [][]any{{nil}, {nil, "int[]"}, {nil, "ID"}}), []report.Issue{
			at("B2", "ID", "索引的型別只能是 int、long 或 string"),
		}},
		{"註解的公式錯誤", sheet("Card", [][]any{{nil}, {nil, "int"}, {nil, "ID"}, {nil, excel.Cell{Kind: excel.KindError, Text: "#REF!"}}}), []report.Issue{
			at("B4", "ID", "公式的結果是 #REF!"),
		}},
		{"合併標籤", merge([][]any{{nil, nil, "B"}, {nil, "int", "int", "int"}, {nil, "ID", "Cost", "Gain"}}, excel.Range{Top: 1, Left: 3, Bottom: 1, Right: 4}), []report.Issue{
			at("C1", "Cost", "不可使用合併儲存格"),
		}},
		{"合併多個表頭只回報一次", merge([][]any{{nil, nil, "B", "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}}, excel.Range{Top: 2, Left: 3, Bottom: 3, Right: 4}), []report.Issue{
			at("C2", "Cost", "不可使用合併儲存格"),
		}},
		{"從沒有標籤的欄位合併", merge([][]any{{nil, nil, nil, "B"}, {nil, "int", nil, "int"}, {nil, "ID", nil, "Cost"}}, excel.Range{Top: 4, Left: 3, Bottom: 5, Right: 4}), []report.Issue{
			at("C4", "", "不可使用合併儲存格"),
		}},
		{"索引欄的標籤列可以合併", merge([][]any{{"標籤"}, {nil, "int"}, {nil, "ID"}}, excel.Range{Top: 1, Left: 1, Bottom: 1, Right: 2}), nil},
		{"沒有標籤的欄位可以合併", merge([][]any{{nil, nil, nil}, {nil, "int", "筆記"}, {nil, "ID"}}, excel.Range{Top: 2, Left: 3, Bottom: 3, Right: 4}), nil},
		{"型別不正確的欄位不檢查資料", sheet("Card", [][]any{{nil, nil, "B", "B"}, {nil, "int", "Int", "int"}, {nil, "ID", "Cost", "Gain"}, {nil}, {"亂填", "三", "三", "四"}, {nil, 1, "三", "五"}}), []report.Issue{
			at("C2", "Cost", "不認得型別「Int」"),
			at("A5", "", "輸出欄只能空白或填 ignore"),
			at("B5", "ID", "「三」不是整數"),
			at("D5", "Gain", "「四」不是整數"),
			at("D6", "Gain", "「五」不是整數"),
		}},
		{"索引的型別不正確時仍檢查其他欄位", sheet("Card", [][]any{{nil, nil, "B"}, {nil, "Int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, "三", "三"}, {nil, nil, "四"}}), []report.Issue{
			at("B2", "ID", "不認得型別「Int」"),
			at("C5", "Cost", "「三」不是整數"),
			at("C6", "Cost", "「四」不是整數"),
		}},
		{"標籤不正確時不知道是否輸出", sheet("Card", [][]any{{nil, nil, "X,"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, 1, "待定"}}), []report.Issue{
			at("C1", "Cost", "標籤「X,」只能使用英文字母與數字"),
		}},
		{"名稱與標籤不正確的欄位仍檢查資料", sheet("Card", [][]any{{nil, nil, "B", "B,C"}, {nil, "int", "int", "int"}, {nil, "ID", "技能", "Gain"}, {nil}, {nil, 1, "三", "四"}}), []report.Issue{
			at("D1", "Gain", "標籤「B,C」只能使用英文字母與數字"),
			at("C3", "", "名稱「技能」只能使用英文字母、數字與底線，並以英文字母開頭"),
			at("C5", "", "「三」不是整數"),
			at("D5", "Gain", "「四」不是整數"),
		}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			_, issue := Parse("Card.xlsx", itor.sheet, "B")
			report.Sort(issue)
			require.Equal(t, itor.expected, issue)
		})
	} // for
}

func TestParseRecord(t *testing.T) {
	head := [][]any{
		{nil, nil, "B", "C", nil},
		{nil, "int", "int", "int", nil},
		{nil, "ID", "Cost", "Hide", nil},
		{nil, nil, nil, nil, nil},
	}
	testcase := []struct {
		name     string
		row      [][]any
		merge    []excel.Range
		expected []report.Issue
		key      map[any]int
	}{
		{"沒有資料列", nil, nil, nil, map[any]int{}},
		{"只填索引", [][]any{{nil, 101}}, nil, nil, map[any]int{int32(101): 5}},
		{"略過的資料列不檢查", [][]any{{"IGNORE", "三", "三"}, {" ignore "}, {nil, 101}}, nil, nil, map[any]int{int32(101): 7}},
		{"輸出欄打錯字", [][]any{{"ingore", 101}, {1, 102}}, nil, []report.Issue{
			at("A5", "", "輸出欄只能空白或填 ignore"),
			at("A6", "", "輸出欄只能空白或填 ignore"),
		}, map[any]int{int32(101): 5, int32(102): 6}},
		{"一列有多個錯誤", [][]any{{nil, "一", "三"}}, nil, []report.Issue{
			at("B5", "ID", "「一」不是整數"),
			at("C5", "Cost", "「三」不是整數"),
		}, map[any]int{}},
		{"不輸出的欄位不檢查資料", [][]any{{nil, 101, 1, "三", "筆記"}}, nil, nil, map[any]int{int32(101): 5}},
		{"索引", [][]any{{nil, nil, 1}, {nil, 0}, {nil, 101}, {nil, 101}, {nil, nil, nil, 1}}, nil, []report.Issue{
			at("B5", "ID", "索引不可空白"),
			at("B6", "ID", "索引不可為 0"),
			at("B8", "ID", "索引「101」與第 7 列重複"),
			at("B9", "ID", "索引不可空白"),
		}, map[any]int{int32(101): 7}},
		{"空白列之後的筆記", [][]any{{nil, 101}, {nil, nil, nil, nil, "筆記"}, {}, {nil, "  ", nil, nil, "筆記"}}, nil, nil, map[any]int{int32(101): 5}},
		{"空白列之後的資料", [][]any{{nil, 101}, {}, {nil, 102, "三"}, {nil, "以下是廢案"}, {"ignore", 104}}, nil, []report.Issue{
			at("B7", "ID", "前面有空白列，這裡以後的資料不會輸出"),
			at("C7", "Cost", "「三」不是整數"),
			at("B8", "ID", "「以下是廢案」不是整數"),
		}, map[any]int{int32(101): 5, int32(102): 7}},
		{"空白列之後重複的索引", [][]any{{nil, 101}, {}, {}, {nil, 102}, {}, {nil, 101}}, nil, []report.Issue{
			at("B8", "ID", "前面有空白列，這裡以後的資料不會輸出"),
			at("B10", "ID", "索引「101」與第 5 列重複"),
		}, map[any]int{int32(101): 5, int32(102): 8}},
		{"空白列之後只有不輸出的欄位", [][]any{{nil, 101}, {}, {nil, nil, nil, 1}}, nil, []report.Issue{
			at("B7", "ID", "索引不可空白"),
			at("D7", "Hide", "前面有空白列，這裡以後的資料不會輸出"),
		}, map[any]int{int32(101): 5}},
		{"第一列就是空白列", [][]any{{}, {"ignore"}}, nil, []report.Issue{
			at("A6", "", "前面有空白列，這裡以後的資料不會輸出"),
		}, map[any]int{}},
		{"索引是公式", [][]any{{nil, 101}, {nil, excel.Cell{Kind: excel.KindNoResult}}, {nil, 102}}, nil, []report.Issue{
			at("B6", "ID", "公式沒有計算結果，請用 Excel 開啟並存檔"),
		}, map[any]int{int32(101): 5, int32(102): 7}},
		{"合併造成的空白不重複回報", [][]any{{nil, 101, 1}, {nil, nil, 2}, {nil, 102, 3}, {}, {nil, 103, 5}}, []excel.Range{{Top: 5, Left: 2, Bottom: 6, Right: 2}, {Top: 7, Left: 3, Bottom: 8, Right: 3}}, []report.Issue{
			at("B5", "ID", "不可使用合併儲存格"),
			at("C7", "Cost", "不可使用合併儲存格"),
		}, map[any]int{int32(101): 5, int32(102): 7, int32(103): 9}},
		{"合併儲存格", [][]any{{nil, 101, 1}, {nil, 102}}, []excel.Range{{Top: 5, Left: 3, Bottom: 6, Right: 3}}, []report.Issue{
			at("C5", "Cost", "不可使用合併儲存格"),
		}, map[any]int{int32(101): 5, int32(102): 6}},
		{"合併輸出欄", [][]any{{"ignore", 101}, {nil, 102}}, []excel.Range{{Top: 5, Left: 1, Bottom: 6, Right: 1}}, []report.Issue{
			at("A5", "", "不可使用合併儲存格"),
		}, map[any]int{int32(102): 6}},
		{"不檢查的合併儲存格", [][]any{{nil, 101}, {"ignore", 102}}, []excel.Range{
			{Top: 5, Left: 4, Bottom: 5, Right: 5},
			{Top: 6, Left: 2, Bottom: 6, Right: 3},
			{Top: 9, Left: 2, Bottom: 10, Right: 3},
		}, nil, map[any]int{int32(101): 5}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			sheet := sheet("Card", append(head[:4:4], itor.row...))
			sheet.Merge = itor.merge
			result, issue := Parse("Card.xlsx", sheet, "B")
			report.Sort(issue)
			require.Equal(t, itor.expected, issue)
			require.Equal(t, itor.key, result.Key)
		})
	} // for
}

// TestParseArray 測試一次回報陣列中所有不正確的元素, 正確的元素仍然可以檢查引用
func TestParseArray(t *testing.T) {
	result, issue := Parse("Card.xlsx", sheet("Card", [][]any{{nil, nil, "B"}, {nil, "int", "int[]>Card"}, {nil, "ID", "Next"}, {nil}, {nil, 1, "x,3000000000,,1,x,305,"}}), "B")
	require.Equal(t, []report.Issue{
		at("C5", "Next", "「x」不是整數"),
		at("C5", "Next", "「3000000000」超出 int 的範圍"),
		at("C5", "Next", "陣列中有空白的元素"),
	}, issue)
	require.Equal(t, []report.Issue{at("C5", "Next", "找不到「305」，表格 Card 沒有這個索引")}, Check([]*Table{result}, true))
}

func TestParseTextIndex(t *testing.T) {
	result, issue := Parse("Setting.xlsx", sheet("Setting", [][]any{{nil}, {nil, "string"}, {nil, "ID"}, {nil}, {nil, "0"}, {nil, 15}, {nil, "a"}, {nil, "A"}}), "B")
	require.Empty(t, issue)
	require.Equal(t, map[any]int{"0": 5, "15": 6, "a": 7, "A": 8}, result.Key)
}

// cell 產生儲存格
func cell(value any) excel.Cell {
	switch v := value.(type) {
	case nil:
		return excel.Cell{}

	case excel.Cell:
		return v

	case int:
		return number(strconv.Itoa(v))

	case float64:
		return number(strconv.FormatFloat(v, 'g', -1, 64))

	case bool:
		if v {
			return excel.Cell{Kind: excel.KindBool, Text: "TRUE"}
		} // if

		return excel.Cell{Kind: excel.KindBool, Text: "FALSE"}

	default:
		return excel.Cell{Text: v.(string)}
	} // switch
}

// number 產生以數值儲存的儲存格
func number(text string) excel.Cell {
	return excel.Cell{Kind: excel.KindNumber, Text: text}
}

// sheet 產生工作表, 空白的儲存格與列不會出現
func sheet(name string, row [][]any) excel.Sheet {
	result := excel.Sheet{Name: name}

	for i, line := range row {
		target := excel.Row{Index: i + 1}

		for j, itor := range line {
			if itor != nil {
				value := cell(itor)
				value.Column = j + 1
				target.Cell = append(target.Cell, value)
			} // if
		} // for

		if len(target.Cell) > 0 {
			result.Row = append(result.Row, target)
		} // if
	} // for

	return result
}

// at 產生 Card.xlsx 的錯誤; 位置只支援一個字母的欄
func at(position, field, message string) report.Issue {
	row, _ := strconv.Atoi(position[1:])
	return report.Issue{File: "Card.xlsx", Sheet: "Card", Row: row, Column: int(position[0]-'A') + 1, Field: field, Message: message}
}

// TestParseFileName 測試檔名有錯時仍會檢查資料
func TestParseFileName(t *testing.T) {
	_, issue := Parse("卡牌.xlsx", sheet("Card", [][]any{{nil}, {nil, "int"}, {nil, "ID"}, {nil}, {nil, "三"}}), "B")
	require.Len(t, issue, 2)
}
