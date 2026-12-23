// Package render 產生 JSON 與 Go 程式碼
package render

import (
	"bytes"
	"cmp"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/yinweli/Sheeter/v4/Source/internal/table"
)

// File 產生的檔案
type File struct {
	Name    string // 檔名
	Content []byte // 內容
}

const indent = "    "

// JSON 產生表格的 JSON
//
// 直接組合文字, 因為 encoding/json 無法保留欄位的順序, 也無法以數值排列整數索引
func JSON(item *table.Table) File {
	record := slices.Clone(item.Record)
	slices.SortFunc(record, func(l, r table.Record) int { return compare(l.Value[0], r.Value[0]) })
	name := make([][]byte, 0, len(item.Column))

	for _, itor := range item.Column {
		name = append(name, appendString(nil, itor.Name))
	} // for

	data := []byte("{")

	for i, itor := range record {
		data = append(separate(data, i), indent...)

		if key, ok := itor.Value[0].(string); ok {
			data = appendString(data, key)
		} else {
			data = append(appendValue(append(data, '"'), itor.Value[0]), '"')
		} // if

		data = append(data, ": {"...)

		for j, value := range itor.Value {
			data = append(separate(data, j), indent+indent...)
			data = append(append(data, name[j]...), ": "...)
			data = appendValue(data, value)
		} // for

		data = append(data, "\n"+indent+"}"...)
	} // for

	if len(record) > 0 {
		data = append(data, '\n')
	} // if

	return File{Name: table.FileName(item.Name) + ".json", Content: append(data, "}\n"...)}
}

// compare 比較索引
func compare(l, r any) int {
	switch v := l.(type) {
	case int32:
		return cmp.Compare(v, r.(int32))

	case int64:
		return cmp.Compare(v, r.(int64))

	default:
		return cmp.Compare(l.(string), r.(string))
	} // switch
}

// separate 換行, 不是第一項時加上逗號
func separate(data []byte, index int) []byte {
	if index > 0 {
		data = append(data, ',')
	} // if

	return append(data, '\n')
}

// appendValue 加上欄位的內容
func appendValue(data []byte, value any) []byte {
	switch v := value.(type) {
	case bool:
		return strconv.AppendBool(data, v)

	case int32:
		return strconv.AppendInt(data, int64(v), 10)

	case int64:
		return strconv.AppendInt(data, v, 10)

	case float32:
		return appendFloat(data, float64(v), 32)

	case float64:
		return appendFloat(data, v, 64)

	case string:
		return appendString(data, v)

	case []bool:
		return appendArray(data, v)

	case []int32:
		return appendArray(data, v)

	case []int64:
		return appendArray(data, v)

	case []float32:
		return appendArray(data, v)

	case []float64:
		return appendArray(data, v)

	default:
		return appendArray(data, v.([]string))
	} // switch
}

func appendArray[T any](data []byte, value []T) []byte {
	if len(value) == 0 {
		return append(data, "[]"...)
	} // if

	data = append(data, '[')

	for i, itor := range value {
		data = append(separate(data, i), indent+indent+indent...)
		data = appendValue(data, itor)
	} // for

	return append(data, "\n"+indent+indent+"]"...)
}

// appendFloat 加上能還原同一數值的最短寫法; 太大或太小時使用科學記號
func appendFloat(data []byte, value float64, bit int) []byte {
	if size := math.Abs(value); size != 0 && (size < 1e-6 || size >= 1e21) {
		text := strconv.FormatFloat(value, 'e', -1, bit)

		if i := len(text) - 2; text[i-1] == '-' && text[i] == '0' { // e-07 改為 e-7
			text = text[:i] + text[i+1:]
		} // if

		return append(data, text...)
	} // if

	return strconv.AppendFloat(data, value, 'f', -1, bit)
}

// appendString 加上字串; 中文與 <>& 直接輸出
func appendString(data []byte, value string) []byte {
	plain := utf8.ValidString(value)

	for i := 0; i < len(value) && plain; i++ {
		plain = value[i] >= ' ' && value[i] != '"' && value[i] != '\\'
	} // for

	if plain {
		return append(append(append(data, '"'), value...), '"')
	} // if

	buffer := bytes.Buffer{}
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value) // 字串不會失敗
	return append(data, bytes.TrimSuffix(buffer.Bytes(), []byte("\n"))...)
}
