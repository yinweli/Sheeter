package test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/yinweli/Sheeter/v4/Test/workbook"
)

// conflict 容易與產生的程式碼, 語言或標準函式庫衝突的表格名稱
var conflict = []string{
	"Array", "Bool", "BigInteger", "Boolean", "Cmp", "Count", "CultureInfo", "Data", "DateParseHandling", "Dictionary", "Equals", "Error", "Errors",
	"Exception", "Finalize", "Fmt", "Fs", "Func", "Get", "GetHashCode", "GetType", "Global", "IDisposable", "IReadOnlyList", "Int", "Int32",
	"InvalidDataException", "Json", "JsonText", "JsonToken", "Key", "Keys", "Linq", "List", "Maps", "MemberwiseClone", "Namespace",
	"Newtonsoft", "Object", "ReferenceEquals", "Result", "SheeterData", "Slices", "String", "System", "T", "ToString", "Type",
}

// field 容易衝突的欄位名稱
var field = []string{
	"Class", "Compare", "Data", "Equals", "Error", "Exist", "Field", "File", "FileName", "Finalize", "Get", "GetHashCode", "GetType", "Item", "Json",
	"Key", "Keys", "Load", "MemberwiseClone", "Name", "New", "Next", "Object", "Read", "Reader", "ReferenceEquals", "Sheeter", "String", "System",
	"T", "This", "ToString", "Type", "Value", "Get_Item", "Set_Item", "K",
}

// failure 載入失敗的案例, 說明見 Test/Language/failed.yaml
type failure struct {
	Base string `yaml:"base"`
	Case []struct {
		Name     string `yaml:"name"`
		Missing  bool   `yaml:"missing"`
		Content  string `yaml:"content"`
		Old      string `yaml:"old"`
		New      string `yaml:"new"`
		Expected string `yaml:"expected"`
	} `yaml:"case"`
}

// TestLanguage 編譯各語言的程式碼, 並確認讀到相同的內容
//
// 每種語言有一個小程式, 參數是資料的目錄與案例的檔案. 它先輸出所有內容, 接著是 ---, 再逐行輸出每個案例的錯誤.
// 新增語言時, 在 Test/Language/ 加入小程式, 並在這裡加入執行的命令
func TestLanguage(t *testing.T) {
	root := language(t)
	failed := loadFailure(t)
	file := writeFailure(t, root, failed)

	testcase := []struct {
		name    string
		tool    string     // 需要的開發工具
		command [][]string // 依序執行, 最後一個是小程式
	}{
		{"go", "go", [][]string{{"go", "vet", "./..."}, {"go", "run", "."}}},
		{"csharp", "dotnet", [][]string{
			{"dotnet", "build", "Library", "--nologo", "-v", "q"},
			{"dotnet", "build", "Program", "--nologo", "-v", "q", "-o", "Output"},
			{"dotnet", filepath.Join("Output", "Program.dll")},
		}},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			require.NoError(t, ready(t, itor.tool))
			output := ""

			for i, command := range itor.command {
				if i == len(itor.command)-1 {
					command = append(command, filepath.Join(root, "data"), file)
				} // if

				execute := exec.CommandContext(t.Context(), command[0], command[1:]...)
				execute.Dir = filepath.Join(root, itor.name)
				execute.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1",
					"MSBUILDDISABLENODEREUSE=1", "UseSharedCompilation=false") // 不留下背景程式
				stderr := &strings.Builder{}
				execute.Stderr = stderr
				result, err := execute.Output()
				require.NoError(t, err, "%s\n%s%s", strings.Join(command, " "), result, stderr)
				output = string(result)
			} // for

			verify(t, output, failed)
		})
	} // for
}

