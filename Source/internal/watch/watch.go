// Package watch 監看表格與設定檔, 有變動時重新建置
package watch

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
	"github.com/yinweli/Sheeter/v4/Source/internal/config"
)

const (
	interval = 500 * time.Millisecond // 檢查檔案的間隔
	retry    = 5 * time.Second        // 檔案無法讀取時, 持續多久才視為錯誤
)

// Run 先建置一次, 之後每次變動都重新建置, 直到 ctx 結束; 每次建置完成時呼叫 show
func Run(ctx context.Context, option build.Option, show func(result build.Result)) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	seen := state(option) // 上一次檢查的檔案狀態
	pending := true       // 有變動還沒有建置
	failed := time.Time{} // 開始無法讀取的時間
	next := time.Time{}   // 下一次重試的時間
	reported := false     // 已經顯示無法讀取

	for ctx.Err() == nil {
		now := time.Now()

		if current := state(option); current != seen {
			seen, pending = current, true
			failed, reported = time.Time{}, false
		} else if pending || (failed.IsZero() == false && now.Before(next) == false) {
			result := build.Run(option, true)
			pending = false

			switch {
			case result.Unreadable == false:
				failed, reported = time.Time{}, false
				show(result)

			case failed.IsZero():
				failed, next = now, now // 可能是 Excel 正在寫入, 先重試

			case reported:
				next = now.Add(retry)

			case now.Sub(failed) >= retry:
				reported = true
				next = now.Add(retry)
				show(result)
			} // switch
		} // if

		select {
		case <-ctx.Done():
		case <-tick.C:
		} // select
	} // for
}

// state 取得設定檔與表格的狀態; 比較大小與修改時間, 不使用作業系統的通知, 所以在網路磁碟機也能使用
func state(option build.Option) string {
	result := strings.Builder{}
	add := func(path string) {
		if info, err := os.Stat(path); err == nil {
			_, _ = fmt.Fprintf(&result, "%s|%d|%d\n", path, info.Size(), info.ModTime().UnixNano())
		} // if
	}
	add(option.Config)

	if config, _ := config.Load(option.Config, option.Tag); config != nil {
		file, _ := config.Find()

		for _, itor := range file {
			add(itor)
		} // for
	} // if

	return result.String()
}
