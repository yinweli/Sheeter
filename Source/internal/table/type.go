package table

import (
	"errors"
	"fmt"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/excel"
)

// Type 欄位的型別
type Type struct {
	Name      string // 型別名稱, 不含陣列與引用
	Array     bool   // 是否為陣列
	Reference string // 引用的表格名稱, 空字串表示沒有引用
}

// base 基本型別的定義
type base struct {
	name  string                               // 型別名稱
	key   bool                                 // 是否可以作為索引與引用
	one   func(cell excel.Cell) (any, error)   // 解析一個值
	array func(cell []excel.Cell) (any, error) // 解析陣列; 有錯時結果只有正確的元素, 錯誤以 errors.Join 合併
}

// list 所有的基本型別
var list = []base{
	define("bool", false, parseBool),
	define("int", true, parseInt),
	define("long", true, parseLong),
	define("float", false, parseFloat),
	define("double", false, parseDouble),
	define("string", true, parseString),
}

// define 定義基本型別; parse 收到的內容不會是空白, 前後也沒有空白字元
func define[T any](name string, key bool, parse func(cell excel.Cell) (T, error)) base {
	return base{
		name: name,
		key:  key,
		one: func(cell excel.Cell) (any, error) {
			if cell.Text == "" {
				return *new(T), nil
			} // if

			return parse(cell)
		},
		array: func(cell []excel.Cell) (any, error) {
			result := make([]T, 0, len(cell))
			issue := []error{}
			exist := map[string]bool{} // 已經有的錯誤, 內容相同的元素只回報一次

			for _, itor := range cell {
				err := errors.New("陣列中有空白的元素")

				if itor.Text != "" {
					var value T

					if value, err = parse(itor); err == nil {
						result = append(result, value)
						continue
					} // if
				} // if

				if exist[err.Error()] == false {
					exist[err.Error()] = true
					issue = append(issue, err)
				} // if
			} // for

			return result, errors.Join(issue...)
		},
	}
}

// ParseType 解析型別, 例如 int, string[], int>Skill
func ParseType(text string) (result Type, err error) {
	if text == "" {
		return Type{}, errors.New("型別不可空白")
	} // if

	name, reference, refer := strings.Cut(text, ">")
	name, array := strings.CutSuffix(name, "[]")
	result = Type{Name: name, Array: array, Reference: reference}
	base := result.base()

	if base == nil || (refer && reference == "") {
		return Type{}, fmt.Errorf("不認得型別「%s」", text)
	} // if

	if refer && base.key == false {
		return Type{}, fmt.Errorf("型別「%s」不能引用其他表格", name)
	} // if

	return result, nil
}

// Key 是否可以作為索引
func (this Type) Key() bool {
	return this.Array == false && this.base().key
}

// TypeName 列出所有基本型別的名稱; 各語言都必須能夠對應
func TypeName() []string {
	result := []string{}

	for _, itor := range list {
		result = append(result, itor.name)
	} // for

	return result
}

// Parse 解析儲存格, 結果是對應的 Go 型別; 陣列有元素不正確時, 結果只有正確的元素, 錯誤以 errors.Join 合併
func (this Type) Parse(cell excel.Cell) (value any, err error) {
	switch cell.Kind {
	case excel.KindError:
		return nil, fmt.Errorf("公式的結果是 %s", cell.Text)

	case excel.KindNoResult:
		return nil, errors.New("公式沒有計算結果，請用 Excel 開啟並存檔")

	case excel.KindNumber:
		if cell.Format == excel.FormatDate {
			return nil, errors.New("Excel 已把內容變成日期，" + retype)
		} // if
	} // switch

	cell.Text = strings.TrimSpace(cell.Text)

	if this.Array == false {
		return this.base().one(cell)
	} // if

	element := []excel.Cell{}

	switch {
	case cell.Text == "":

	case cell.Kind == excel.KindText:
		for itor := range strings.SplitSeq(cell.Text, ",") {
			element = append(element, excel.Cell{Text: strings.TrimSpace(itor)})
		} // for

	case cell.Kind == excel.KindNumber && cell.Format == excel.FormatThousand:
		return nil, fmt.Errorf("Excel 已把內容變成數值「%s」，%s", plain(cell), retype)

	default:
		element = append(element, cell)
	} // switch

	return this.base().array(element)
}

// base 取得基本型別的定義
func (this Type) base() *base {
	for i := range list {
		if list[i].name == this.Name {
			return &list[i]
		} // if
	} // for

	return nil
}
