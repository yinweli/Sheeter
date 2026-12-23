package excel

import (
	"regexp"
	"strings"
)

var (
	formatElapsed  = regexp.MustCompile(`(?i)\[(h+|m+|s+)\]`)                                                            // 累計時間, 例如 [h]:mm
	formatPlain    = regexp.MustCompile(`(?i)\[(\$-[^\]]*|black|blue|cyan|green|magenta|red|white|yellow|color ?\d+)\]`) // 不改變顯示文字的內容: 地區與顏色
	formatLiteral  = regexp.MustCompile(`"[^"]*"|\\.|_.|\*.|\[[^\]]*\]`)                                                 // 不是數字代碼的內容: 文字, 跳脫字元, 留白, 填滿, 方括號
	formatExponent = regexp.MustCompile(`e[+-]|general`)                                                                 // 含有字母但不是日期的代碼
	formatThousand = regexp.MustCompile(`[0#?],[0#?]`)                                                                   // 千分位
)

// classify 判斷數字格式的種類; Excel 內建的格式沒有內容, 只有編號
func classify(id int, code string) Format {
	if code == "" {
		return classifyBuiltin(id)
	} // if

	// 必須完全相同, 因為 General"元" 顯示的內容與儲存的不同
	switch strings.ToLower(formatPlain.ReplaceAllString(code, "")) {
	case "general":
		return FormatGeneral

	case "@":
		return FormatText
	} // switch

	if formatElapsed.MatchString(code) {
		return FormatDate
	} // if

	code = strings.ToLower(formatLiteral.ReplaceAllString(code, ""))

	// a 是星期, b, e, g 是各地區的年
	if strings.ContainsAny(formatExponent.ReplaceAllString(code, ""), "ymdhsabeg") {
		return FormatDate
	} // if

	if formatThousand.MatchString(code) {
		return FormatThousand
	} // if

	return FormatOther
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

	case id >= 3 && id <= 8, id >= 37 && id <= 44:
		return FormatThousand

	default:
		return FormatOther
	} // switch
}
