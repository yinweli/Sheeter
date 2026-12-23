package excel

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

func TestRead(t *testing.T) {
	path := write(t, []workbook.Sheet{{
		Name: "Card",
		Row: [][]any{
			{"文字", 15, 1.5, true, false},
			{},
			{nil, " <a> & \"b\"\n第二行 ", "文字"},
			{
				workbook.Cell{Error: "#N/A"},
				workbook.Cell{Formula: "1/0", Error: "#DIV/0!"},
				workbook.Cell{Formula: "A1"},
				workbook.Cell{Formula: "A1", Value: "結果"},
				workbook.Cell{Formula: "1+1", Value: 2},
			},
			{
				workbook.Cell{Value: 45000, Format: "yyyy/m/d"},
				workbook.Cell{Value: 101102, Format: "#,##0"},
				workbook.Cell{Value: 0.5, Format: "0%"},
				workbook.Cell{Value: 7, Format: "@"},
				workbook.Cell{Format: "0%"},
			},
		},
		Merge: []string{"B5:C6"},
	}, {Name: "Empty"}})
	sheet, err := Read(path, nil)
	require.NoError(t, err)
	require.Equal(t, []Sheet{{
		Name: "Card",
		Row: []Row{
			{Index: 1, Cell: []Cell{
				{Column: 1, Kind: KindText, Text: "文字"},
				{Column: 2, Kind: KindNumber, Text: "15"},
				{Column: 3, Kind: KindNumber, Text: "1.5"},
				{Column: 4, Kind: KindBool, Text: "TRUE"},
				{Column: 5, Kind: KindBool, Text: "FALSE"},
			}},
			{Index: 3, Cell: []Cell{
				{Column: 2, Kind: KindText, Text: " <a> & \"b\"\n第二行 "},
				{Column: 3, Kind: KindText, Text: "文字"},
			}},
			{Index: 4, Cell: []Cell{
				{Column: 1, Kind: KindError, Text: "#N/A"},
				{Column: 2, Kind: KindError, Text: "#DIV/0!"},
				{Column: 3, Kind: KindNoResult},
				{Column: 4, Kind: KindText, Text: "結果"},
				{Column: 5, Kind: KindNumber, Text: "2"},
			}},
			{Index: 5, Cell: []Cell{
				{Column: 1, Kind: KindNumber, Format: FormatDate, Text: "45000"},
				{Column: 2, Kind: KindNumber, Format: FormatThousand, Text: "101102"},
				{Column: 3, Kind: KindNumber, Format: FormatOther, Text: "0.5"},
				{Column: 4, Kind: KindNumber, Format: FormatText, Text: "7"},
			}},
		},
		Merge: []Range{{Top: 5, Left: 2, Bottom: 6, Right: 3}},
	}, {Name: "Empty"}}, sheet)
}

// TestReadXML 測試由其他軟體產生的寫法
// TestReadExcel 測試由 Excel 實際存檔的檔案; 預期結果以 openpyxl 讀取的內容核對
func TestReadExcel(t *testing.T) {
	sheet, err := Read("../../../Test/Excel/Sample.xlsx", func(string) bool { return false })
	require.NoError(t, err)
	require.Len(t, sheet, 1)
	require.Equal(t, "Data", sheet[0].Name)
	require.Empty(t, sheet[0].Merge)
	require.Len(t, sheet[0].Row, 9)
	require.Equal(t, Cell{Column: 12, Format: FormatText, Text: "string[]"}, sheet[0].Row[3].Cell[9])
	require.Equal(t, Row{Index: 6, Cell: []Cell{
		{Column: 2, Kind: KindNumber, Text: "2"},
		{Column: 3, Kind: KindNumber, Text: "0"},
		{Column: 4, Kind: KindNumber, Text: "20"},
		{Column: 5, Kind: KindNumber, Text: "21"},
		{Column: 6, Kind: KindNumber, Text: "22"},
		{Column: 7, Kind: KindNumber, Text: "23"},
		{Column: 8, Kind: KindNumber, Text: "1E-4"}, // Excel 以科學記號儲存 0.0001
		{Column: 9, Text: " 2 , 2 , 3 "},
		{Column: 10, Kind: KindNumber, Text: "1E-4"},
		{Column: 11, Text: "5ms4s3m2h1d"},
		{Column: 12, Text: "3m2h1d, 3m2h1d"},
	}}, sheet[0].Row[5])
	require.Equal(t, Cell{Column: 1, Text: "ignore"}, sheet[0].Row[6].Cell[0])
}

