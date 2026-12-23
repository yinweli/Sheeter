package output

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/yinweli/Sheeter/v4/Source/internal/render"
)

func TestApply(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "a b", "資料")
	change, err := Prepare(directory, file("skill.json", "1\n", "card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, directory, change.Directory)
	require.Equal(t, []string{".sheeter", "card.json", "skill.json"}, change.Write)
	require.Empty(t, change.Delete)
	require.False(t, change.Empty())
	require.NoDirExists(t, directory) // 準備時不寫入任何內容
	require.NoError(t, change.Apply())
	require.Equal(t, map[string]string{".sheeter": "card.json\nskill.json\n", "card.json": "1\n", "skill.json": "1\n"}, disk(t, directory))

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(directory, "card.json"))
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o644), info.Mode().Perm())
	} // if

	// 只寫入有變的檔案
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	require.NoError(t, os.Chtimes(filepath.Join(directory, "card.json"), past, past))
	change, err = Prepare(directory, file("skill.json", "2\n", "card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, []string{"skill.json"}, change.Write)
	require.NoError(t, change.Apply())
	info, err := os.Stat(filepath.Join(directory, "card.json"))
	require.NoError(t, err)
	require.True(t, past.Equal(info.ModTime()))
	require.Equal(t, "2\n", disk(t, directory)["skill.json"])

	// 沒有改變
	change, err = Prepare(directory, file("skill.json", "2\n", "card.json", "1\n"))
	require.NoError(t, err)
	require.True(t, change.Empty())
	require.NoError(t, change.Apply())
}

func TestApplyDelete(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "card.json\r\ngone.json\r\nskill.json\r\n", "card.json": "1\n", "skill.json": "1\n", "note.json": "企劃的檔案"})
	change, err := Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, []string{".sheeter"}, change.Write)
	require.Equal(t, []string{"skill.json"}, change.Delete)
	require.NoError(t, change.Apply())
	require.Equal(t, map[string]string{".sheeter": "card.json\n", "card.json": "1\n", "note.json": "企劃的檔案"}, disk(t, directory))
}

func TestApplyRename(t *testing.T) {
	for _, itor := range []string{"cardData.json", "carddata.json"} { // 清單與磁碟的大小寫可能不同
		directory := write(t, map[string]string{".sheeter": itor + "\n", "carddata.json": "1\n"})
		change, err := Compare(directory, file("cardData.json", "1\n"))
		require.NoError(t, err)
		require.False(t, change.Empty())
		change, err = Prepare(directory, file("cardData.json", "1\n"))
		require.NoError(t, err)
		require.Contains(t, change.Write, "cardData.json")
		require.Equal(t, []string{"carddata.json"}, change.Delete)
		require.NoError(t, change.Apply())
		require.Equal(t, map[string]string{".sheeter": "cardData.json\n", "cardData.json": "1\n"}, disk(t, directory))
	} // for
}

func TestPrepareFailed(t *testing.T) {
	testcase := []struct {
		name     string
		disk     map[string]string
		expected string
	}{
		{"不是 Sheeter 產生的檔案", map[string]string{"card.json": "2\n"}, "card.json 已經存在，而且不是 Sheeter 產生的，請先移走"},
		{"只有大小寫不同的檔案", map[string]string{"Card.json": "1\n"}, "Card.json 已經存在，而且不是 Sheeter 產生的，請先移走"},
		{"清單包含路徑", map[string]string{".sheeter": "../note.json\nold.json\n", "old.json": "1\n"}, ".sheeter 只能包含檔名，但是有「../note.json」"},
		{"清單包含反斜線", map[string]string{".sheeter": "a\\note.json\n"}, ".sheeter 只能包含檔名，但是有「a\\note.json」"},
		{"清單包含磁碟代號", map[string]string{".sheeter": "a:b.json\n"}, ".sheeter 只能包含檔名，但是有「a:b.json」"},
		{"清單包含上層目錄", map[string]string{".sheeter": "..\n"}, ".sheeter 只能包含檔名，但是有「..」"},
	}

	for _, itor := range testcase {
		t.Run(itor.name, func(t *testing.T) {
			directory := write(t, itor.disk)
			_, err := Prepare(directory, file("card.json", "1\n"))
			require.EqualError(t, err, itor.expected)
			_, err = Compare(directory, file("card.json", "1\n"))
			require.EqualError(t, err, itor.expected)
			require.Equal(t, itor.disk, disk(t, directory))
		})
	} // for

	// 內容相同時接管
	directory := write(t, map[string]string{"card.json": "1\n"})
	change, err := Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, []string{".sheeter"}, change.Write)

	// 輸出目錄是檔案
	path := filepath.Join(write(t, map[string]string{"data": ""}), "data")
	_, err = Prepare(path, file("card.json", "1\n"))
	require.ErrorContains(t, err, "無法讀取輸出目錄")
}

func TestCompare(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "card.json\r\n", "card.json": "1\r\n2\r\n"})
	change, err := Compare(directory, file("card.json", "1\n2\n"))
	require.NoError(t, err)
	require.True(t, change.Empty())
	change, err = Prepare(directory, file("card.json", "1\n2\n"))
	require.NoError(t, err)
	require.Equal(t, []string{".sheeter", "card.json"}, change.Write)
	change, err = Compare(filepath.Join(directory, "none"), file("card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, []string{".sheeter", "card.json"}, change.Write)
}

func TestApplyFailed(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "card.json\n"})
	change, err := Prepare(directory, file("card.json", "1\n", "skill.json", "1\n"))
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Join(directory, "card.json", "a"), 0o750)) // 準備之後才被佔用
	require.ErrorContains(t, change.Apply(), "無法寫入 card.json")
	entry, err := os.ReadDir(directory)
	require.NoError(t, err)

	for _, itor := range entry {
		require.NotContains(t, itor.Name(), ".tmp") // 不留下暫存檔
	} // for

	_, err = Prepare(directory, file("card.json", "1\n"))
	require.ErrorContains(t, err, "card.json")
}