// TestUnity 在 Unity 以 IL2CPP 與最高的程式碼裁剪打包, 並確認讀到相同的內容
//
// 只在環境變數 UNITY 指定編輯器的執行檔時執行. 環境變數 ADB 指定 adb 的執行檔時, 改為打包 Android 程式並在已啟動的模擬器執行.
// 見 Design/2.1.開發與發布「Unity 驗收」
func TestUnity(t *testing.T) {
	unity, adb := os.Getenv("UNITY"), os.Getenv("ADB")

	if unity == "" {
		t.Skip("沒有以環境變數 UNITY 指定編輯器的執行檔")
	} // if

	root := language(t)
	failed := loadFailure(t)
	project := filepath.Join(root, "unity")
	resource := filepath.Join(project, "Assets", "Resources")
	install(t, filepath.Join("Language", "unity"), project)
	require.NoError(t, os.CopyFS(filepath.Join(project, "Assets", "Sheet"), os.DirFS(filepath.Join(root, "csharp", "Sheet"))))
	require.NoError(t, os.CopyFS(filepath.Join(resource, "SheetData"), os.DirFS(filepath.Join(root, "data"))))
	require.NoError(t, os.Rename(writeFailure(t, root, failed), filepath.Join(resource, "failed.json")))
	require.NoError(t, os.Rename(filepath.Join(root, "csharp", "Program", "Dump.cs"), filepath.Join(project, "Assets", "Dump.cs")))
	target, method := "Win64", "Builder.Windows"

	if adb != "" {
		target, method = "Android", "Builder.Android"
	} // if

	log := filepath.Join(root, "unity.log")

	if err := exec.CommandContext(t.Context(), unity, "-batchmode", "-nographics", "-quit", "-projectPath", project, "-buildTarget", target, "-executeMethod", method, "-logFile", log).Run(); err != nil {
		data, _ := os.ReadFile(log)
		require.NoError(t, err, string(data[max(0, len(data)-8000):]))
	} // if

	output := ""

	if adb == "" {
		output = runWindows(t, filepath.Join(project, "Output", "Game.exe"))
	} else {
		output = runAndroid(t, adb, filepath.Join(project, "Output", "Game.apk"))
	} // if

	output, ok := strings.CutSuffix(output, "完成\n")
	require.True(t, ok, output)
	verify(t, output, failed)
}

// runWindows 執行 Unity 打包的 Windows 程式, 回傳它的輸出
func runWindows(t *testing.T, path string) string {
	t.Helper()
	result := filepath.Join(t.TempDir(), "result.txt")
	failed := exec.CommandContext(t.Context(), path, "-batchmode", "-nographics", "-result", result).Run()
	data, err := os.ReadFile(result)
	require.NoError(t, err, "%v", failed)
	return string(data)
}

// runAndroid 在已啟動的模擬器執行 Unity 打包的 Android 程式, 回傳它的輸出
func runAndroid(t *testing.T, adb, path string) string {
	t.Helper()
	const result = "/sdcard/Android/data/com.sheeter.test/files/result.txt"
	execute := func(argument ...string) (output string, err error) {
		data, err := exec.CommandContext(t.Context(), adb, argument...).Output()
		return string(data), err
	}
	output, err := execute("install", "-r", path)
	require.NoError(t, err, output)
	output, err = execute("shell", "rm -f "+result+"; monkey -p com.sheeter.test -c android.intent.category.LAUNCHER 1")
	require.NoError(t, err, output)

	for range 120 {
		if output, err = execute("exec-out", "cat", result); err == nil && output != "" {
			return output
		} // if

		time.Sleep(time.Second)
	} // for

	output, _ = execute("logcat", "-d", "-s", "Unity", "AndroidRuntime", "CRASH")
	require.Fail(t, "程式沒有輸出結果", output)
	return ""
}

// language 產生測試的表格並輸出, 回傳所在的目錄
func language(t *testing.T) string {
	t.Helper()
	path, err := program()
	require.NoError(t, err)
	root := t.TempDir()
	install(t, filepath.Join("Language", "input"), root)

	for _, itor := range conflict {
		require.NoError(t, workbook.Write(filepath.Join(root, "gamedata", itor+".xlsx"), []workbook.Sheet{conflictSheet(itor)}))
	} // for

	code, stdout, stderr := run(t, path, root, testcase{Command: []string{"build"}})
	require.Equal(t, 0, code, stdout+stderr)
	install(t, filepath.Join("Language", "go"), filepath.Join(root, "go"))
	install(t, filepath.Join("Language", "csharp"), filepath.Join(root, "csharp"))
	return root
}

