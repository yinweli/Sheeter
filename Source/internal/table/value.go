package table

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
)

const (
	retype     = "請把儲存格改成文字格式再重新輸入"
	integerMax = 1e15 // Excel 的數值只保留 15 位有效數字, 從這裡開始的整數可能已經改變
)

func parseBool(cell excel.Cell) (result bool, err error) {
	switch text := plain(cell); strings.ToLower(text) {
	case "true", "1":
		return true, nil

	case "false", "0":
		return false, nil

	default:
		return false, fmt.Errorf("「%s」不是布林值，請填 true 或 false", text)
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
	result, err = strconv.ParseInt(text, 10, bit)

	if errors.Is(err, strconv.ErrRange) {
		return 0, fmt.Errorf("「%s」超出 %s 的範圍", text, name)
	} // if

	if err != nil {
		return 0, fmt.Errorf("「%s」不是整數", text)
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
	// 只接受十進位的寫法, 排除 NaN, Inf 與十六進位
	if strings.Trim(cell.Text, "0123456789+-.eE") != "" {
		return 0, fmt.Errorf("「%s」不是數字", cell.Text)
	} // if

	result, err = strconv.ParseFloat(cell.Text, bit)

	if errors.Is(err, strconv.ErrRange) {
		return 0, fmt.Errorf("「%s」超出 %s 的範圍", cell.Text, name)
	} // if

	if err != nil {
		return 0, fmt.Errorf("「%s」不是數字", cell.Text)
	} // if

	if result == 0 {
		return 0, nil // 避免輸出 -0
	} // if

	return result, nil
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
		return "", fmt.Errorf("「%s」不是數字", cell.Text)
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

func errTooLong() error {
	return errors.New("超過 15 位的整數會被 Excel 改變，" + retype)
}
