package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	sheeter "github.com/yinweli/Sheeter/v4/Example/sheet"
	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

// TestBroken 測試損壞的檔案不會被當成表格結束
func TestBroken(t *testing.T) {
	path, err := program()
	require.NoError(t, err)
	sheet := []workbook.Sheet{{Name: "Card", Row: [][]any{{nil, nil, "B"}, {nil, "int", "string"}, {nil, "ID", "Name"}, {nil}, {nil, 101, "招牌定食"}, {nil, 102, "暖胃湯品"}}}}
	source := filepath.Join(t.TempDir(), "Card.xlsx")
	require.NoError(t, workbook.Write(source, sheet))
	data, err := os.ReadFile(source)
	require.NoError(t, err)
	part, err := workbook.Part(sheet)
	require.NoError(t, err)
	text, _, ok := strings.Cut(part["xl/worksheets/sheet1.xml"], `<row r="6">`)
	require.True(t, ok)
	part["xl/worksheets/sheet1.xml"] = text // 只留下第一筆資料
	require.NoError(t, workbook.WritePart(source, part))
	cut, err := os.ReadFile(source)
	require.NoError(t, err)

	for k, v := range map[string][]byte{"空檔案": {}, "被截斷的檔案": data[:len(data)/2], "被截斷的工作表": cut, "改名的文字檔": []byte("ID,Name\n101,招牌定食\n")} {
		t.Run(k, func(t *testing.T) {
			root := t.TempDir()
			require.NoError(t, os.Mkdir(filepath.Join(root, "gamedata"), 0o750))
			require.NoError(t, os.WriteFile(filepath.Join(root, "sheeter.yaml"), []byte("source: [gamedata]\ntag: B\ndata: sheetdata\n"), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(root, "gamedata", "Card.xlsx"), v, 0o600))
			code, stdout, stderr := run(t, path, root, testcase{Command: []string{"build"}})
			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Contains(t, stderr, "✗ 1 個錯誤\n\n  gamedata/Card.xlsx\n    檔案已損壞，或不是 Excel 檔案")
			require.NoDirExists(t, filepath.Join(root, "sheetdata"))
		})
	} // for
}

// TestCheckLineEnding 測試 Git 在 Windows 上轉換換行後, check 仍視為最新的
func TestCheckLineEnding(t *testing.T) {
	path, err := program()
	require.NoError(t, err)
	root := t.TempDir()
	require.NoError(t, os.CopyFS(root, os.DirFS("../Example")))

	for _, directory := range []string{"sheet", "sheetdata"} {
		for k, v := range read(t, filepath.Join(root, directory)) {
			require.NoError(t, os.WriteFile(filepath.Join(root, directory, k), []byte(strings.ReplaceAll(v, "\n", "\r\n")), 0o600))
		} // for
	} // for

	code, _, stderr := run(t, path, root, testcase{Command: []string{"check"}})
	require.Zero(t, code, stderr)
}

// TestExample 測試範例可以直接使用: 產生的檔案是最新的, 並能以 README 的方式載入
func TestExample(t *testing.T) {
	path, err := program()
	require.NoError(t, err)
	code, _, stderr := run(t, path, "../Example", testcase{Command: []string{"check"}})
	require.Zero(t, code, stderr)
	data, err := sheeter.Load(os.DirFS("../Example/sheetdata"))
	require.NoError(t, err)
	card := data.Card.Get(101)
	require.Equal(t, "招牌定食", card.Name)
	require.Equal(t, "上菜", data.Skill.Get(card.SkillID).Name)
	require.Nil(t, data.Card.Get(999))
	require.Equal(t, []int32{101, 102, 103}, data.Card.Keys())
}