// verify 比對小程式的輸出
func verify(t *testing.T, output string, failed failure) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("Language", "expect.txt"))
	require.NoError(t, err)
	actual, message, ok := strings.Cut(output, "---\n")
	require.True(t, ok, output)
	require.Equal(t, bits(t, string(data)), actual)
	line := strings.Split(strings.TrimSuffix(message, "\n"), "\n")
	require.Len(t, line, len(failed.Case)+1)
	require.Equal(t, "正確的內容\t接受", line[0])

	for i, itor := range failed.Case {
		name, reason, _ := strings.Cut(line[i+1], "\t")
		require.Equal(t, itor.Name, name)
		require.True(t, strings.HasPrefix(reason, "拒絕 "), "%s: %s", name, reason)
		require.Contains(t, reason, "sample.json", name)
		require.Contains(t, reason, itor.Expected, name)
	} // for
}

// ready 確認有開發工具; 自己的電腦沒有時略過, CI 只在 Linux 執行, 而且不可略過
func ready(t *testing.T, tool string) error {
	t.Helper()
	ci := os.Getenv("CI") != ""

	if ci && runtime.GOOS != "linux" {
		t.Skip("產生的內容在各平台都相同, CI 只在 Linux 執行")
	} // if

	_, err := exec.LookPath(tool)

	if err != nil && ci == false {
		t.Skipf("沒有安裝 %s, 略過這個語言", tool)
	} // if

	return err
}

// conflictSheet 產生名稱容易衝突的表格; C# 的欄位不可與表格同名
func conflictSheet(name string) workbook.Sheet {
	row := [][]any{{nil, "B"}, {nil, "string"}, {nil, "ID"}, {nil, "</summary> */ \"\\"}}

	for i, itor := range field {
		if itor == name {
			continue
		} // if

		row[0] = append(row[0], "B")
		row[1] = append(row[1], []any{"string", "int", "long[]", "string[]", "bool"}[i%5])
		row[2] = append(row[2], itor)
	} // for

	return workbook.Sheet{Name: name, Row: append(row, []any{nil, "a"})}
}

// number 預期結果中的浮點數, 例如 float(0.1)
var number = regexp.MustCompile(`(float|double)\(([^)]+)\)`)

// bits 把預期結果的浮點數轉成二進位的內容
func bits(t *testing.T, text string) string {
	t.Helper()
	return number.ReplaceAllStringFunc(text, func(itor string) string {
		part := number.FindStringSubmatch(itor)

		if part[1] == "float" {
			value, err := strconv.ParseFloat(part[2], 32)
			require.NoError(t, err)
			return fmt.Sprintf("%08X", math.Float32bits(float32(value)))
		} // if

		value, err := strconv.ParseFloat(part[2], 64)
		require.NoError(t, err)
		return fmt.Sprintf("%016X", math.Float64bits(value))
	})
}

// loadFailure 讀取載入失敗的案例
func loadFailure(t *testing.T) failure {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("Language", "failed.yaml"))
	require.NoError(t, err)
	result := failure{}
	decoder := yaml.NewDecoder(strings.NewReader(string(data)))
	decoder.KnownFields(true)
	require.NoError(t, decoder.Decode(&result))
	return result
}

// writeFailure 把案例寫成小程式讀取的檔案, 第一項是正確的內容
func writeFailure(t *testing.T, root string, failed failure) string {
	t.Helper()
	type item struct {
		Name    string
		Content *string
	}
	list := []item{{"正確的內容", &failed.Base}}

	for _, itor := range failed.Case {
		content := itor.Content

		if itor.Old != "" {
			require.Equal(t, 1, strings.Count(failed.Base, itor.Old), itor.Name)
			content = strings.Replace(failed.Base, itor.Old, itor.New, 1)
		} // if

		if itor.Missing {
			list = append(list, item{itor.Name, nil})
		} else {
			list = append(list, item{itor.Name, &content})
		} // if
	} // for

	data, err := json.Marshal(list)
	require.NoError(t, err)
	path := filepath.Join(root, "failed.json")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}
