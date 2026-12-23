package build

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/config"
)

// TestMain 設定環境變數時, 執行檔扮演遊戲專案的檢查程式
func TestMain(m *testing.M) {
	if os.Getenv("SHEETER_TEST_AFTER") == "" {
		os.Exit(m.Run())
	} // if

	directory, _ := os.Getwd()
	input, _ := io.ReadAll(os.Stdin)
	fmt.Printf("%s %q %q\n", filepath.Base(directory), os.Args[1:], input)
	fmt.Fprintln(os.Stderr, "檢查的錯誤")

	if os.Args[len(os.Args)-1] == "fail" {
		os.Exit(3)
	} // if
}

func TestAfter(t *testing.T) {
	t.Setenv("SHEETER_TEST_AFTER", "1")
	self, err := os.Executable()
	require.NoError(t, err)
	directory := filepath.Join(t.TempDir(), "game")
	require.NoError(t, os.MkdirAll(directory, 0o750))
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	require.NoError(t, After(t.Context(), &config.Config{Directory: directory}, stdout, stderr))
	require.Empty(t, stdout.String())
	require.NoError(t, After(t.Context(), &config.Config{Directory: directory, After: []string{self, "a b", "*", "$HOME|", ""}}, stdout, stderr))
	require.Equal(t, `game ["a b" "*" "$HOME|" ""] ""`+"\n", stdout.String())
	require.Equal(t, "檢查的錯誤\n", stderr.String())
	require.EqualError(t, After(t.Context(), &config.Config{Directory: directory, After: []string{self, "fail"}}, stdout, stderr), "結束碼 3")
	require.ErrorContains(t, After(t.Context(), &config.Config{Directory: directory, After: []string{"no-such-program"}}, stdout, stderr), "無法執行 no-such-program")

	// 包含路徑時以設定檔所在的目錄為準
	data, err := os.ReadFile(self)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(directory, "tool.exe"), data, 0o700))
	stdout.Reset()
	require.NoError(t, After(t.Context(), &config.Config{Directory: directory, After: []string{`.\tool.exe`}}, stdout, stderr))
	require.Contains(t, stdout.String(), "game")
}

// TestAfterPath 測試只寫名稱時從 PATH 尋找, 不使用目前目錄中同名的程式
func TestAfterPath(t *testing.T) {
	t.Setenv("SHEETER_TEST_AFTER", "1")
	t.Setenv("NoDefaultCurrentDirectoryInExePath", "")
	require.NoError(t, os.Unsetenv("NoDefaultCurrentDirectoryInExePath")) // 有設定時 Windows 不會先找目前目錄
	self, err := os.Executable()
	require.NoError(t, err)
	data, err := os.ReadFile(self)
	require.NoError(t, err)
	tool, current := t.TempDir(), t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tool, "sheettool.exe"), data, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(current, "sheettool.exe"), []byte("不能執行"), 0o700))
	t.Chdir(current)
	t.Setenv("PATH", tool)
	stdout := &bytes.Buffer{}
	require.NoError(t, After(t.Context(), &config.Config{Directory: current, After: []string{"sheettool.exe", "ok"}}, stdout, stdout))
	require.Contains(t, stdout.String(), "ok")
}

// TestAfterScript 測試不執行批次檔, 因為 Windows 會交給命令列直譯器, 參數中的符號有特殊意義
func TestAfterScript(t *testing.T) {
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "check.cmd"), []byte("@exit /b 0\r\n"), 0o600)) // 沒有執行權限時, 各平台的訊息也要相同
	err := After(t.Context(), &config.Config{Directory: directory, After: []string{"./check.cmd", "HP>0"}}, io.Discard, io.Discard)
	require.EqualError(t, err, "不支援 .bat 與 .cmd，請直接指定要執行的程式")
	require.NoFileExists(t, filepath.Join(directory, "0"))
}
