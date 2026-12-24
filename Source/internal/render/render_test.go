package render

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

func TestJSON(t *testing.T) {
	file := JSON(card(t))
	require.Equal(t, "card.json", file.Name)
	require.Equal(t, `{
    "2": {
        "ID": 2,
        "Name": "\"<b>\\&\n招牌",
        "Effect": [],
        "Rate": 0.1
    },
    "10": {
        "ID": 10,
        "Name": "",
        "Effect": [
            1,
            2
        ],
        "Rate": 0
    },
    "100": {
        "ID": 100,
        "Name": "暖胃湯品",
        "Effect": [
            3
        ],
        "Rate": -1.5
    }
}
`, string(file.Content))
}

func TestJSONValue(t *testing.T) {
	item := &table.Table{
		Name: "GameSetting",
		Column: []table.Column{
			column(t, "ID", "string"), column(t, "Open", "bool"), column(t, "Long", "long"), column(t, "Double", "double"),
			column(t, "Tag", "string[]"), column(t, "Flag", "bool[]"), column(t, "Rate", "float[]"),
		},
		Record: []table.Record{
			{Value: []any{"b", true, int64(math.MaxInt64), 1e39, []string{"a", "<"}, []bool{true}, []float32{0.1}}},
			{Value: []any{"B", false, int64(math.MinInt64), 0.30000000000000004, []string{}, []bool{}, []float32{}}},
			{Value: []any{"é\t", false, int64(0), 1e-7, []string{}, []bool{}, []float32{}}},
		},
	}
	file := JSON(item)
	require.Equal(t, "gameSetting.json", file.Name)
	require.Equal(t, `{
    "B": {
        "ID": "B",
        "Open": false,
        "Long": -9223372036854775808,
        "Double": 0.30000000000000004,
        "Tag": [],
        "Flag": [],
        "Rate": []
    },
    "b": {
        "ID": "b",
        "Open": true,
        "Long": 9223372036854775807,
        "Double": 1e+39,
        "Tag": [
            "a",
            "<"
        ],
        "Flag": [
            true
        ],
        "Rate": [
            0.1
        ]
    },
    "é\t": {
        "ID": "é\t",
        "Open": false,
        "Long": 0,
        "Double": 1e-7,
        "Tag": [],
        "Flag": [],
        "Rate": []
    }
}
`, string(file.Content))
	item.Record = nil
	require.Equal(t, "{}\n", string(JSON(item).Content))
}

func TestRender(t *testing.T) {
	testcase := []struct {
		language string
		expected []string
	}{
		{"go", []string{"card.go", "gameSetting.go", "sheeter.go"}},
		{"csharp", []string{"Card.cs", "GameSetting.cs", "Sheeter.cs"}},
		{"typescript", []string{"sheeter.ts"}},
		{"python", []string{"sheeter.py"}},
	}

	for _, itor := range testcase {
		t.Run(itor.language, func(t *testing.T) {
			file, err := Find(itor.language).Render([]*table.Table{setting(t), card(t)})
			require.NoError(t, err)
			name := []string{}

			for _, itor := range file {
				name = append(name, itor.Name)
				expected, err := os.ReadFile(filepath.Join("testdata", itor.Name+".golden"))
				require.NoError(t, err)

				if slices.Contains([]string{"Sheeter.cs", "sheeter.ts", "sheeter.py"}, itor.Name) { // 後半是固定的內容, 由 Test/Language 執行
					require.True(t, strings.HasPrefix(string(itor.Content), string(expected)), string(itor.Content))
					continue
				} // if

				require.Equal(t, string(expected), string(itor.Content))
			} // for

			require.Equal(t, itor.expected, name)
		})
	} // for
}

