package table

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
)

func TestParseType(t *testing.T) {
	for k, v := range map[string]Type{
		"bool":        {Name: "bool"},
		"int":         {Name: "int"},
		"double[]":    {Name: "double", Array: true},
		"int>Skill":   {Name: "int", Reference: "Skill"},
		"long[]>Card": {Name: "long", Array: true, Reference: "Card"},
		"string>Card": {Name: "string", Reference: "Card"},
	} {
		result, err := ParseType(k)
		require.NoError(t, err)
		require.Equal(t, v, result)
	} // for

	for k, v := range map[string]string{
		"":           "型別不可空白",
		"Int":        "不認得型別「Int」",
		"[]int":      "不認得型別「[]int」",
		"int[][]":    "不認得型別「int[][]」",
		"int>":       "不認得型別「int>」",
		"float>Card": "型別「float」不能引用其他表格",
		"bool>Card":  "型別「bool」不能引用其他表格",
	} {
		_, err := ParseType(k)
		require.EqualError(t, err, v)
	} // for
}

func TestTypeGo(t *testing.T) {
	for k, v := range map[string]string{"bool": "bool", "int": "int32", "long": "int64", "float": "float32", "double": "float64", "string": "string", "int[]": "[]int32", "string[]": "[]string"} {
		result, err := ParseType(k)
		require.NoError(t, err)
		require.Equal(t, v, result.Go())
	} // for
}

