package watch

import (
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

const setting = "source: [gamedata]\ntag: B\ndata: sheetdata\n"

func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()
		require.Len(t, item.result, 1) // 啟動時執行一次
		require.Empty(t, item.last().Issue)
		time.Sleep(time.Minute)
		require.Len(t, item.result, 1) // 沒有變動時不重複執行

		item.book("Skill", 312) // 修改
		item.wait()
		require.Len(t, item.result, 2)
		require.Contains(t, item.data("skill.json"), "312")

		item.book("Card", 101) // 新增
		item.wait()
		require.Len(t, item.result, 3)
		require.Equal(t, 2, item.last().Table)

		require.NoError(t, os.Remove(filepath.Join(item.root, "gamedata", "Card.xlsx"))) // 刪除
		item.wait()
		require.Len(t, item.result, 4)
		require.NoFileExists(t, filepath.Join(item.root, "sheetdata", "card.json"))
	})
}

// TestRunStable 測試連續寫入時, 停止變動後才執行一次
func TestRunStable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()

		for i := range 5 {
			item.book("Skill", 312+i)
			time.Sleep(interval)
		} // for

		require.Len(t, item.result, 1)
		item.wait()
		require.Len(t, item.result, 2)
		require.Contains(t, item.data("skill.json"), "316")
	})
}

func TestRunIssue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()
		item.book("Skill", "三")
		item.wait()
		require.Len(t, item.last().Issue, 1)
		require.Contains(t, item.data("skill.json"), "311") // 輸出仍是上一次成功的內容
		item.book("Skill", 313)
		item.wait()
		require.Empty(t, item.last().Issue)
		require.Contains(t, item.data("skill.json"), "313")
	})
}

func TestRunConfig(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, "tag: B")
		item.book("Skill", 311)
		item.wait()
		require.Len(t, item.result, 1)
		require.Nil(t, item.last().Config)
		item.config(setting)
		item.wait()
		require.Len(t, item.result, 2)
		require.Empty(t, item.last().Issue)
		item.config(setting + "code: sheet\n")
		item.wait()
		require.Len(t, item.result, 3)
		require.FileExists(t, filepath.Join(item.root, "sheet", "skill.go"))
		require.NoError(t, os.Remove(filepath.Join(item.root, "sheeter.yaml")))
		item.wait()
		require.Contains(t, item.last().Issue[0].Message, "找不到設定檔")
	})
}

func TestRunUnreadable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()
		path := filepath.Join(item.root, "gamedata", "Skill.xlsx")
		require.NoError(t, os.WriteFile(path, []byte("寫到一半"), 0o600))
		time.Sleep(retry - time.Second)
		synctest.Wait()
		require.Len(t, item.result, 1) // 重試期間不顯示錯誤
		item.book("Skill", 312)
		item.wait()
		require.Len(t, item.result, 2)
		require.Empty(t, item.last().Issue)

		// 檔案被占用後恢復時, 大小與修改時間不一定改變
		item.book("Skill", 313)
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, make([]byte, len(data)), 0o600))
		require.NoError(t, os.Chtimes(path, item.stamp, item.stamp))
		time.Sleep(retry + 5*interval)
		synctest.Wait()
		require.Len(t, item.result, 3)
		require.True(t, item.last().Unreadable)
		time.Sleep(time.Minute)
		require.Len(t, item.result, 3) // 只顯示一次
		require.NoError(t, os.WriteFile(path, data, 0o600))
		require.NoError(t, os.Chtimes(path, item.stamp, item.stamp))
		time.Sleep(2 * retry)
		synctest.Wait()
		require.Len(t, item.result, 4)
		require.Empty(t, item.last().Issue)
		require.Contains(t, item.data("skill.json"), "313")
	})
}

// game 監看中的遊戲專案
type game struct {
	t      *testing.T
	root   string
	result []build.Result
	stamp  time.Time
}

// start 建立遊戲專案並開始監看
func start(t *testing.T, setting string) *game {
	t.Helper()
	item := &game{t: t, root: t.TempDir(), stamp: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	require.NoError(t, os.Mkdir(filepath.Join(item.root, "gamedata"), 0o750))
	item.config(setting)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})

	go func() {
		time.Sleep(time.Millisecond) // 讓測試先放好檔案
		Run(ctx, build.Option{Config: filepath.Join(item.root, "sheeter.yaml")}, func(result build.Result) { item.result = append(item.result, result) })
		close(done)
	}()

	t.Cleanup(func() {
		cancel()
		<-done // 取消後必須結束
	})
	return item
}

// wait 等到變動處理完成
func (this *game) wait() {
	time.Sleep(4 * interval)
	synctest.Wait()
}

func (this *game) last() build.Result {
	return this.result[len(this.result)-1]
}

func (this *game) data(name string) string {
	data, err := os.ReadFile(filepath.Join(this.root, "sheetdata", name))
	require.NoError(this.t, err)
	return string(data)
}

func (this *game) config(data string) {
	path := filepath.Join(this.root, "sheeter.yaml")
	require.NoError(this.t, os.WriteFile(path, []byte(data), 0o600))
	this.touch(path)
}

// book 寫入只有一筆資料的表格
func (this *game) book(name string, id any) {
	path := filepath.Join(this.root, "gamedata", name+".xlsx")
	require.NoError(this.t, workbook.Write(path, []workbook.Sheet{{Name: name, Row: [][]any{{nil, nil, "B"}, {nil, "int", "int"}, {nil, "ID", "Cost"}, {nil}, {nil, id, 1}}}}))
	this.touch(path)
}

// touch 設定修改時間, 讓每次寫入都不同
func (this *game) touch(path string) {
	this.stamp = this.stamp.Add(time.Second)
	require.NoError(this.t, os.Chtimes(path, this.stamp, this.stamp))
}