func TestReadXML(t *testing.T) {
	testcase := []struct {
		name     string
		data     string
		share    string
		expected []Row
	}{
		{
			name:     "inlineStr",
			data:     `<row r="1"><c r="B1" t="inlineStr"><is><t>文字</t></is></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 2, Text: "文字"}}}},
		},
		{
			name:     "多種格式的文字與注音",
			data:     `<row r="1"><c r="A1" t="s"><v>0</v></c></row>`,
			share:    `<si><r><rPr><b/></rPr><t>招牌</t></r><r><t xml:space="preserve"> 定食</t></r><rPh sb="0" eb="1"><t>注音</t></rPh></si>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Text: "招牌 定食"}}}},
		},
		{
			name:     "跳脫字元",
			data:     `<row r="1"><c r="A1" t="inlineStr"><is><t>一_x000D_&#10;二_x005F_x000D_</t></is></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Text: "一\n二_x000D_"}}}},
		},
		{
			name:     "沒有位置",
			data:     `<row><c><v>1</v></c><c><v>2</v></c></row><row><c r="C2"><v>3</v></c><c><v>4</v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Kind: KindNumber, Text: "1"}, {Column: 2, Kind: KindNumber, Text: "2"}}}, {Index: 2, Cell: []Cell{{Column: 3, Kind: KindNumber, Text: "3"}, {Column: 4, Kind: KindNumber, Text: "4"}}}},
		},
		{
			name:     "公式的結果是空字串",
			data:     `<row r="1"><c r="A1" t="str"><f>""</f><v></v></c><c r="B1"><f>A1</f><v></v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 2, Kind: KindNoResult}}}},
		},
		{
			name:     "公式的文字",
			data:     `<row r="1"><c r="A1" t="str"><f>A2</f><v></v></c><c r="B1"><f>A2</f></c><c r="C1" t="str"><f>A2</f><v>一_x000D_二</v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 2, Kind: KindNoResult}, {Column: 3, Text: "一\n二"}}}},
		},
		{
			name:     "布林值的寫法",
			data:     `<row r="1"><c r="A1" t="b"><v>true</v></c><c r="B1" t="b"><v>0</v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Kind: KindBool, Text: "TRUE"}, {Column: 2, Kind: KindBool, Text: "FALSE"}}}},
		},
		{
			name:     "文字不會混入下一格",
			data:     `<row r="1"><c r="A1"><is><t>一</t></is><v>1</v></c><c r="B1" t="inlineStr"><is><t>二</t></is></c><c r="C1" t="inlineStr"><v>三</v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Kind: KindNumber, Text: "1"}, {Column: 2, Text: "二"}, {Column: 3, Text: "三"}}}},
		},
		{
			name:     "ISO 日期",
			data:     `<row r="1"><c r="A1" t="d"><v>2026-12-23</v></c></row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Kind: KindNumber, Format: FormatDate, Text: "2026-12-23"}}}},
		},
		{
			name:     "命名空間前綴",
			data:     `<x:row r="1"><x:c r="A1"><x:v>1</x:v></x:c></x:row>`,
			expected: []Row{{Index: 1, Cell: []Cell{{Column: 1, Kind: KindNumber, Text: "1"}}}},
		},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			part := part(t, "Card")
			part["xl/worksheets/sheet1.xml"] = `<worksheet><sheetData>` + itor.data + `</sheetData></worksheet>`
			part["xl/sharedStrings.xml"] = `<sst>` + itor.share + `</sst>`
			sheet, err := Read(writePart(t, part), nil)
			require.NoError(t, err)
			require.Equal(t, itor.expected, sheet[0].Row)
		})
	} // for
}

func TestReadSheet(t *testing.T) {
	part := part(t, "Card", "_Note", "Chart")
	part["xl/worksheets/sheet2.xml"] = "損壞, 但是不會讀取"
	delete(part, "xl/worksheets/sheet3.xml")
	relation := part["xl/_rels/workbook.xml.rels"]
	relation = strings.Replace(relation, `/worksheet" Target="worksheets/sheet3.xml"`, `/chartsheet" Target="chartsheets/sheet1.xml"`, 1)
	relation = strings.Replace(relation, `Target="worksheets/sheet1.xml"`, `Target="/xl/worksheets/sheet1.xml"`, 1)
	part["xl/_rels/workbook.xml.rels"] = relation
	sheet, err := Read(writePart(t, part), func(name string) bool { return strings.HasPrefix(name, "_") })
	require.NoError(t, err)
	require.Len(t, sheet, 1)
	require.Equal(t, "Card", sheet[0].Name)
	require.Len(t, sheet[0].Row, 1)
}

// TestReadPart 測試各部分的名稱與內容不同於 Excel 的寫法
func TestReadPart(t *testing.T) {
	expected := []Row{{Index: 1, Cell: []Cell{{Column: 1, Text: "文字"}}}}

	t.Run("名稱的大小寫不同", func(t *testing.T) {
		part := part(t, "Card")
		part["xl/SharedStrings.xml"] = part["xl/sharedStrings.xml"]
		delete(part, "xl/sharedStrings.xml")
		sheet, err := Read(writePart(t, part), nil)
		require.NoError(t, err)
		require.Equal(t, expected, sheet[0].Row)
	})
	t.Run("沒有儲存格格式", func(t *testing.T) {
		part := part(t, "Card")
		part["xl/styles.xml"] = "<styleSheet/>"
		sheet, err := Read(writePart(t, part), nil)
		require.NoError(t, err)
		require.Equal(t, expected, sheet[0].Row)
	})
	t.Run("單一儲存格的合併範圍", func(t *testing.T) {
		part := part(t, "Card")
		part["xl/worksheets/sheet1.xml"] = `<worksheet><sheetData/><mergeCells><mergeCell ref="B5"/></mergeCells></worksheet>`
		sheet, err := Read(writePart(t, part), nil)
		require.NoError(t, err)
		require.Equal(t, []Range{{Top: 5, Left: 2, Bottom: 5, Right: 2}}, sheet[0].Merge)
	})
}

func TestReadFailed(t *testing.T) {
	sheet := func(data string) func(map[string]string) {
		return func(part map[string]string) {
			part["xl/worksheets/sheet1.xml"] = `<worksheet><sheetData>` + data + `</sheetData></worksheet>`
		}
	}
	replace := func(name, from, to string) func(map[string]string) {
		return func(part map[string]string) {
			require.Contains(t, part[name], from)
			part[name] = strings.Replace(part[name], from, to, 1)
		}
	}
	testcase := []struct {
		name string
		edit func(part map[string]string)
	}{
		{"工作表被截斷", replace("xl/worksheets/sheet1.xml", `</sheetData></worksheet>`, ``)},
		{"儲存格被截斷", replace("xl/worksheets/sheet1.xml", `</v></c></row></sheetData></worksheet>`, ``)},
		{"標籤不成對", replace("xl/worksheets/sheet1.xml", `</row>`, `</rows>`)},
		{"工作表是空的", func(part map[string]string) { part["xl/worksheets/sheet1.xml"] = "" }},
		{"共用文字超出範圍", replace("xl/worksheets/sheet1.xml", `<v>0</v>`, `<v>9</v>`)},
		{"共用文字被截斷", replace("xl/sharedStrings.xml", `</sst>`, ``)},
		{"格式超出範圍", replace("xl/worksheets/sheet1.xml", `s="0"`, `s="9"`)},
		{"位置不正確", replace("xl/worksheets/sheet1.xml", `r="A1"`, `r="1A"`)},
		{"列號超出範圍", sheet(`<row r="1048577"/>`)},
		{"列號是 0", sheet(`<row r="0"/>`)},
		{"列沒有遞增", sheet(`<row r="2"/><row r="1"/>`)},
		{"欄超出範圍", sheet(`<row r="1"><c r="XFE1"/></row>`)},
		{"欄沒有遞增", sheet(`<row r="1"><c r="B1"/><c r="A1"/></row>`)},
		{"儲存格不在這一列", sheet(`<row r="1"><c r="A2"/></row>`)},
		{"不是工作表", func(part map[string]string) { part["xl/worksheets/sheet1.xml"] = "<html/>" }},
		{"缺少工作表", func(part map[string]string) { delete(part, "xl/worksheets/sheet1.xml") }},
		{"缺少活頁簿", func(part map[string]string) { delete(part, "xl/workbook.xml") }},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			part := part(t, "Card")
			itor.edit(part)
			_, err := Read(writePart(t, part), nil)
			require.ErrorContains(t, err, "檔案已損壞，或不是 Excel 檔案")
		})
	} // for

	path := write(t, []workbook.Sheet{{Name: "Card", Row: [][]any{{"文字"}}}})
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	for k, v := range map[string][]byte{"空檔案": {}, "不是壓縮檔": []byte("ID,Name"), "壓縮檔被截斷": data[:len(data)/2]} {
		t.Run(k, func(t *testing.T) {
			require.NoError(t, os.WriteFile(path, v, 0o600))
			_, err := Read(path, nil)
			require.ErrorContains(t, err, "檔案已損壞，或不是 Excel 檔案")
		})
	} // for

	t.Run("內容與檢查碼不同", func(t *testing.T) {
		stored := &bytes.Buffer{}
		archive := zip.NewWriter(stored)

		for k, v := range part(t, "Card") {
			writer, err := archive.CreateHeader(&zip.FileHeader{Name: k, Method: zip.Store})
			require.NoError(t, err)
			_, err = writer.Write([]byte(v))
			require.NoError(t, err)
		} // for

		require.NoError(t, archive.Close())
		data := bytes.Replace(stored.Bytes(), []byte("文字"), []byte("文学"), 1)
		require.NotEqual(t, stored.Bytes(), data)
		require.NoError(t, os.WriteFile(path, data, 0o600))
		_, err := Read(path, nil)
		require.ErrorContains(t, err, "檔案已損壞，或不是 Excel 檔案")
	})
	t.Run("有密碼的檔案", func(t *testing.T) {
		require.NoError(t, os.WriteFile(path, []byte("\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1"), 0o600))
		_, err := Read(path, nil)
		require.EqualError(t, err, "檔案有密碼保護，或是舊版的 .xls 格式，請另存成沒有密碼的 .xlsx")
	})
	t.Run("檔案不存在", func(t *testing.T) {
		_, err := Read(filepath.Join(t.TempDir(), "none.xlsx"), nil)
		require.EqualError(t, err, "檔案不存在")
	})
}

func TestClassify(t *testing.T) {
	testcase := []struct {
		id       int
		code     string
		expected Format
	}{
		{0, "", FormatGeneral},
		{49, "", FormatText},
		{1, "", FormatOther},
		{3, "", FormatThousand},
		{44, "", FormatThousand},
		{5, "", FormatThousand},
		{9, "", FormatOther},
		{14, "", FormatDate},
		{31, "", FormatDate},
		{47, "", FormatDate},
		{57, "", FormatDate},
		{164, "General", FormatGeneral},
		{164, "[Red]General", FormatGeneral},
		{164, "@", FormatText},
		{164, `[$-404]@`, FormatText},
		{164, `General"元"`, FormatOther},
		{164, `"Lv."General`, FormatOther},
		{164, "[DBNum1]General", FormatOther},
		{164, `[$¥-804]General`, FormatOther},
		{164, `"---"`, FormatOther},
		{164, `@"級"`, FormatOther},
		{164, "[$-404]aaaa;@", FormatDate},
		{164, `[$-404]ggge"年"`, FormatDate},
		{164, "yyyy/mm/dd", FormatDate},
		{164, `[$-404]e"年"m"月"`, FormatDate},
		{164, "[h]", FormatDate},
		{164, "#,##0.0", FormatThousand},
		{164, `"$"#,##0;[Red]-"$"#,##0`, FormatThousand},
		{164, `"day"0`, FormatOther},
		{164, `0\d`, FormatOther},
		{164, "0_d", FormatOther},
		{164, "0*d", FormatOther},
		{164, "[Red]0.00", FormatOther},
		{164, "0.00E+00", FormatOther},
	}

	for _, itor := range testcase {
		require.Equal(t, itor.expected, classify(itor.id, itor.code), "%d %s", itor.id, itor.code)
	} // for
}

