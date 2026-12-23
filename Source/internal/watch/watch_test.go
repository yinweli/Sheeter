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

// TestRunBlocked 測試輸出有問題時立刻顯示, 使用者排除後自動恢復, 不需要再存檔一次
func TestRunBlocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		path := filepath.Join(item.root, "sheetdata", "skill.json")
		require.NoError(t, os.Mkdir(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte("別人的檔案"), 0o600))
		item.wait()
		require.Len(t, item.result, 1)
		require.Contains(t, item.last().Issue[0].Message, "請先移走")
		time.Sleep(time.Minute)
		require.Len(t, item.result, 1) // 重試的結果相同時不重複顯示
		require.NoError(t, os.Remove(path))
		time.Sleep(retry + interval)
		synctest.Wait()
		require.Len(t, item.result, 2)
		require.Empty(t, item.last().Issue)
		require.Contains(t, item.data("skill.json"), "311")
	})
}

// TestRunDuring 測試建置與顯示期間的存檔不會漏掉, 而且停止變動後才處理
func TestRunDuring(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		saved := time.Time{}
		item.during = func() {
			if len(item.result) == 1 {
				time.Sleep(10*interval - time.Millisecond) // 後續檢查執行很久, 快結束時才存檔
				item.book("Skill", 312)
				saved = time.Now()
			} else {
				require.GreaterOrEqual(t, time.Since(saved), interval)
			} // if
		}
		time.Sleep(20 * interval)
		synctest.Wait()
		require.Len(t, item.result, 2)
		require.Contains(t, item.data("skill.json"), "312")
	})
}

// TestRunBusy 測試存檔後檔案短暫被占用, 恢復後會顯示結果
func TestRunBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()
		path := filepath.Join(item.root, "gamedata", "Skill.xlsx")
		item.book("Skill", 312)
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, make([]byte, len(data)), 0o600)) // 大小與修改時間相同, 只是還不能讀取
		require.NoError(t, os.Chtimes(path, item.stamp, item.stamp))
		time.Sleep(4 * interval)
		synctest.Wait()
		require.Len(t, item.result, 1)
		require.NoError(t, os.WriteFile(path, data, 0o600))
		require.NoError(t, os.Chtimes(path, item.stamp, item.stamp))
		item.wait()
		require.Len(t, item.result, 2)
		require.Contains(t, item.data("skill.json"), "312")
	})
}

// TestRunBroken 測試有檔案一直無法讀取時, 其他檔案持續存檔也會顯示錯誤
func TestRunBroken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, setting)
		item.book("Skill", 311)
		item.wait()
		require.NoError(t, os.WriteFile(filepath.Join(item.root, "gamedata", "Card.xlsx"), []byte("損壞"), 0o600))

		for i := range 5 {
			item.book("Skill", 312+i)
			time.Sleep(4 * time.Second)
		} // for

		synctest.Wait()
		require.True(t, item.last().Unreadable)
	})
}

// TestRunSource 測試來源消失時, 不留下過時的成功畫面
func TestRunSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		item := start(t, "source: [gamedata, extra]\ntag: B\ndata: sheetdata\n")
		extra := filepath.Join(item.root, "extra")
		require.NoError(t, os.Mkdir(extra, 0o750))
		item.book("Skill", 311)
		item.wait()
		require.Empty(t, item.last().Issue)
		require.NoError(t, os.Remove(extra))
		item.wait()
		require.Equal(t, "extra", item.last().Issue[0].File)
	})
}

// game 監看中的遊戲專案
type game struct {
	t      *testing.T
	root   string
	result []build.Result
	stamp  time.Time
	during func() // 顯示結果時執行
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
		Run(ctx, build.Option{Config: filepath.Join(item.root, "sheeter.yaml")}, func(result build.Result) {
			item.result = append(item.result, result)

			if item.during != nil {
				item.during()
			} // if
		})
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