// TestKind 確認每種語言都能對應所有的型別
func TestKind(t *testing.T) {
	expected := map[string][]string{ // 依序是 Go, C#, TypeScript 與 Python
		"bool":   {"bool", "bool", "boolean", "bool"},
		"int":    {"int32", "int", "number", "int"},
		"long":   {"int64", "long", "number", "int"},
		"float":  {"float32", "float", "number", "float"},
		"double": {"float64", "double", "number", "float"},
		"string": {"string", "string", "string", "str"},
	}

	for _, itor := range table.TypeName() {
		require.Contains(t, expected, itor)
		one, array := table.Type{Name: itor}, table.Type{Name: itor, Array: true}
		name := expected[itor]
		require.Equal(t, name, []string{kindGo(one), kindCSharp(one), kindTypeScript(one), kindPython(one)})
		require.Equal(t, []string{"[]" + name[0], name[1] + "[]", name[2] + "[]", "list[" + name[3] + "]"}, []string{kindGo(array), kindCSharp(array), kindTypeScript(array), kindPython(array)})
	} // for
}

func TestComment(t *testing.T) {
	require.Equal(t, "生命 上限", oneLine(" 生命\n上限\uFEFF "))
	require.Equal(t, "一 二 三 四", oneLine("一\u0085二\u2028三\u2029\t 四\x01"))
	require.Equal(t, "a&lt;b&gt; &amp;amp;", commentCSharp("a<b>\n&amp;\uFFFE"))
	require.Equal(t, "註解：@ts-ignore * / a", commentTypeScript("@ts-ignore */\na"))
	require.Equal(t, "a@b", commentTypeScript("a@b"))
	require.Equal(t, `\\d \"引號\"`, commentPython("\\d \"引號\""))
	item := card(t)
	item.Column[1].Note = "+build 建造花費"
	file, err := renderGo([]*table.Table{item})
	require.NoError(t, err)
	require.Contains(t, string(file[0].Content), "// 註解：+build 建造花費\n")
	require.NotContains(t, string(file[0].Content), "//go:build")
}

// blank 產生沒有資料的表格
func blank(t *testing.T, name string, field ...string) *table.Table {
	t.Helper()
	result := &table.Table{Name: name, File: "Skill.xlsx", Sheet: "Data"}

	for i, itor := range field {
		value := column(t, itor, "int")
		value.Index = i + 2
		result.Column = append(result.Column, value)
	} // for

	return result
}

func TestCheckCSharp(t *testing.T) {
	item := func(name string, field ...string) *table.Table { return blank(t, name, field...) }
	require.Empty(t, checkCSharp(item("Skill", "ID", "SKILL", "FileName")))
	require.Empty(t, checkCSharp(item("", ""))) // 名稱有錯時已經回報過
	require.Equal(t, []report.Issue{
		{File: "Skill.xlsx", Sheet: "Data", Row: 3, Column: 2, Field: "Skill", Message: "輸出 C# 時，欄位不可與表格同名「Skill」"},
	}, checkCSharp(item("Skill", "Skill", "Name")))
	require.Equal(t, []report.Issue{{File: "Skill.xlsx", Sheet: "Data", Message: "輸出 C# 時，表格不可命名為 Filename"}}, checkCSharp(item("Filename", "ID")))
	require.Empty(t, checkGo(item("Filename", "Filename")))
}

// TestCheckTypeScript 測試 number 不能正確表示的整數
func TestCheckTypeScript(t *testing.T) {
	item := &table.Table{
		Name:   "Skill",
		File:   "Skill.xlsx",
		Sheet:  "Data",
		Column: []table.Column{column(t, "ID", "long"), column(t, "Exp", "long[]"), column(t, "Rate", "double"), column(t, "Note", "string")},
		Record: []table.Record{
			{Row: 5, Value: []any{int64(9007199254740991), []int64{-9007199254740991}, 1e20, "9007199254740992"}},
			{Row: 6, Value: []any{int64(9007199254740992), []int64{1, -9007199254740992, math.MaxInt64}, 0.0, ""}},
			{Row: 7, Value: []any{nil, nil, nil, nil}}, // 內容有錯時已經回報過
		},
	}
	item.Column[0].Index, item.Column[1].Index = 2, 3
	message := "超出 TypeScript 能正確表示的整數範圍（-9007199254740991 到 9007199254740991），請把型別改為 string，或不輸出到 TypeScript"
	require.Equal(t, []report.Issue{
		{File: "Skill.xlsx", Sheet: "Data", Row: 6, Column: 2, Field: "ID", Message: "「9007199254740992」" + message},
		{File: "Skill.xlsx", Sheet: "Data", Row: 6, Column: 3, Field: "Exp", Message: "「-9007199254740992」" + message},
		{File: "Skill.xlsx", Sheet: "Data", Row: 6, Column: 3, Field: "Exp", Message: "「9223372036854775807」" + message},
	}, checkTypeScript(item))
}

