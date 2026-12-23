package table

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
)

const (
	retype     = "請把儲存格改成文字格式再重新輸入"
	integerMax = 1e15 // Excel 的數值只保留 15 位有效數字, 從這裡開始的整數可能已經改變
)

var (
	integerRule = regexp.MustCompile(`^[+-]?[0-9]+$`)
	decimalRule = regexp.MustCompile(`^[+-]?([0-9]+\.?[0-9]*|\.[0-9]+)([eE][+-]?[0-9]+)?$`) // 只接受十進位, 排除 NaN, Inf 與十六進位
)

func parseBool(cell excel.Cell) (result bool, err error) {
	switch text := plain(cell); strings.ToLower(text) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false, invalid(text, "不是布林值，請填 true 或 false")
	} // switch
}

func parseInt(cell excel.Cell) (result int32, err error) {
	value, err := parseInteger(cell, "int", 32)
	return int32(value), err //nolint:gosec // 已限制在 32 位元
}

func parseLong(cell excel.Cell) (result int64, err error) {
	if tooLong(cell) {
		return 0, errTooLong()
	} // if

	return parseInteger(cell, "long", 64)
}

func parseInteger(cell excel.Cell, name string, bit int) (result int64, err error) {
	text := plain(cell)

	if integerRule.MatchString(text) == false {
		return 0, invalid(text, "不是整數")
	} // if

	if result, err = strconv.ParseInt(text, 10, bit); err != nil {
		return 0, invalid(text, "超出 "+name+" 的範圍")
	} // if

	return result, nil
}

func parseFloat(cell excel.Cell) (result float32, err error) {
	value, err := parseDecimal(cell, "float", 32)
	return float32(value), err
}

func parseDouble(cell excel.Cell) (result float64, err error) {
	return parseDecimal(cell, "double", 64)
}

func parseDecimal(cell excel.Cell, name string, bit int) (result float64, err error) {
	if decimalRule.MatchString(cell.Text) == false {
		return 0, invalid(cell.Text, "不是數字")
	} // if

	result, err = strconv.ParseFloat(cell.Text, bit)

	if err != nil {
		return 0, invalid(cell.Text, "超出 "+name+" 的範圍")
	} // if

	if result != 0 {
		return result, nil
	} // if

	// 太小的數字會變成 0
	if number, _, _ := strings.Cut(strings.ToLower(cell.Text), "e"); strings.ContainsAny(number, "123456789") {
		return 0, invalid(cell.Text, "超出 "+name+" 的範圍")
	} // if

	return 0, nil // 避免輸出 -0
}

func parseString(cell excel.Cell) (result string, err error) {
	if cell.Kind != excel.KindNumber {
		return cell.Text, nil
	} // if

	if cell.Format != excel.FormatGeneral && cell.Format != excel.FormatText {
		return "", fmt.Errorf("顯示的內容與儲存的數值「%s」不同，%s", plain(cell), retype)
	} // if

	if tooLong(cell) {
		return "", errTooLong()
	} // if

	value, err := strconv.ParseFloat(cell.Text, 64)

	if err != nil {
		return "", invalid(cell.Text, "不是數字")
	} // if

	// 去掉二進位浮點數的誤差, 例如 0.30000000000000004 是 0.3
	value, _ = strconv.ParseFloat(strconv.FormatFloat(value, 'g', 15, 64), 64)
	return strconv.FormatFloat(value, 'f', -1, 64), nil
}

// plain 取得儲存格的內容, 數值不使用科學記號
func plain(cell excel.Cell) string {
	if cell.Kind == excel.KindNumber {
		if value, err := strconv.ParseFloat(cell.Text, 64); err == nil {
			return strconv.FormatFloat(value, 'f', -1, 64)
		} // if
	} // if

	return cell.Text
}

// tooLong 是否為以數值儲存, 超過 15 位的整數
func tooLong(cell excel.Cell) bool {
	if cell.Kind != excel.KindNumber {
		return false
	} // if

	value, err := strconv.ParseFloat(cell.Text, 64)
	return err == nil && value == math.Trunc(value) && math.Abs(value) >= integerMax
}

// invalid 產生內容不正確的錯誤; 有看不見的字元時加以說明, 否則訊息看起來沒有問題
func invalid(text, reason string) error {
	if strings.ContainsFunc(text, func(itor rune) bool { return itor != '\n' && unicode.IsPrint(itor) == false }) {
		reason += "（內容含有看不見的字元，請刪除後重新輸入）"
	} // if

	return fmt.Errorf("「%s」%s", text, reason)
}

func errTooLong() error {
	return errors.New("超過 15 位的整數會被 Excel 改變，" + retype)
}
