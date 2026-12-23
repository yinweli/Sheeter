package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
)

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
