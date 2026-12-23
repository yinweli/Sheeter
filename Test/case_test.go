// Package test 執行整個程式的測試
package test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

// testcase 案例; 說明見 Design/2.1.開發與發布「測試案例」
//
//	input/    執行前的檔案; 表格放在 gamedata/, <檔名>.xlsx.yaml 會轉成 Excel 檔案
//	expect/   執行後除了表格與設定檔以外的所有檔案; 沒有這個目錄時, 所有檔案都不可改變
type testcase struct {
	Rule    string            `yaml:"rule"`    // 對應的規格, 例如 1.0.表格規則#型別
	Command []string          `yaml:"command"` // 命令與旗標, 省略時是 build
	Env     map[string]string `yaml:"env"`     // 環境變數
	Exit    int               `yaml:"exit"`    // 結束碼
	Stdout  *string           `yaml:"stdout"`  // 標準輸出, 省略時不比對
	Stderr  *string           `yaml:"stderr"`  // 標準錯誤, 省略時必須是空的
}

var elapsed = regexp.MustCompile(`（\d+\.\d\d 秒）`)

func TestMain(m *testing.M) {
	code := m.Run()

	if directory, err := program(); err == nil {
		_ = os.RemoveAll(filepath.Dir(directory))
	} // if

	os.Exit(code)
}

// program 編譯 Sheeter, 所有測試共用一個執行檔
var program = sync.OnceValues(func() (path string, err error) {
	// 走訪程式碼, 讓 go test 知道結果與它有關, 程式改變時不使用快取的結果
	if err = filepath.WalkDir(filepath.Join("..", "Source"), func(path string, _ fs.DirEntry, err error) error {
		if err == nil {
			_, err = os.Stat(path)
		} // if

		return err
	}); err != nil {
		return "", err
	} // if

	directory, err := os.MkdirTemp("", "sheeter")

	if err != nil {
		return "", err
	} // if

	path = filepath.Join(directory, "sheeter")

	if runtime.GOOS == "windows" {
		path += ".exe"
	} // if

	if output, err := exec.Command("go", "build", "-o", path, "../Source/cmd/sheeter").CombinedOutput(); err != nil {
		return "", errors.New(string(output))
	} // if

	return path, nil
})

func TestCase(t *testing.T) {
	path, err := program()
	require.NoError(t, err)
	entry, err := os.ReadDir("Case")
	require.NoError(t, err)

	for _, itor := range entry {
		t.Run(itor.Name(), func(t *testing.T) {
			t.Parallel()
			source := filepath.Join("Case", itor.Name())
			item := load(t, source)
			root := filepath.Join(t.TempDir(), "我的 遊戲") // 路徑一律包含空格與中文
			install(t, filepath.Join(source, "input"), root)
			before, directory := read(t, root), folder(t, root)

			if len(item.Command) == 0 {
				item.Command = []string{"build"}
			} // if

			code, stdout, stderr := run(t, path, root, item)
			require.Equal(t, item.Exit, code, "%s%s", stdout, stderr)

			if item.Stdout != nil {
				require.Equal(t, *item.Stdout, elapsed.ReplaceAllString(stdout, "（0.00 秒）"))
			} // if

			if item.Stderr == nil {
				require.Empty(t, stderr)
			} else {
				require.Equal(t, *item.Stderr, stderr)
			} // if

			expect := filepath.Join(source, "expect")

			if _, err := os.Stat(expect); err != nil {
				require.Equal(t, before, read(t, root))
				require.Equal(t, directory, folder(t, root))
				return
			} // if

			actual := read(t, root)

			for k, v := range before { // 表格與設定檔不可改變, 也不列入輸出
				if strings.Contains(k, "gamedata/") || strings.HasSuffix(k, "sheeter.yaml") {
					require.Equal(t, v, actual[k])
					delete(actual, k)
				} // if
			} // for

			require.Equal(t, read(t, expect), actual)
		})
	} // for
}

// TestCaseRule 確認每個案例對應的規格標題存在, 而且沒有重複的案例
func TestCaseRule(t *testing.T) {
	entry, err := os.ReadDir("Case")
	require.NoError(t, err)
	exist := map[string]string{}

	for _, itor := range entry {
		source := filepath.Join("Case", itor.Name())
		item := load(t, source)
		file, title, ok := strings.Cut(item.Rule, "#")
		require.True(t, ok, "%s 沒有註明規格", itor.Name())
		data, err := os.ReadFile(filepath.Join("..", "Design", file+".md"))
		require.NoError(t, err, itor.Name())
		require.Regexp(t, `(?m)^#+ `+regexp.QuoteMeta(title)+`\r?$`, string(data), itor.Name())
		key, err := yaml.Marshal([]any{item.Command, item.Env, read(t, filepath.Join(source, "input"))})
		require.NoError(t, err)
		require.Empty(t, exist[string(key)], "%s 與其他案例相同", itor.Name())
		exist[string(key)] = itor.Name()
	} // for
}

// load 讀取案例
func load(t *testing.T, source string) testcase {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(source, "case.yaml"))
	require.NoError(t, err)
	result := testcase{}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	require.NoError(t, decoder.Decode(&result), source)
	return result
}

// run 執行 Sheeter
func run(t *testing.T, path, directory string, item testcase) (code int, stdout, stderr string) {
	t.Helper()
	output, failed := &bytes.Buffer{}, &bytes.Buffer{}
	command := exec.CommandContext(t.Context(), path, item.Command...)
	command.Dir, command.Stdout, command.Stderr = directory, output, failed
	command.Env = append(os.Environ(), "GITHUB_ACTIONS=", "GITHUB_WORKSPACE=")

	for k, v := range item.Env {
		command.Env = append(command.Env, k+"="+v)
	} // for

	err := command.Run()
	var exit *exec.ExitError

	if err != nil && errors.As(err, &exit) == false {
		require.NoError(t, err)
	} // if

	return command.ProcessState.ExitCode(), output.String(), failed.String()
}

// install 複製案例的檔案, 並把文字格式的表格轉成 Excel 檔案
func install(t *testing.T, source, target string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(target, 0o750))

	if _, err := os.Stat(source); err != nil { // 沒有 input/ 時是空的目錄
		return
	} // if

	for k, v := range read(t, source) {
		path := filepath.Join(target, filepath.FromSlash(k))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))

		if strings.HasSuffix(k, ".xlsx.yaml") == false {
			require.NoError(t, os.WriteFile(path, []byte(v), 0o600))
			continue
		} // if

		sheet := []workbook.Sheet{}
		decoder := yaml.NewDecoder(strings.NewReader(v))
		decoder.KnownFields(true)
		require.NoError(t, decoder.Decode(&sheet), k)
		require.NoError(t, workbook.Write(strings.TrimSuffix(path, ".yaml"), sheet), k)
	} // for
}

// read 讀取目錄的所有檔案, 以相對路徑為索引
func read(t *testing.T, root string) map[string]string {
	t.Helper()
	result := map[string]string{}

	if _, err := os.Stat(root); errors.Is(err, fs.ErrNotExist) {
		return result
	} // if

	require.NoError(t, fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		} // if

		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		result[path] = string(data)
		return err
	}))
	return result
}

// folder 列出所有的子目錄
func folder(t *testing.T, root string) []string {
	t.Helper()
	result := []string{}
	require.NoError(t, fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			result = append(result, path)
		} // if

		return err
	}))
	return result
}
