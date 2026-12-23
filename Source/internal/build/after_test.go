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
	require.NoError(t, After(&config.Config{Directory: directory}, stdout, stderr))
	require.Empty(t, stdout.String())
	require.NoError(t, After(&config.Config{Directory: directory, After: []string{self, "a b", "*", "$HOME|", ""}}, stdout, stderr))
	require.Equal(t, `game ["a b" "*" "$HOME|" ""] ""`+"\n", stdout.String())
	require.Equal(t, "檢查的錯誤\n", stderr.String())
	require.EqualError(t, After(&config.Config{Directory: directory, After: []string{self, "fail"}}, stdout, stderr), "結束碼 3")
	require.ErrorContains(t, After(&config.Config{Directory: directory, After: []string{"no-such-program"}}, stdout, stderr), "無法執行 no-such-program")

	// 包含路徑時以設定檔所在的目錄為準
	data, err := os.ReadFile(self)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(directory, "tool.exe"), data, 0o700))
	stdout.Reset()
	require.NoError(t, After(&config.Config{Directory: directory, After: []string{`.\tool.exe`}}, stdout, stderr))
	require.Contains(t, stdout.String(), "game")
}
