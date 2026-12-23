package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

const valid = "source: [gamedata]\ntag: BS\ndata: out\n"

func TestLoad(t *testing.T) {
	root := t.TempDir()
	path := write(t, root, "my game/sheeter.yaml", "\uFEFFsource:\r\n  - gamedata\r\n  - 'other\\Card.xlsx'\r\ntag: BS\r\ncode: ../code\r\ndata: sheet\\data\r\nafter: [roditool, sheet, --data, \"\"]\r\n")
	directory := filepath.Join(root, "my game")
	result, issue := Load(path, "")
	require.Empty(t, issue)
	require.Equal(t, &Config{
		Path:      path,
		Directory: directory,
		Source:    []string{filepath.Join(directory, "gamedata"), filepath.Join(directory, "other", "Card.xlsx")},
		Tag:       "BS",
		Code:      filepath.Join(root, "code"),
		Data:      filepath.Join(directory, "sheet", "data"),
		After:     []string{"roditool", "sheet", "--data", ""},
	}, result)

	result, issue = Load(path, "C")
	require.Empty(t, issue)
	require.Equal(t, "C", result.Tag)
	result, issue = Load(write(t, root, "sheeter.yaml", "source: ["+filepath.ToSlash(root)+"]\ntag: 12\ndata: out\n"), "")
	require.Empty(t, issue)
	require.Equal(t, []string{root}, result.Source)
	require.Equal(t, "12", result.Tag)
	require.Empty(t, result.Code)
	require.Empty(t, result.After)
}

func TestLoadRelative(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	write(t, root, "game/sheeter.yaml", valid)
	result, issue := Load("game/sheeter.yaml", "")
	require.Empty(t, issue)
	require.True(t, filepath.IsAbs(result.Directory))
	require.Equal(t, "game", filepath.Base(result.Directory))
	require.Equal(t, "gamedata/Card.xlsx", result.Relative(filepath.Join(result.Directory, "gamedata", "Card.xlsx")))
	require.Equal(t, "../Card.xlsx", result.Relative(filepath.Join(filepath.Dir(result.Directory), "Card.xlsx")))
}

func TestLoadFailed(t *testing.T) {
	testcase := []struct {
		name     string
		data     string
		tag      string
		expected []report.Issue
	}{
		{"空白", "", "", []report.Issue{{Message: "缺少設定「data」"}, {Message: "缺少設定「source」"}, {Message: "缺少設定「tag」"}}},
		{"不是設定", "- gamedata", "", []report.Issue{{Row: 1, Message: "格式不正確，每一行必須是「項目: 內容」"}}},
		{"不認得的設定", valid + "autoKey: true\nTag: B\n", "", []report.Issue{{Row: 4, Message: "不認得設定「autoKey」"}, {Row: 5, Message: "不認得設定「Tag」"}}},
		{"重複", valid + "tag: C\n", "", []report.Issue{{Row: 4, Message: "設定「tag」重複"}}},
		{"沒有內容", "source:\ntag:\ndata:\ncode: ''\n", "", []report.Issue{
			{Row: 1, Message: "設定「source」必須是清單，而且至少有一項"},
			{Row: 2, Message: "設定「tag」必須是文字，而且不可空白"},
			{Row: 3, Message: "設定「data」必須是文字，而且不可空白"},
			{Row: 4, Message: "設定「code」必須是文字，而且不可空白"},
		}},
		{"種類不正確", "source: gamedata\ntag: [B]\ndata: {}\n", "", []report.Issue{
			{Row: 1, Message: "設定「source」必須是清單，而且至少有一項"},
			{Row: 2, Message: "設定「tag」必須是文字，而且不可空白"},
			{Row: 3, Message: "設定「data」必須是文字，而且不可空白"},
		}},
		{"清單的內容", "source: [[a], '']\ntag: B\ndata: out\nafter: ['']\n", "", []report.Issue{
			{Row: 1, Message: "設定「source」的內容必須是文字，而且不可空白"},
			{Row: 1, Message: "設定「source」的內容必須是文字，而且不可空白"},
			{Row: 4, Message: "設定「after」的第一項必須是程式的名稱或路徑"},
		}},
		{"空的清單", "source: []\ntag: B\ndata: out\nafter: []\n", "", []report.Issue{
			{Row: 1, Message: "設定「source」必須是清單，而且至少有一項"},
			{Row: 4, Message: "設定「after」必須是清單，而且至少有一項"},
		}},
		{"標籤", "source: [a]\ntag: B-\ndata: out\n", "", []report.Issue{{Row: 2, Message: "標籤「B-」只能使用英文字母與數字"}}},
		{"旗標的標籤", valid, "B S", []report.Issue{{Message: "標籤「B S」只能使用英文字母與數字"}}},
		{"相同的目錄", valid + "code: ./Out/\n", "", []report.Issue{{Message: "「code」與「data」不可是同一個目錄"}}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			for i := range itor.expected {
				itor.expected[i].File = "sheeter.yaml"
			} // for

			result, issue := Load(write(t, t.TempDir(), "sheeter.yaml", itor.data), itor.tag)
			report.Sort(issue)
			require.Nil(t, result)
			require.Equal(t, itor.expected, issue)
		})
	} // for

	result, issue := Load(write(t, t.TempDir(), "sheeter.yaml", "source: [a\ntag: B"), "")
	require.Nil(t, result)
	require.Len(t, issue, 1)
	require.Contains(t, issue[0].Message, "格式不正確")

	result, issue = Load("none/sheeter.yaml", "")
	require.Nil(t, result)
	require.Equal(t, []report.Issue{{File: "sheeter.yaml", Message: "找不到設定檔「none/sheeter.yaml」"}}, issue)
}

