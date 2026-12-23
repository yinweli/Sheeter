package build

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/config"
	"github.com/yinweli/Sheeter/v4/Source/internal/render"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

const setting = "source: [gamedata]\ntag: B\ncode: sheet\ndata: sheetdata\n"

func TestRun(t *testing.T) {
	root := project(t, setting, map[string][]workbook.Sheet{
		"Card":  {card("Card", 311, 0), {Name: "_Note", Row: [][]any{{"筆記"}}}, {Name: "工作表1"}},
		"Skill": {skill("Skill", 311)},
	})
	option := Option{Config: filepath.Join(root, "sheeter.yaml")}
	result := Run(option, false)
	require.Empty(t, result.Issue)
	require.Equal(t, 2, result.Table)
	require.Equal(t, 3, result.Record)
	require.Len(t, result.Change, 2)
	require.NoDirExists(t, filepath.Join(root, "sheet")) // 不寫入任何檔案
	result = Run(option, true)
	require.Empty(t, result.Issue)
	require.Equal(t, []string{".sheeter", "card.go", "sheeter.go", "skill.go"}, result.Change[0].Write)
	require.Equal(t, []string{".sheeter", "card.json", "skill.json"}, result.Change[1].Write)
	require.FileExists(t, filepath.Join(root, "sheet", "card.go"))
	result = Run(option, false)
	require.True(t, result.Change[0].Empty())
	require.True(t, result.Change[1].Empty())
	result = Run(Option{Config: option.Config, Tag: "C"}, false)
	require.Equal(t, []report.Issue{{File: "sheeter.yaml", Message: "所有表格都沒有欄位符合標籤「C」"}}, result.Issue)
}

func TestRunFailed(t *testing.T) {
	testcase := []struct {
		name     string
		setting  string
		book     map[string][]workbook.Sheet
		expected []report.Issue
	}{
		{"設定檔有錯", "tag: B", nil, []report.Issue{{File: "sheeter.yaml", Message: "缺少設定「data」"}, {File: "sheeter.yaml", Message: "缺少設定「source」"}}},
		{"只有空白的工作表", setting, map[string][]workbook.Sheet{"Card": {{Name: "Card"}}}, []report.Issue{{File: "sheeter.yaml", Message: "找不到任何表格"}}},
		{"所有的錯誤一起回報", setting, map[string][]workbook.Sheet{"Card": {card("Card", 305, "三")}, "Skill": {skill("Skill", 311), skill("技 能", 1)}, "技能": {skill("A", 1), skill("B", 1)}}, []report.Issue{
			{File: "gamedata/Card.xlsx", Sheet: "Card", Row: 5, Column: 3, Field: "SkillID", Message: "找不到「305」，表格 Skill 沒有這個索引"},
			{File: "gamedata/Card.xlsx", Sheet: "Card", Row: 6, Column: 3, Field: "SkillID", Message: "「三」不是整數"},
			{File: "gamedata/Skill.xlsx", Sheet: "技 能", Message: "工作表名稱只能使用英文字母、數字與底線"},
			{File: "gamedata/技能.xlsx", Message: "檔名只能使用英文字母、數字與底線，並以英文字母開頭"},
		}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			root := project(t, itor.setting, itor.book)
			result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
			require.Equal(t, itor.expected, result.Issue)
			require.False(t, result.Unreadable)
			require.NoDirExists(t, filepath.Join(root, "sheetdata"))
		})
	} // for
}

func TestRunUnreadable(t *testing.T) {
	root := project(t, setting, map[string][]workbook.Sheet{"Card": {card("Card", 311, 0)}})
	require.NoError(t, os.WriteFile(filepath.Join(root, "gamedata", "Skill.xlsx"), nil, 0o600))
	result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
	require.True(t, result.Unreadable)
	require.Len(t, result.Issue, 1) // 不回報找不到表格 Skill
	require.Equal(t, "gamedata/Skill.xlsx", result.Issue[0].File)
	require.Contains(t, result.Issue[0].Message, "檔案已損壞")
}

// TestRunOutput 測試任一個輸出目錄有錯時, 另一個也不寫入
func TestRunOutput(t *testing.T) {
	root := project(t, setting, map[string][]workbook.Sheet{"Skill": {skill("Skill", 311)}})
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sheetdata"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sheetdata", "skill.json"), []byte("企劃的檔案"), 0o600))
	result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{{File: "sheetdata", Message: "skill.json 已經存在，而且不是 Sheeter 產生的，請先移走"}}, result.Issue)
	require.NoDirExists(t, filepath.Join(root, "sheet"))
}

