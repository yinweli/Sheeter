// Package watch 監看表格與設定檔, 有變動時重新建置
package watch

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/yinweli/Sheeter/v4/Source/internal/build"
	"github.com/yinweli/Sheeter/v4/Source/internal/config"
	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

const (
	interval = 500 * time.Millisecond // 檢查檔案的間隔
	retry    = 5 * time.Second        // 檔案無法讀取時, 持續多久才視為錯誤, 也是之後重試的間隔
	load     = 20                     // 檢查花費的時間最多占全部的幾分之一
)

// Run 先建置一次, 之後每次變動都重新建置, 直到 ctx 結束; 每次建置完成時呼叫 show
//
// 無法讀取檔案或無法寫入時, 使用者不一定需要再存檔一次, 所以定時重試
func Run(ctx context.Context, option build.Option, show func(result build.Result)) {
	seen := state(option)     // 上一次檢查的檔案狀態
	pending := true           // 有變動還沒有建置
	failed := time.Time{}     // 開始需要重試的時間, 建置成功或只有表格的錯誤時重設
	next := time.Time{}       // 下一次重試的時間
	issue := []report.Issue{} // 上一次顯示的錯誤
	hidden := false           // 有變動的結果還沒有顯示

	for ctx.Err() == nil {
		now := time.Now()
		current := state(option)
		wait := max(interval, time.Since(now)*load) // 目錄很大時減少檢查的次數

		if current != seen {
			seen, pending = current, true
		} else if pending || (failed.IsZero() == false && now.Before(next) == false) {
			result := build.Run(option, true)
			hidden = hidden || pending || slices.Equal(issue, result.Issue) == false
			pending = false

			if result.Unreadable || result.Blocked {
				failed = cmp.Or(failed, now)
			} else {
				failed = time.Time{}
			} // if

			if result.Unreadable && now.Sub(failed) < retry {
				next = now // 可能是 Excel 正在寫入, 先不顯示錯誤
			} else {
				next = now.Add(retry)

				if hidden {
					issue, hidden = result.Issue, false
					show(result)
				} // if
			} // if
		} // if

		select {
		case <-ctx.Done():
		case <-time.After(wait): // 從建置結束後重新計時, 確認檔案已經停止變動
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
		file, issue := config.Find()
		_, _ = fmt.Fprintln(&result, issue) // 來源消失時也要重新建置

		for _, itor := range file {
			add(itor)
		} // for
	} // if

	return result.String()
}