func TestFind(t *testing.T) {
	root := t.TempDir()

	for _, itor := range []string{"a/Card.xlsx", "a/b c/技能/Skill.XLSX", "a/_Note.xlsx", "a/~$Card.xlsx", "a/.Card.xlsx", "a/Card.xls", "a/readme.txt", "Guest.xlsx", "_Note.xlsx"} {
		write(t, root, itor, "")
	} // for

	testcase := []struct {
		name     string
		source   []string
		expected []string
		issue    []report.Issue
	}{
		{"目錄", []string{"a"}, []string{"a/Card.xlsx", "a/b c/技能/Skill.XLSX"}, nil},
		{"檔案", []string{"a", "Guest.xlsx", "a/Card.xlsx", "a", "_Note.xlsx"}, []string{"Guest.xlsx", "a/Card.xlsx", "a/b c/技能/Skill.XLSX"}, nil},
		{"不存在", []string{"none", "a", "x/none.xlsx"}, []string{"a/Card.xlsx", "a/b c/技能/Skill.XLSX"}, []report.Issue{
			{File: "none", Message: "找不到檔案或目錄，請確認設定檔的「source」"},
			{File: "x/none.xlsx", Message: "找不到檔案或目錄，請確認設定檔的「source」"},
		}},
		{"不是 Excel", []string{"a/Card.xls"}, nil, []report.Issue{{File: "a/Card.xls", Message: "只能使用 .xlsx 檔案"}}},
		{"沒有表格", []string{"_Note.xlsx"}, nil, []report.Issue{{File: "sheeter.yaml", Message: "找不到任何表格"}}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			config := &Config{Path: filepath.Join(root, "sheeter.yaml"), Directory: root}

			for _, source := range itor.source {
				config.Source = append(config.Source, filepath.Join(root, source))
			} // for

			file, issue := config.Find()
			var actual []string

			for _, itor := range file {
				actual = append(actual, config.Relative(itor))
			} // for

			report.Sort(issue)
			require.Equal(t, itor.expected, actual)
			require.Equal(t, itor.issue, issue)
		})
	} // for
}

func write(t *testing.T, root, name, data string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(t, os.WriteFile(path, []byte(data), 0o600))
	return path
}