func project(t *testing.T, setting string, book map[string][]workbook.Sheet) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "gamedata"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sheeter.yaml"), []byte(setting), 0o600))

	for k, v := range book {
		require.NoError(t, workbook.Write(filepath.Join(root, "gamedata", k+".xlsx"), v))
	} // for

	return root
}

func card(name string, skill ...any) workbook.Sheet {
	row := [][]any{{nil, nil, "B"}, {nil, "int", "int>Skill"}, {nil, "ID", "SkillID"}, {nil, "編號", "技能"}}

	for i, itor := range skill {
		row = append(row, []any{nil, 101 + i, itor})
	} // for

	return workbook.Sheet{Name: name, Row: row}
}

func skill(name string, id int) workbook.Sheet {
	return workbook.Sheet{Name: name, Row: [][]any{{nil, nil, "B"}, {nil, "int", "string"}, {nil, "ID", "Name"}, {nil, "編號", "名稱"}, {nil, id, "重擊"}}}
}

// TestRunShared 測試輸出目錄建立後才發現是同一個目錄; Windows 會忽略檔名結尾的點
func TestRunShared(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("只有 Windows 會忽略檔名結尾的點")
	} // if

	root := project(t, "source: [gamedata]\ntag: B\ncode: out.\ndata: out\n", map[string][]workbook.Sheet{"Skill": {skill("Skill", 311)}})

	for range 2 {
		result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
		require.Equal(t, []report.Issue{{File: "sheeter.yaml", Message: "「code」與「data」不可是同一個目錄"}}, result.Issue)
		require.NoFileExists(t, filepath.Join(root, "out", "skill.json"))
	} // for
}

func TestRunForeign(t *testing.T) {
	root := project(t, setting, map[string][]workbook.Sheet{"Skill": {skill("Skill", 311)}})

	for _, itor := range []string{"sheetdata/skill.json", "sheet/skill.go", "sheet/sheeter.go"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.Dir(itor)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(root, itor), []byte("別人的檔案"), 0o600))
	} // for

	result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{
		{File: "sheet", Message: "sheeter.go 已經存在，而且不是 Sheeter 產生的，請先移走"},
		{File: "sheet", Message: "skill.go 已經存在，而且不是 Sheeter 產生的，請先移走"},
		{File: "sheetdata", Message: "skill.json 已經存在，而且不是 Sheeter 產生的，請先移走"},
	}, result.Issue)
}

// TestRunPartial 測試只寫入一部分時會註明, 還沒寫入就失敗時不會
func TestRunPartial(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root 可以寫入唯讀的目錄")
	} // if

	root := project(t, setting, map[string][]workbook.Sheet{"Skill": {skill("Skill", 311)}})
	option := Option{Config: filepath.Join(root, "sheeter.yaml")}
	require.Empty(t, Run(option, true).Issue)
	require.NoError(t, workbook.Write(filepath.Join(root, "gamedata", "Skill.xlsx"), []workbook.Sheet{skill("Skill", 312)}))
	require.NoError(t, workbook.Write(filepath.Join(root, "gamedata", "Card.xlsx"), []workbook.Sheet{skill("Card", 101)}))
	lock := filepath.Join(root, "sheetdata") // Windows 的唯讀目錄仍然可以寫入, 所以改用唯讀的檔案
	mode := os.FileMode(0o500)

	if runtime.GOOS == "windows" {
		lock, mode = filepath.Join(lock, "skill.json"), 0o400
	} // if

	require.NoError(t, os.Chmod(lock, mode))
	t.Cleanup(func() { _ = os.Chmod(lock, 0o700) })
	result := Run(option, true)
	require.Len(t, result.Issue, 1)
	require.True(t, result.Blocked)
	require.True(t, result.Partial)
	require.FileExists(t, filepath.Join(root, "sheet", "card.go"))
	require.NoError(t, os.Chmod(lock, 0o700))
	result = Run(option, true)
	require.Empty(t, result.Issue)
	require.False(t, result.Blocked)
	require.False(t, result.Partial)
}