func TestCheckPython(t *testing.T) {
	require.Empty(t, checkPython(blank(t, "Skill", "ID", "NONE", "Class", "Nonexistent")))
	require.Equal(t, []report.Issue{
		{File: "Skill.xlsx", Sheet: "Data", Message: "輸出 Python 時，表格不可命名為 None"},
		{File: "Skill.xlsx", Sheet: "Data", Row: 3, Column: 3, Field: "True", Message: "輸出 Python 時，欄位不可命名為 True"},
		{File: "Skill.xlsx", Sheet: "Data", Row: 3, Column: 4, Field: "False", Message: "輸出 Python 時，欄位不可命名為 False"},
	}, checkPython(blank(t, "None", "ID", "True", "False")))
}

// TestGoLoad 編譯產生的程式碼, 並載入產生的 JSON
func TestGoLoad(t *testing.T) {
	root := t.TempDir()
	item := []*table.Table{card(t), setting(t)}
	code, err := renderGo(item)
	require.NoError(t, err)
	write := func(name string, data []byte) {
		path := filepath.Join(root, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, data, 0o600))
	}

	for _, itor := range code {
		write("sheeter/"+itor.Name, itor.Content)
	} // for

	for _, itor := range item {
		file := JSON(itor)
		write("data/"+file.Name, file.Content)
	} // for

	source, err := os.ReadFile(filepath.Join("testdata", "load_test.go.txt"))
	require.NoError(t, err)
	write("go.mod", []byte("module game\n\ngo 1.23\n"))
	write("load_test.go", source)
	command := exec.CommandContext(t.Context(), "go", "test", "./...")
	command.Dir = root
	command.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	command = exec.CommandContext(t.Context(), "go", "vet", "./...")
	command.Dir = root
	command.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off")
	output, err = command.CombinedOutput()
	require.NoError(t, err, string(output))
}

func card(t *testing.T) *table.Table {
	t.Helper()
	return &table.Table{
		Name:  "Card",
		File:  "gamedata/Card.xlsx",
		Sheet: "Card",
		Column: []table.Column{
			note(column(t, "ID", "int"), "編號"),
			note(column(t, "Name", "string"), "名稱\n第二行\uFEFF"),
			column(t, "Effect", "int[]>Effect"),
			note(column(t, "Rate", "float"), "機率"),
		},
		Record: []table.Record{
			{Value: []any{int32(10), "", []int32{1, 2}, float32(0)}},
			{Value: []any{int32(2), "\"<b>\\&\n招牌", []int32{}, float32(0.1)}},
			{Value: []any{int32(100), "暖胃湯品", []int32{3}, float32(-1.5)}},
		},
	}
}

func setting(t *testing.T) *table.Table {
	t.Helper()
	return &table.Table{
		Name:   "GameSetting",
		File:   "gamedata/Game.xlsx",
		Sheet:  "Setting",
		Column: []table.Column{note(column(t, "ID", "string"), "名稱"), note(column(t, "Value", "long"), "內容")},
		Record: []table.Record{{Value: []any{"start", int64(9007199254740993)}}, {Value: []any{"End", int64(0)}}},
	}
}

func column(t *testing.T, name, kind string) table.Column {
	t.Helper()
	result, err := table.ParseType(kind)
	require.NoError(t, err)
	return table.Column{Name: name, Type: result}
}

func note(column table.Column, note string) table.Column {
	column.Note = note
	return column
}
