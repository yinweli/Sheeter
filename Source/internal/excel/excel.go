// Package excel 把 Excel 檔案讀成儲存格
package excel

// Kind 儲存格的種類
type Kind uint8

const (
	KindText     Kind = iota // 文字
	KindNumber               // 數值
	KindBool                 // 布林值, 內容是 TRUE 或 FALSE
	KindError                // 公式的錯誤值, 例如 #N/A
	KindNoResult             // 公式沒有計算結果
)

// Format 數字格式的種類
type Format uint8

const (
	FormatGeneral  Format = iota // 通用格式
	FormatText                   // 文字格式
	FormatDate                   // 日期或時間
	FormatThousand               // 使用千分位
	FormatOther                  // 其他
)

// Sheet 工作表
type Sheet struct {
	Name  string  // 名稱
	Row   []Row   // 有內容的列
	Merge []Range // 合併儲存格
}

// Row 列
type Row struct {
	Index int    // 列號, 從 1 開始
	Cell  []Cell // 有內容的儲存格
}

// Cell 儲存格
type Cell struct {
	Column int    // 欄號, 從 1 開始
	Kind   Kind   // 種類
	Format Format // 數字格式
	Text   string // 內容
}

// Range 儲存格範圍, 包含邊界
type Range struct {
	Top, Left, Bottom, Right int
}
