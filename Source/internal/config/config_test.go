package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
		Output: []Output{{
			Tag:  "BS",
			Data: filepath.Join(directory, "sheet", "data"),
			Code: []Code{{Language: "go", Directory: filepath.Join(root, "code"), name: "code"}},
		}},
		After: []string{"roditool", "sheet", "--data", ""},
	}, result)

	result, issue = Load(path, "C")
	require.Empty(t, issue)
	require.Equal(t, "C", result.Output[0].Tag)
	result, issue = Load(write(t, root, "sheeter.yaml", "source: ["+filepath.ToSlash(root)+"]\ntag: 12\ndata: out\n"), "")
	require.Empty(t, issue)
	require.Equal(t, []string{root}, result.Source)
	require.Equal(t, "12", result.Output[0].Tag)
	require.Empty(t, result.Output[0].Code)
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
		{"相同的目錄, 使用 go", valid + "go: ./Out/\n", "", []report.Issue{{Message: "「go」與「data」不可是同一個目錄"}}},
		{"同時使用 code 與 go", valid + "code: a\ngo: b\n", "", []report.Issue{{Row: 5, Message: "「code」與「go」相同，不可同時使用"}}},
		{"同時使用 output 與最外層的項目", valid + "output:\n  - {tag: C, data: c}\n", "", []report.Issue{
			{Row: 2, Message: "「tag」不可與「output」同時使用，請移到其中一組"},
			{Row: 3, Message: "「data」不可與「output」同時使用，請移到其中一組"},
		}},
		{"output 不是清單", "source: [a]\noutput: {tag: C, data: c}\n", "", []report.Issue{{Row: 2, Message: "設定「output」必須是清單，而且至少有一項"}}},
		{"output 沒有內容", "source: [a]\noutput: []\n", "", []report.Issue{{Row: 2, Message: "設定「output」必須是清單，而且至少有一項"}}},
		{"各組的內容", "source: [a]\noutput:\n  - tag: S\n    code: s\n  - C\n  - tag: C-\n    data: ''\n    tag: C\n", "", []report.Issue{
			{Row: 3, Message: "第 1 組輸出（標籤「S」）：缺少設定「data」"},
			{Row: 4, Message: "第 1 組輸出（標籤「S」）：不認得設定「code」"},
			{Row: 5, Message: "第 2 組輸出：格式不正確，每一行必須是「項目: 內容」"},
			{Row: 6, Message: "第 3 組輸出（標籤「C-」）：標籤「C-」只能使用英文字母與數字"},
			{Row: 7, Message: "第 3 組輸出（標籤「C-」）：設定「data」必須是文字，而且不可空白"},
			{Row: 8, Message: "第 3 組輸出（標籤「C-」）：設定「tag」重複"},
		}},
		{"兩組使用相同的目錄", "source: [a]\noutput:\n  - {tag: S, data: x, go: y}\n  - {tag: C, data: ./X/, csharp: y}\n", "", []report.Issue{
			{Row: 4, Message: "第 2 組輸出（標籤「C」）的「csharp」與第 1 組輸出（標籤「S」）的「go」不可是同一個目錄"},
			{Row: 4, Message: "第 2 組輸出（標籤「C」）的「data」與第 1 組輸出（標籤「S」）的「data」不可是同一個目錄"},
		}},
		{"兩組以上使用旗標", "source: [a]\noutput:\n  - {tag: S, data: x}\n  - {tag: C, data: y}\n", "G", []report.Issue{{Message: "設定檔有兩組以上的輸出，不可使用 --tag"}}},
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

// TestFindLink 測試跟著目錄的連結進入, 不可無聲略過
func TestFindLink(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "gamedata", "deep"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(other, "Guest.xlsx"), nil, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "gamedata", "Card.xlsx"), nil, 0o600))
	link(t, other, filepath.Join(root, "gamedata", "people"))
	link(t, filepath.Join(root, "gamedata"), filepath.Join(root, "gamedata", "deep", "loop")) // 指向上層, 不可無限循環
	config := &Config{Path: filepath.Join(root, "sheeter.yaml"), Directory: root, Source: []string{filepath.Join(root, "gamedata")}}
	file, issue := config.Find()
	require.Empty(t, issue)
	require.Equal(t, []string{filepath.Join(root, "gamedata", "Card.xlsx"), filepath.Join(root, "gamedata", "people", "Guest.xlsx")}, file)

	// 連結的目標不存在
	require.NoError(t, os.RemoveAll(other))
	_, issue = config.Find()
	require.Equal(t, []report.Issue{{File: "gamedata/people", Message: "連結指向的位置不存在"}}, issue)
}

