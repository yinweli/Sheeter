package excel

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// scan 依序讀取 XML 的標籤, 標籤不成對或內容不完整時回傳錯誤
//
// 使用 RawToken 是因為工作表很大, 不需要處理命名空間; 標籤是否成對由這裡檢查
func scan(reader io.Reader, open func(name string, attribute []xml.Attr) error, closed func(name string) error, text func(data []byte)) error {
	decoder := xml.NewDecoder(bufio.NewReaderSize(reader, 1<<16))
	stack := []string{}
	empty := true

	for {
		token, err := decoder.RawToken()

		if errors.Is(err, io.EOF) {
			if empty || len(stack) > 0 {
				return io.ErrUnexpectedEOF
			} // if

			return nil
		} // if

		if err != nil {
			return err
		} // if

		switch v := token.(type) {
		case xml.StartElement:
			empty = false
			stack = append(stack, v.Name.Local)

			if err = open(v.Name.Local, v.Attr); err != nil {
				return err
			} // if

		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != v.Name.Local {
				return fmt.Errorf("標籤 %s 不成對", v.Name.Local)
			} // if

			stack = stack[:len(stack)-1]

			if err = closed(v.Name.Local); err != nil {
				return err
			} // if

		case xml.CharData:
			text(v)
		} // switch
	} // for
}

// attribute 取得屬性, 沒有時是空字串
func attribute(list []xml.Attr, name string) string {
	for _, itor := range list {
		if itor.Name.Local == name {
			return itor.Value
		} // if
	} // for

	return ""
}

// phrase 收集一段文字; 文字可能分成多種格式, 注音不算內容
type phrase struct {
	text     strings.Builder
	take     bool
	phonetic bool
}

func (this *phrase) open(name string) {
	switch name {
	case "rPh":
		this.phonetic = true

	case "t":
		this.take = this.phonetic == false
	} // switch
}

func (this *phrase) close(name string) {
	switch name {
	case "rPh":
		this.phonetic = false

	case "t":
		this.take = false
	} // switch
}

func (this *phrase) write(data []byte) {
	if this.take {
		this.text.Write(data)
	} // if
}

// result 取得文字並清空
func (this *phrase) result() string {
	result := unescape(this.text.String())
	this.text.Reset()
	return result
}

var escaped = regexp.MustCompile(`_x[0-9A-Fa-f]{4}_`) // Excel 以 _x000D_ 的形式儲存控制字元

// unescape 還原控制字元, 並把換行統一為 \n
func unescape(text string) string {
	if strings.Contains(text, "_x") {
		text = escaped.ReplaceAllStringFunc(text, func(itor string) string {
			value, _ := strconv.ParseUint(itor[2:6], 16, 16)
			return string(rune(value))
		})
	} // if

	if strings.Contains(text, "\r") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	} // if

	return text
}

const (
	rowMax    = 1048576 // Excel 的列數上限
	columnMax = 16384   // Excel 的欄數上限
)

// position 解析儲存格位置, 例如 D12 是第 12 列第 4 欄
func position(reference string) (row, column int, err error) {
	i := 0

	for i < len(reference) && reference[i] >= 'A' && reference[i] <= 'Z' && i < 3 {
		column = column*26 + int(reference[i]-'A') + 1
		i++
	} // for

	row, err = strconv.Atoi(reference[i:])

	if err != nil || reference[i] == '+' || column == 0 || column > columnMax || row <= 0 || row > rowMax {
		return 0, 0, fmt.Errorf("位置 %s 不正確", reference)
	} // if

	return row, column, nil
}