func TestTypeParse(t *testing.T) {
	date := excel.Cell{Kind: excel.KindNumber, Format: excel.FormatDate, Text: "46000"}
	percent := excel.Cell{Kind: excel.KindNumber, Format: excel.FormatOther, Text: "0.5"}
	thousand := excel.Cell{Kind: excel.KindNumber, Format: excel.FormatThousand, Text: "101102"}
	textFormat := excel.Cell{Kind: excel.KindNumber, Format: excel.FormatText, Text: "15"}
	testcase := []struct {
		kind     string
		cell     excel.Cell
		expected any
	}{
		{"bool", cell(nil), false},
		{"bool", cell("TRUE"), true},
		{"bool", cell("false"), false},
		{"bool", cell("0"), false},
		{"bool", cell(1), true},
		{"bool", cell(true), true},
		{"int", cell(nil), int32(0)},
		{"int", cell("  "), int32(0)},
		{"int", cell(" 15 "), int32(15)},
		{"int", cell("2147483647"), int32(2147483647)},
		{"int", cell("-2147483648"), int32(-2147483648)},
		{"int", number("1E+3"), int32(1000)},
		{"int", number("15.0"), int32(15)},
		{"int", thousand, int32(101102)},
		{"long", cell(nil), int64(0)},
		{"long", cell("9223372036854775807"), int64(9223372036854775807)},
		{"long", number("999999999999999"), int64(999999999999999)},
		{"long", number("-999999999999999"), int64(-999999999999999)},
		{"float", cell(nil), float32(0)},
		{"float", cell("0.1"), float32(0.1)},
		{"float", percent, float32(0.5)},
		{"float", cell("0.0e5"), float32(0)},
		{"double", cell(nil), float64(0)},
		{"double", cell("1e39"), 1e39},
		{"double", number("1.1000000000000001"), 1.1},
		{"string", cell(nil), ""},
		{"string", cell("  前後\n中間  "), "前後\n中間"},
		{"string", cell(15), "15"},
		{"string", textFormat, "15"},
		{"string", number("0.30000000000000004"), "0.3"},
		{"string", number("1.5E-7"), "0.00000015"},
		{"string", number("999999999999999"), "999999999999999"},
		{"string", cell(true), "TRUE"},
		{"string", cell(false), "FALSE"},
		{"int[]", cell(nil), []int32{}},
		{"int[]", cell("1, 2,3"), []int32{1, 2, 3}},
		{"int[]", cell(7), []int32{7}},
		{"long[]", cell("0"), []int64{0}},
		{"bool[]", cell("true,0"), []bool{true, false}},
		{"float[]", cell("0.5,1"), []float32{0.5, 1}},
		{"double[]", cell("0.5,1"), []float64{0.5, 1}},
		{"string[]", cell(nil), []string{}},
		{"string[]", cell("攻擊, 防禦"), []string{"攻擊", "防禦"}},
		{"string[]", cell(true), []string{"TRUE"}},
	}

	for _, itor := range testcase {
		kind, err := ParseType(itor.kind)
		require.NoError(t, err)
		actual, err := kind.Parse(itor.cell)
		require.NoError(t, err, "%s %+v", itor.kind, itor.cell)
		require.Equal(t, itor.expected, actual, "%s %+v", itor.kind, itor.cell)
	} // for

	failed := []struct {
		kind     string
		cell     excel.Cell
		expected string
	}{
		{"bool", cell("yes"), "「yes」不是布林值，請填 true 或 false"},
		{"bool", cell(2), "「2」不是布林值，請填 true 或 false"},
		{"bool", cell("\u200Btrue"), "「\u200Btrue」不是布林值，請填 true 或 false（內容含有看不見的字元，請刪除後重新輸入）"},
		{"int", cell("5\u200B"), "「5\u200B」不是整數（內容含有看不見的字元，請刪除後重新輸入）"},
		{"int", cell("9999999999x"), "「9999999999x」不是整數"},
		{"int", number("999999999999999.9"), "「999999999999999.9」不是整數"},
		{"int", cell("三"), "「三」不是整數"},
		{"int", cell("1.5"), "「1.5」不是整數"},
		{"int", cell(1.5), "「1.5」不是整數"},
		{"int", cell("1_000"), "「1_000」不是整數"},
		{"int", cell(true), "「TRUE」不是整數"},
		{"int", cell("2147483648"), "「2147483648」超出 int 的範圍"},
		{"int", cell("-2147483649"), "「-2147483649」超出 int 的範圍"},
		{"int", number("1E+15"), "「1000000000000000」超出 int 的範圍"},
		{"long", cell("9223372036854775808"), "「9223372036854775808」超出 long 的範圍"},
		{"long", number("1000000000000000"), "超過 15 位的整數會被 Excel 改變，請把儲存格改成文字格式再重新輸入"},
		{"long", number("-1000000000000000"), "超過 15 位的整數會被 Excel 改變，請把儲存格改成文字格式再重新輸入"},
		{"float", cell("1\u00A05"), "「1\u00A05」不是數字（內容含有看不見的字元，請刪除後重新輸入）"},
		{"float", cell("1e-50"), "「1e-50」超出 float 的範圍"},
		{"double", cell("-0.1e-400"), "「-0.1e-400」超出 double 的範圍"},
		{"float", cell("NaN"), "「NaN」不是數字"},
		{"float", cell("Inf"), "「Inf」不是數字"},
		{"float", cell("0x1p2"), "「0x1p2」不是數字"},
		{"float", cell("."), "「.」不是數字"},
		{"float", cell("1e39"), "「1e39」超出 float 的範圍"},
		{"double", cell("1e309"), "「1e309」超出 double 的範圍"},
		{"string", percent, "顯示的內容與儲存的數值「0.5」不同，請把儲存格改成文字格式再重新輸入"},
		{"string", thousand, "顯示的內容與儲存的數值「101102」不同，請把儲存格改成文字格式再重新輸入"},
		{"string", number("1234567890123450"), "超過 15 位的整數會被 Excel 改變，請把儲存格改成文字格式再重新輸入"},
		{"int[]", cell("1,,2"), "陣列中有空白的元素"},
		{"int[]", cell("1,2,"), "陣列中有空白的元素"},
		{"int[]", cell("1，2"), "「1，2」不是整數"},
		{"int[]", thousand, "Excel 已把內容變成數值「101102」，請把儲存格改成文字格式再重新輸入"},
		{"string[]", cell("a,,b"), "陣列中有空白的元素"},
		{"string[]", percent, "顯示的內容與儲存的數值「0.5」不同，請把儲存格改成文字格式再重新輸入"},
	}

	for _, itor := range []string{"bool", "int", "long", "float", "double", "string", "int[]", "string[]"} {
		failed = append(failed, []struct {
			kind     string
			cell     excel.Cell
			expected string
		}{
			{itor, date, "Excel 已把內容變成日期，請把儲存格改成文字格式再重新輸入"},
			{itor, excel.Cell{Kind: excel.KindError, Text: "#N/A"}, "公式的結果是 #N/A"},
			{itor, excel.Cell{Kind: excel.KindNoResult}, "公式沒有計算結果，請用 Excel 開啟並存檔"},
		}...)
	} // for

	for _, itor := range failed {
		kind, err := ParseType(itor.kind)
		require.NoError(t, err)
		_, err = kind.Parse(itor.cell)
		require.EqualError(t, err, itor.expected, "%s %+v", itor.kind, itor.cell)
	} // for

	// -0 輸出 0
	zero, err := Type{Name: "double"}.Parse(cell("-0"))
	require.NoError(t, err)
	require.False(t, math.Signbit(zero.(float64)))

	// 日期格式的儲存格中, 內容是文字時照文字處理
	kind, err := ParseType("string")
	require.NoError(t, err)
	actual, err := kind.Parse(excel.Cell{Format: excel.FormatDate, Text: "1/2"})
	require.NoError(t, err)
	require.Equal(t, "1/2", actual)
}