// TestLoadShared 測試 code 與 data 的路徑不同, 實際上是同一個目錄
func TestLoadShared(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "sheetdata"), 0o750))
	link(t, filepath.Join(root, "sheetdata"), filepath.Join(root, "sheet"))
	path := filepath.Join(root, "sheeter.yaml")
	require.NoError(t, os.WriteFile(path, []byte("source: [gamedata]\ntag: B\ncode: sheet\ndata: sheetdata\n"), 0o600))
	_, issue := Load(path, "")
	require.Equal(t, []report.Issue{{File: "sheeter.yaml", Message: "「code」與「data」不可是同一個目錄"}}, issue)
}

func TestLoadAlias(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sheeter.yaml")
	require.NoError(t, os.WriteFile(path, []byte("source: &list [gamedata]\ntag: B\ndata: &data sheetdata\nafter: [tool, *data]\n"), 0o600))
	config, issue := Load(path, "")
	require.Empty(t, issue)
	require.Equal(t, []string{"tool", "sheetdata"}, config.After)
	require.NoError(t, os.WriteFile(path, []byte("source: &list [gamedata]\ntag: B\ndata: sheetdata\nafter: *list\n"), 0o600))
	config, issue = Load(path, "")
	require.Empty(t, issue)
	require.Equal(t, []string{"gamedata"}, config.After)
}

// link 建立目錄的連結; Windows 建立符號連結需要權限, 所以使用 junction
func link(t *testing.T, target, path string) {
	t.Helper()

	if runtime.GOOS != "windows" {
		require.NoError(t, os.Symlink(target, path))
		return
	} // if

	output, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", path, target).CombinedOutput()
	require.NoError(t, err, string(output))
}

// TestFindLinkMany 測試互相指向的連結, 每個目標只進入一次
func TestFindLinkMany(t *testing.T) {
	root := t.TempDir()
	name := []string{"a", "b", "c", "d", "e", "f"}

	for _, itor := range name {
		require.NoError(t, os.Mkdir(filepath.Join(root, itor), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(root, itor, itor+".xlsx"), nil, 0o600))
	} // for

	for _, itor := range name {
		for _, target := range name {
			if itor != target {
				link(t, filepath.Join(root, target), filepath.Join(root, itor, "to_"+target))
			} // if
		} // for
	} // for

	config := &Config{Path: filepath.Join(root, "sheeter.yaml"), Directory: root, Source: []string{root}}
	file, issue := config.Find()
	require.Empty(t, issue)
	require.GreaterOrEqual(t, len(file), len(name))
	require.LessOrEqual(t, len(file), 2*len(name)) // 目錄本身一次, 連結最多一次
}

// TestLoadOutput 測試多組輸出
func TestLoadOutput(t *testing.T) {
	root := t.TempDir()
	path := write(t, root, "sheeter.yaml", `source: [gamedata]
output:
  - tag: S
    data: server/data
    go: server/sheet
  - &client
    tag: C
    data: client/data
    csharp: client/sheet
`)
	result, issue := Load(path, "")
	require.Empty(t, issue)
	require.Equal(t, []Output{
		{Line: 3, Tag: "S", Data: filepath.Join(root, "server", "data"), Code: []Code{{Language: "go", Directory: filepath.Join(root, "server", "sheet"), name: "go"}}},
		{Line: 6, Tag: "C", Data: filepath.Join(root, "client", "data"), Code: []Code{{Language: "csharp", Directory: filepath.Join(root, "client", "sheet"), name: "csharp"}}},
	}, result.Output)

	// 只有一組時, 可以使用旗標取代
	path = write(t, root, "sheeter.yaml", "source: [gamedata]\noutput: [{tag: S, data: x}]\n")
	result, issue = Load(path, "G")
	require.Empty(t, issue)
	require.Equal(t, "G", result.Output[0].Tag)
}

// TestLoadOutputAlias 測試使用別名時, 錯誤指出使用的位置, 不是定義的位置
func TestLoadOutputAlias(t *testing.T) {
	path := write(t, t.TempDir(), "sheeter.yaml", "source: [a]\noutput:\n  - &group\n    tag: &tag S!\n    data: x\n  - *group\n  - tag: *tag\n    data: y\n")
	_, issue := Load(path, "")
	report.Sort(issue)
	require.Equal(t, []report.Issue{
		{File: "sheeter.yaml", Row: 4, Message: "第 1 組輸出（標籤「S!」）：標籤「S!」只能使用英文字母與數字"},
		{File: "sheeter.yaml", Row: 4, Message: "第 2 組輸出（標籤「S!」）：標籤「S!」只能使用英文字母與數字"},
		{File: "sheeter.yaml", Row: 6, Message: "第 2 組輸出（標籤「S!」）的「data」與第 1 組輸出（標籤「S!」）的「data」不可是同一個目錄"},
		{File: "sheeter.yaml", Row: 7, Message: "第 3 組輸出（標籤「S!」）：標籤「S!」只能使用英文字母與數字"},
	}, issue)
}