func BenchmarkRead(b *testing.B) {
	row := [][]any{}

	for i := range 20000 {
		cell := []any{nil}

		for j := range 20 {
			if j%2 == 0 {
				cell = append(cell, i+j)
			} else {
				cell = append(cell, fmt.Sprintf("text%d_%d", i, j))
			} // if
		} // for

		row = append(row, cell)
	} // for

	path := filepath.Join(b.TempDir(), "test.xlsx")
	require.NoError(b, workbook.Write(path, []workbook.Sheet{{Name: "Card", Row: row}}))

	for b.Loop() {
		_, err := Read(path, nil)
		require.NoError(b, err)
	} // for
}

func write(t *testing.T, sheet []workbook.Sheet) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.xlsx")
	require.NoError(t, workbook.Write(path, sheet))
	return path
}

func writePart(t *testing.T, part map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.xlsx")
	require.NoError(t, workbook.WritePart(path, part))
	return path
}

// part 取得每張工作表都只有一格文字的 Excel 內容
func part(t *testing.T, name ...string) map[string]string {
	t.Helper()
	sheet := []workbook.Sheet{}

	for _, itor := range name {
		sheet = append(sheet, workbook.Sheet{Name: itor, Row: [][]any{{"文字"}}})
	} // for

	result, err := workbook.Part(sheet)
	require.NoError(t, err)
	return result
}
