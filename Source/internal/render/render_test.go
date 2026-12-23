package render

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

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

func TestGo(t *testing.T) {
	file, err := Go([]*table.Table{setting(t), card(t)})
	require.NoError(t, err)
	name := []string{}

	for _, itor := range file {
		name = append(name, itor.Name)
		expected, err := os.ReadFile(filepath.Join("testdata", itor.Name+".golden"))
		require.NoError(t, err)
		require.Equal(t, string(expected), string(itor.Content))
	} // for

	require.Equal(t, []string{"card.go", "gameSetting.go", "sheeter.go"}, name)
}

func TestComment(t *testing.T) {
	require.Equal(t, "生命 上限", comment(" 生命\n上限\uFEFF "))
	item := card(t)
	item.Column[1].Note = "+build 建造花費"
	file, err := Go([]*table.Table{item})
	require.NoError(t, err)
	require.Contains(t, string(file[0].Content), "// 註解：+build 建造花費\n")
	require.NotContains(t, string(file[0].Content), "//go:build")
}

// TestGoLoad 編譯產生的程式碼, 並載入產生的 JSON
func TestGoLoad(t *testing.T) {
	root := t.TempDir()
	item := []*table.Table{card(t), setting(t)}
	code, err := Go(item)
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
