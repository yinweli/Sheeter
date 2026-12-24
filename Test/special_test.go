package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

// TestReadme 測試 README.md 的設定檔與各語言的範例可以直接使用
func TestReadme(t *testing.T) {
	path, err := program()
	require.NoError(t, err)
	data, err := os.ReadFile("../README.md")
	require.NoError(t, err)
	block := func(language, prefix string) (result []string) {
		for _, itor := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "```"+language+"\n")[1:] {
			if text, _, _ := strings.Cut(itor, "```"); strings.HasPrefix(text, prefix) {
				result = append(result, text)
			} // if
		} // for

		return result
	}
	prepare := func(t *testing.T, setting string) string {
		root := t.TempDir()
		require.NoError(t, os.CopyFS(filepath.Join(root, "gamedata"), os.DirFS("../Example/gamedata")))
		require.NoError(t, os.WriteFile(filepath.Join(root, "sheeter.yaml"), []byte(setting), 0o600))
		code, stdout, stderr := run(t, path, root, testcase{Command: []string{"build"}})
		require.Equal(t, 0, code, stdout+stderr)
		return root
	}
	setting := block("yaml", "source:")
	require.Len(t, setting, 2)

	for _, itor := range setting {
		prepare(t, regexp.MustCompile(`tag: \w+`).ReplaceAllString(itor, "tag: B")) // 範例的表格只有標籤 B
	} // for

	execute := func(t *testing.T, root string, command ...string) {
		t.Helper()
		target := exec.CommandContext(t.Context(), command[0], command[1:]...)
		target.Dir = root
		target.Env = append(os.Environ(), dotnet...)
		output, err := target.CombinedOutput()
		require.NoError(t, err, string(output))
	}

	t.Run("typescript", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, ready(t, "npm"))
		code := block("typescript", "import { readFile }")
		require.Len(t, code, 1)
		root := prepare(t, "source: [gamedata]\ntag: B\ndata: sheetdata\ntypescript: sheet\n")
		install(t, filepath.Join("Language", "typescript"), root)
		require.NoError(t, os.WriteFile(filepath.Join(root, "node.d.ts"), []byte(`declare module "node:fs/promises" {
    export function readFile(path: string, encoding: "utf8"): Promise<string>;
}
`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(root, "use.ts"), []byte(strings.Replace(code[0], `"./sheet/sheeter"`, `"./sheet/sheeter.js"`, 1)), 0o600))
		execute(t, root, "npm", "ci", "--no-audit", "--no-fund")
		execute(t, root, "node", "node_modules/new/bin/tsc", "--ignoreConfig", "--strict", "--target", "es2022", "--lib", "es2022,dom",
			"--module", "nodenext", "--types", "", "--rootDir", ".", "--outDir", "output", "use.ts", "node.d.ts")
		execute(t, root, "node", "output/use.js")
	})
	t.Run("python", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, ready(t, interpreter()))
		code := block("python", "from pathlib")
		require.Len(t, code, 1)
		root := prepare(t, "source: [gamedata]\ntag: B\ndata: sheetdata\npython: sheet\n")
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.py"), []byte(code[0]), 0o600))
		execute(t, root, interpreter(), "-X", "utf8", "main.py")
	})
	t.Run("gdscript", func(t *testing.T) {
		t.Parallel()
		code := block("gdscript", "extends Node")
		require.Len(t, code, 1)

		for _, itor := range godotCase() {
			require.NoError(t, ready(t, itor.tool...))
			root := prepare(t, "source: [gamedata]\ntag: B\ndata: sheetdata\ngdscript: sheet\n")
			project, err := os.ReadFile(filepath.Join("Language", "gdscript", "project.godot"))
			require.NoError(t, err)

			for k, v := range map[string]string{
				"project.godot": string(project),
				"use.gd":        code[0],
				"main.gd":       "extends SceneTree\nfunc _init() -> void:\n\tvar node: Node = (load(\"res://use.gd\") as GDScript).new()\n\troot.add_child(node)\n",
			} {
				require.NoError(t, os.WriteFile(filepath.Join(root, k), []byte(v), 0o600))
			} // for

			launch(t, root, itor.tool[0], "--headless", "--path", ".", "--import")
			stdout, stderr := launch(t, root, itor.tool[0], "--headless", "--quit-after", "2", "--path", ".", "--script", "main.gd")
			require.NotContains(t, stderr, "ERROR")
			require.Contains(t, stdout, "招牌定食 上菜")
		} // for
	})
	t.Run("cpp", func(t *testing.T) {
		t.Parallel()
		code := block("cpp", "#include <fstream>")
		require.Len(t, code, 1)
		itor := cppCase()[0]
		require.NoError(t, ready(t, itor.tool...))
		root := prepare(t, "source: [gamedata]\ntag: B\ndata: sheetdata\ncpp: sheet\n")
		install(t, filepath.Join("Language", "cpp"), root)
		require.NoError(t, os.MkdirAll(filepath.Join(root, "single"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(root, "single", "sheeter.cpp"), nil, 0o600)) // 只測試範例
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.cpp"), []byte("\uFEFF"+code[0]), 0o600))
		stdout := ""

		for _, command := range itor.command {
			stdout, _ = launch(t, root, command...)
		} // for

		require.Contains(t, stdout, "招牌定食 上菜")
	})
	t.Run("csharp", func(t *testing.T) {
		t.Parallel()
		require.NoError(t, ready(t, "dotnet"))
		code := block("csharp", "using System;")
		require.Len(t, code, 1)
		root := prepare(t, "source: [gamedata]\ntag: B\ndata: sheetdata\ncsharp: csharp/Sheet\n")
		install(t, filepath.Join("Language", "csharp", "Program"), filepath.Join(root, "csharp", "Program"))
		require.NoError(t, os.Remove(filepath.Join(root, "csharp", "Program", "Dump.cs")))
		require.NoError(t, os.WriteFile(filepath.Join(root, "csharp", "Program", "Program.cs"), []byte(code[0]), 0o600))

		execute(t, root, "dotnet", "build", "csharp/Program", "--nologo", "-v", "q", "-o", "Output", "-p:Nullable=enable")
		execute(t, root, "dotnet", "Output/Program.dll")
	})
}