// TestApplyTogether 測試 watch 執行時, 另一個終端機也執行 build
func TestApplyTogether(t *testing.T) {
	directory := t.TempDir()
	group := sync.WaitGroup{}
	text := []string{}

	for i := range 20 {
		text = append(text, fmt.Sprintf("table%d.json", i), "內容\n")
	} // for

	for range 4 {
		group.Go(func() {
			for range 5 {
				change, err := Prepare(directory, file(text...))

				if err == nil {
					err = change.Apply()
				} // if

				if err != nil {
					t.Error(err)
				} // if
			} // for
		})
	} // for

	group.Wait()
	require.Len(t, disk(t, directory), 21)
}

// file 產生檔案, 依序是檔名與內容
func file(text ...string) []render.File {
	result := []render.File{}

	for i := 0; i < len(text); i += 2 {
		result = append(result, render.File{Name: text[i], Content: []byte(text[i+1])})
	} // for

	return result
}

func write(t *testing.T, data map[string]string) string {
	t.Helper()
	directory := t.TempDir()

	for k, v := range data {
		require.NoError(t, os.WriteFile(filepath.Join(directory, k), []byte(v), 0o600))
	} // for

	return directory
}

func disk(t *testing.T, directory string) map[string]string {
	t.Helper()
	entry, err := os.ReadDir(directory)
	require.NoError(t, err)
	result := map[string]string{}

	for _, itor := range entry {
		data, err := os.ReadFile(filepath.Join(directory, itor.Name()))
		require.NoError(t, err)
		result[itor.Name()] = string(data)
	} // for

	return result
}

// TestApplyResume 測試寫到一半失敗後, 不會把自己產生的檔案當成別人的
func TestApplyResume(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "gone.json\nskill.json\n", "skill.json": "1\n"})
	change, err := Prepare(directory, file("card.json", "1\n", "skill.json", "2\n"))
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(directory, "skill.json")))
	require.NoError(t, os.MkdirAll(filepath.Join(directory, "skill.json", "a"), 0o750)) // 讓第二個檔案寫入失敗
	require.ErrorContains(t, change.Apply(), "無法寫入 skill.json")
	require.FileExists(t, filepath.Join(directory, "card.json"))
	data, err := os.ReadFile(filepath.Join(directory, ".sheeter"))
	require.NoError(t, err)
	require.Equal(t, "card.json\ngone.json\nskill.json\n", string(data)) // 記得舊的與新的檔名
	require.NoError(t, os.RemoveAll(filepath.Join(directory, "skill.json")))
	change, err = Prepare(directory, file("card.json", "3\n", "skill.json", "2\n"))
	require.NoError(t, err)
	require.NoError(t, change.Apply())
	require.Equal(t, map[string]string{".sheeter": "card.json\nskill.json\n", "card.json": "3\n", "skill.json": "2\n"}, disk(t, directory))
}

func TestPrepareForeign(t *testing.T) {
	// 一次回報所有不是 Sheeter 產生的檔案
	directory := write(t, map[string]string{"card.json": "2\n", "skill.json": "2\n"})
	_, err := Prepare(directory, file("skill.json", "1\n", "card.json", "1\n"))
	require.EqualError(t, err, "card.json 已經存在，而且不是 Sheeter 產生的，請先移走\nskill.json 已經存在，而且不是 Sheeter 產生的，請先移走")

	// 只有換行不同時, 是 Git 轉換過的檔案
	directory = write(t, map[string]string{"card.json": "1\r\n"})
	change, err := Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)
	require.Equal(t, []string{".sheeter", "card.json"}, change.Write)

	// 清單有 BOM
	directory = write(t, map[string]string{".sheeter": "\uFEFFcard.json\n", "card.json": "2\n"})
	_, err = Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)

	// Sheeter 不會產生目錄, 所以清單中的目錄不是它產生的
	directory = write(t, map[string]string{".sheeter": "old.json\n"})
	require.NoError(t, os.Mkdir(filepath.Join(directory, "old.json"), 0o750))
	change, err = Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)
	require.Empty(t, change.Delete)
}

// TestPrepareSensitive 測試檔名分大小寫的平台, 不刪除別人只有大小寫不同的檔案
func TestPrepareSensitive(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "card.json\n", "card.json": "1\n", "Card.json": "企劃的檔案"})

	if len(disk(t, directory)) < 3 {
		t.Skip("這個平台的檔名不分大小寫")
	} // if

	change, err := Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)
	require.True(t, change.Empty())
}

// TestPrepareManifestCase 測試清單與磁碟只有大小寫不同; 檔名分大小寫的平台視為別人的檔案
func TestPrepareManifestCase(t *testing.T) {
	directory := write(t, map[string]string{".sheeter": "Old.json\n", "old.json": "1\n"})
	change, err := Prepare(directory, file("card.json", "1\n"))
	require.NoError(t, err)

	if _, err = os.Stat(filepath.Join(directory, "OLD.JSON")); err == nil {
		require.Equal(t, []string{"old.json"}, change.Delete)
	} else {
		require.Empty(t, change.Delete)
	} // if
}
