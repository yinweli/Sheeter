package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

// TestMain 設定環境變數時, 執行檔扮演遊戲專案的檢查程式
func TestMain(m *testing.M) {
	if os.Getenv("SHEETER_TEST_AFTER") == "" {
		os.Exit(m.Run())
	} // if

	_, _ = os.Stdout.WriteString("檢查技能") // 結尾沒有換行

	if os.Args[1] == "fail" {
		os.Exit(3)
	} // if
}

func TestRun(t *testing.T) {
	testcase := []struct {
		name   string
		arg    []string
		code   int
		stdout string
		stderr string
	}{
		{"沒有命令", nil, 1, "", "用法"},
		{"說明", []string{"--help"}, 0, "用法", ""},
		{"版本", []string{"version"}, 0, "sheeter ", ""},
		{"打錯命令", []string{"biuld"}, 1, "", "沒有「biuld」這個命令"},
		{"build 的說明", []string{"build", "--help"}, 0, "sheeter build --config", ""},
		{"check 的說明", []string{"check", "-h"}, 0, "sheeter check --config", ""},
		{"watch 的說明", []string{"watch", "--help"}, 0, "sheeter watch --config", ""},
		{"watch 不在終端機", []string{"watch"}, 1, "", "watch 只能在終端機使用，CI 請使用 build 或 check"},
		{"version 的說明", []string{"version", "--help"}, 0, "顯示 Sheeter 的版本", ""},
		{"打錯旗標", []string{"build", "--tags", "B"}, 1, "", "不認得的旗標「--tags」"},
		{"version 沒有旗標", []string{"version", "--tag", "B"}, 1, "", "不認得的旗標「--tag」"},
		{"旗標沒有內容", []string{"build", "--tag"}, 1, "", "旗標「--tag」需要內容"},
		{"旗標接著另一個旗標", []string{"build", "--tag", "--config", "a"}, 1, "", "旗標「--tag」需要內容"},
		{"多餘的參數", []string{"build", "game"}, 1, "", "不認得的參數「game」"},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			require.Equal(t, itor.code, run(itor.arg, stdout, stderr))
			requireOutput(t, itor.stdout, stdout.String())
			requireOutput(t, itor.stderr, stderr.String())
		})
	} // for
}

// requireOutput 檢查輸出包含預期的文字; 預期是空字串時, 不可有任何輸出
func requireOutput(t *testing.T, expected, actual string) {
	t.Helper()

	if expected == "" {
		require.Empty(t, actual)
		return
	} // if

	require.Contains(t, actual, expected)
}

func TestParse(t *testing.T) {
	for _, itor := range [][]string{{"--config", "a b/sheeter.yaml", "--tag", "BS"}, {"--tag=BS", "--config=a b/sheeter.yaml"}} {
		option, help, err := parse("build", itor)
		require.NoError(t, err)
		require.False(t, help)
		require.Equal(t, build.Option{Config: "a b/sheeter.yaml", Tag: "BS"}, option)
	} // for

	option, _, err := parse("build", nil)
	require.NoError(t, err)
	require.Equal(t, build.Option{Config: "sheeter.yaml"}, option)
}

// TestAfter 測試後續檢查失敗時, 結束碼一定是 1
func TestAfter(t *testing.T) {
	t.Setenv("SHEETER_TEST_AFTER", "1")
	t.Setenv("GITHUB_ACTIONS", "true")
	self, err := os.Executable()
	require.NoError(t, err)
	root := t.TempDir()
	t.Setenv("GITHUB_WORKSPACE", root)
	require.NoError(t, workbook.Write(filepath.Join(root, "Skill.xlsx"), []workbook.Sheet{{Name: "Skill", Row: [][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, 311, 1}}}}))
	path := filepath.Join(root, "sheeter.yaml")
	call := func(command, argument string) (code int, stdout, stderr string) {
		require.NoError(t, os.WriteFile(path, []byte("source: [.]\ntag: B\ndata: sheetdata\nafter: ['"+self+"', "+argument+"]\n"), 0o600))
		output, failed := &bytes.Buffer{}, &bytes.Buffer{}
		code = run([]string{command, "--config", path}, output, failed)
		return code, output.String(), failed.String()
	}

	code, stdout, stderr := call("build", "ok")
	require.Zero(t, code)
	require.Contains(t, stdout, "檢查技能")
	require.Empty(t, stderr)
	code, stdout, stderr = call("build", "fail")
	require.Equal(t, 1, code)
	require.Contains(t, stdout, "檢查技能\n::error::後續檢查失敗，檔案已經更新（結束碼 3）\n") // 註記必須在行首
	require.Equal(t, "\n✗ 後續檢查失敗，檔案已經更新（結束碼 3）\n", stderr)
	code, _, stderr = call("check", "fail")
	require.Equal(t, 1, code)
	require.Equal(t, "\n✗ 後續檢查失敗（結束碼 3）\n", stderr)
}

// TestGitHubWorkspace 測試註記的路徑以專案根目錄為準, 不是目前目錄
func TestGitHubWorkspace(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_WORKSPACE", root)
	require.NoError(t, os.Mkdir(filepath.Join(root, "game"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "game", "sheeter.yaml"), []byte("source: [none]\ntag: B\ndata: sheetdata\n"), 0o600))
	stdout := &bytes.Buffer{}
	require.Equal(t, 1, run([]string{"build", "--config", filepath.Join(root, "game", "sheeter.yaml")}, stdout, &bytes.Buffer{}))
	require.Equal(t, "::error file=game/none::找不到檔案或目錄，請確認設定檔的「source」\n", stdout.String())
}

func TestWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "Skill.xlsx")
		write := func(id any, after string) {
			require.NoError(t, workbook.Write(path, []workbook.Sheet{{Name: "Skill", Row: [][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, id, 1}}}}))
			require.NoError(t, os.WriteFile(filepath.Join(root, "sheeter.yaml"), []byte("source: [.]\ntag: B\ndata: sheetdata\n"+after), 0o600))
		}
		write(311, "")
		stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
		screen := &screen{stdout: stdout, stderr: stderr}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})

		go func() {
			screen.watch(ctx, build.Option{Config: filepath.Join(root, "sheeter.yaml")})
			close(done)
		}()

		time.Sleep(3 * time.Second)
		synctest.Wait()
		require.Regexp(t, `^Sheeter 監看中，按 Ctrl\+C 結束\n\nSheeter 監看中，按 Ctrl\+C 結束\n\n✓ \d\d:\d\d:\d\d  1 張表格，1 筆資料，更新 2 個檔案（\d\.\d\d 秒）\n`, stdout.String())
		require.Empty(t, stderr.String())
		write("三", "")
		time.Sleep(3 * time.Second)
		synctest.Wait()
		require.Regexp(t, `^✗ \d\d:\d\d:\d\d  1 個錯誤，輸出仍是上一次成功的內容\n\n  Skill.xlsx › Skill › B5   ID\n    「三」不是整數\n$`, stderr.String())
		stderr.Reset()
		write(312, "after: [no-such-program]\n")
		time.Sleep(3 * time.Second)
		synctest.Wait()
		require.Regexp(t, `^\n✗ \d\d:\d\d:\d\d  後續檢查失敗，檔案已經更新（無法執行 no-such-program`, stderr.String())
		cancel()
		<-done
	})
}
