package excel

import (
	"regexp"
	"strings"
)

var (
	formatLiteral  = regexp.MustCompile(`"[^"]*"|\\.|_.|\*.|\[[^\]]*\]`) // 不影響種類的內容: 文字, 跳脫字元, 留白, 填滿, 顏色與地區
	formatElapsed  = regexp.MustCompile(`(?i)\[(h+|m+|s+)\]`)            // 累計時間, 例如 [h]:mm
	formatThousand = regexp.MustCompile(`[0#?],[0#?]`)                   // 千分位
)

// classify 判斷數字格式的種類; id 小於 164 時是 Excel 內建的格式, 沒有內容
func classify(id int, code string) Format {
	if code == "" {
		return classifyBuiltin(id)
	} // if

	if formatElapsed.MatchString(code) {
		return FormatDate
	} // if

	code = strings.ToLower(formatLiteral.ReplaceAllString(code, ""))

	switch {
	case code == "" || code == "general":
		return FormatGeneral

	case code == "@":
		return FormatText

	case strings.ContainsAny(code, "ymdhs"):
		return FormatDate

	case formatThousand.MatchString(code):
		return FormatThousand

	default:
		return FormatOther
	} // switch
}

// classifyBuiltin 判斷內建格式的種類; 27~36 與 50~58 是東亞語系的日期
func classifyBuiltin(id int) Format {
	switch {
	case id == 0:
		return FormatGeneral

	case id == 49:
		return FormatText

	case id >= 14 && id <= 22, id >= 27 && id <= 36, id >= 45 && id <= 47, id >= 50 && id <= 58:
		return FormatDate

	case id == 3, id == 4, id >= 37 && id <= 44:
		return FormatThousand

	default:
		return FormatOther
	} // switch
}
