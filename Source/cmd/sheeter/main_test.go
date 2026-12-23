package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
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