// TestRunMany 測試多組輸出
func TestRunMany(t *testing.T) {
	many := "source: [gamedata]\noutput:\n  - {tag: S, data: server/data, go: server/code}\n  - {tag: C, data: client/data, csharp: client/code}\n"
	sheet := func(name string, tag ...any) workbook.Sheet {
		return workbook.Sheet{Name: name, Row: [][]any{append([]any{nil}, tag...), {nil, "int", "int", "string"}, {nil, "ID", "Cost", "Icon"}, {nil}, {nil, 1, 5, "a"}, {nil, 2, 6, "b"}}}
	}
	root := project(t, many, map[string][]workbook.Sheet{
		"Card":  {sheet("Card", nil, "S", "C")},
		"Drop":  {sheet("Drop", "S", nil, nil)},
		"Draft": {sheet("Draft", nil, "X", nil)},
	})
	option := Option{Config: filepath.Join(root, "sheeter.yaml")}
	result := Run(option, true)
	require.Empty(t, result.Issue)
	require.Equal(t, 2, result.Table) // 輸出到兩組的只算一次, 沒有輸出的不算
	require.Equal(t, 4, result.Record)
	require.Len(t, result.Change, 4)
	require.Equal(t, []string{".sheeter", "card.go", "drop.go", "sheeter.go"}, result.Change[0].Write)
	require.Equal(t, []string{".sheeter", "card.json", "drop.json"}, result.Change[1].Write)
	require.Equal(t, []string{".sheeter", "Card.cs", "Sheeter.cs"}, result.Change[2].Write)
	require.Equal(t, []string{".sheeter", "card.json"}, result.Change[3].Write)
	data, err := os.ReadFile(filepath.Join(root, "client", "data", "card.json"))
	require.NoError(t, err)
	require.NotContains(t, string(data), "Cost")

	root = project(t, many, map[string][]workbook.Sheet{"Card": {sheet("Card", "C", "S", nil)}})
	result = Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{{File: "sheeter.yaml", Row: 4, Message: "第 2 組輸出（標籤「C」）：所有表格都沒有欄位符合標籤「C」"}}, result.Issue)
	require.NoDirExists(t, filepath.Join(root, "server"))
}

// TestRunLanguage 測試語言的名稱限制只檢查輸出該語言的組別, 並與其他錯誤一起回報
func TestRunLanguage(t *testing.T) {
	many := "source: [gamedata]\noutput:\n  - {tag: S, data: server/data, go: server/code}\n  - {tag: C, data: client/data, csharp: client/code}\n"
	sheet := func(tag string) map[string][]workbook.Sheet {
		return map[string][]workbook.Sheet{"Skill": {{Name: "Skill", Row: [][]any{{nil, nil, tag, "SC"}, {nil, "int", "int", "int"}, {nil, "ID", "skill", "Cost"}, {nil}, {nil, 1, 5, "三"}}}}}
	}
	cost := report.Issue{File: "gamedata/Skill.xlsx", Sheet: "Skill", Row: 5, Column: 4, Field: "Cost", Message: "「三」不是整數"}
	result := Run(Option{Config: filepath.Join(project(t, many, sheet("S")), "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{cost}, result.Issue)
	result = Run(Option{Config: filepath.Join(project(t, many, sheet("C")), "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{
		{File: "gamedata/Skill.xlsx", Sheet: "Skill", Row: 3, Column: 3, Field: "Skill", Message: "輸出 C# 時，欄位不可與表格同名「Skill」"},
		cost,
	}, result.Issue)
}

// TestRunLanguageName 測試表格與欄位的名稱都有錯時, 不會因為都是空字串而回報同名
func TestRunLanguageName(t *testing.T) {
	root := project(t, "source: [gamedata]\ntag: B\ndata: data\ncsharp: code\n", map[string][]workbook.Sheet{
		"技能": {{Name: "Skill", Row: [][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "費用"}}}},
	})
	result := Run(Option{Config: filepath.Join(root, "sheeter.yaml")}, true)
	require.Equal(t, []report.Issue{
		{File: "gamedata/技能.xlsx", Message: "檔名只能使用英文字母、數字與底線，並以英文字母開頭"},
		{File: "gamedata/技能.xlsx", Sheet: "Skill", Row: 3, Column: 3, Message: "名稱「費用」只能使用英文字母、數字與底線，並以英文字母開頭"},
	}, result.Issue)
}

// TestLanguage 確認設定檔的每種語言都能產生程式碼
func TestLanguage(t *testing.T) {
	for _, itor := range config.Language {
		require.NotNil(t, render.Find(itor).Render, itor)
		require.NotNil(t, render.Find(itor).Check, itor)
	} // for
}
