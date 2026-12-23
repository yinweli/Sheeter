package excel

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"
)

// Read 讀取 Excel 檔案; skip 回傳 true 的工作表不讀取
func Read(path string, skip func(name string) bool) (sheet []Sheet, err error) {
	// 一次讀完再解析, 縮短開啟檔案的時間, 因為 Windows 上 Excel 無法取代開啟中的檔案
	data, err := os.ReadFile(path)

	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("檔案不存在")
	} // if

	if err != nil {
		return nil, fmt.Errorf("無法讀取檔案，可能正被其他程式使用（%w）", err)
	} // if

	if bytes.HasPrefix(data, []byte("\xD0\xCF\x11\xE0\xA1\xB1\x1A\xE1")) { // 有密碼的 .xlsx 與舊版的 .xls 都是這種檔頭
		return nil, errors.New("檔案有密碼保護，或是舊版的 .xls 格式，請另存成沒有密碼的 .xlsx")
	} // if

	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))

	if err != nil {
		return nil, fmt.Errorf("檔案已損壞，或不是 Excel 檔案（%w）", err)
	} // if

	file := map[string]*zip.File{}

	for _, itor := range archive.File {
		file[strings.ToLower(itor.Name)] = itor
	} // for

	if sheet, err = (&reader{file: file}).read(skip); err != nil {
		return nil, fmt.Errorf("檔案已損壞，或不是 Excel 檔案（%w）", err)
	} // if

	return sheet, nil
}

// reader 讀取一個 Excel 檔案
type reader struct {
	file  map[string]*zip.File // 壓縮檔的內容, 以小寫的名稱為索引, 因為名稱不分大小寫
	share []string             // 共用文字
	style []Format             // 儲存格格式
}

// target 檔案之間的關聯
type target struct {
	kind string // 種類, 例如 worksheet
	path string // 在壓縮檔中的路徑
}

func (this *reader) read(skip func(name string) bool) (result []Sheet, err error) {
	root, err := this.relation("")

	if err != nil {
		return nil, err
	} // if

	workbook := find(root, "officeDocument")
	relation, err := this.relation(workbook)

	if err != nil {
		return nil, err
	} // if

	if name := find(relation, "sharedStrings"); name != "" {
		if err = this.readShare(name); err != nil {
			return nil, err
		} // if
	} // if

	if name := find(relation, "styles"); name != "" {
		if err = this.readStyle(name); err != nil {
			return nil, err
		} // if
	} // if

	type item struct{ name, path string }
	list := []item{}
	err = this.scan(workbook, func(name string, attr []xml.Attr) error {
		if name != "sheet" {
			return nil
		} // if

		sheet := attribute(attr, "name")
		link, ok := relation[attribute(attr, "id")]

		if ok == false {
			return fmt.Errorf("找不到工作表 %s", sheet)
		} // if

		if link.kind == "worksheet" && (skip == nil || skip(sheet) == false) {
			list = append(list, item{name: sheet, path: link.path})
		} // if

		return nil
	}, nil, nil)

	if err != nil {
		return nil, err
	} // if

	for _, itor := range list {
		sheet, err := this.readSheet(itor.path)

		if err != nil {
			return nil, fmt.Errorf("工作表 %s：%w", itor.name, err)
		} // if

		sheet.Name = itor.name
		result = append(result, sheet)
	} // for

	return result, nil
}

// scan 讀取壓縮檔中的 XML
func (this *reader) scan(name string, open func(name string, attr []xml.Attr) error, closed func(name string) error, text func(data []byte)) error {
	item, ok := this.file[strings.ToLower(name)]

	if ok == false {
		return fmt.Errorf("缺少 %s", name)
	} // if

	file, err := item.Open()

	if err != nil {
		return err
	} // if

	defer func() { _ = file.Close() }()

	if open == nil {
		open = func(string, []xml.Attr) error { return nil }
	} // if

	if closed == nil {
		closed = func(string) error { return nil }
	} // if

	if text == nil {
		text = func([]byte) {}
	} // if

	if err = scan(file, open, closed, text); err != nil {
		return err
	} // if

	// 讀到壓縮檔的結尾才會檢查 CRC
	_, err = io.Copy(io.Discard, file)
	return err
}

// relation 取得檔案的關聯, 以識別碼為索引; 空字串表示整個壓縮檔
func (this *reader) relation(name string) (result map[string]target, err error) {
	directory, base := path.Split(name)
	result = map[string]target{}
	err = this.scan(directory+"_rels/"+base+".rels", func(name string, attr []xml.Attr) error {
		if name != "Relationship" {
			return nil
		} // if

		link := attribute(attr, "Target")

		if strings.HasPrefix(link, "/") {
			link = strings.TrimPrefix(link, "/")
		} else {
			link = path.Join(directory, link)
		} // if

		result[attribute(attr, "Id")] = target{kind: path.Base(attribute(attr, "Type")), path: link}
		return nil
	}, nil, nil)
	return result, err
}

// readShare 讀取共用文字
func (this *reader) readShare(name string) error {
	text := &phrase{}
	return this.scan(name, func(name string, _ []xml.Attr) error {
		text.open(name)
		return nil
	}, func(name string) error {
		text.close(name)

		if name == "si" {
			this.share = append(this.share, text.result())
		} // if

		return nil
	}, text.write)
}

// readStyle 讀取儲存格格式
func (this *reader) readStyle(name string) error {
	code := map[string]string{}
	inside := false
	return this.scan(name, func(name string, attr []xml.Attr) error {
		switch name {
		case "numFmt":
			code[attribute(attr, "numFmtId")] = attribute(attr, "formatCode")

		case "cellXfs":
			inside = true

		case "xf":
			if inside {
				id := attribute(attr, "numFmtId")
				number, _ := strconv.Atoi(id) // 沒有編號時是通用格式
				this.style = append(this.style, classify(number, code[id]))
			} // if
		} // switch

		return nil
	}, func(name string) error {
		if name == "cellXfs" {
			inside = false
		} // if

		return nil
	}, nil)
}

// readSheet 讀取工作表
func (this *reader) readSheet(name string) (result Sheet, err error) {
	parse := &sheetParser{share: this.share, style: this.style}

	if err = this.scan(name, parse.open, parse.close, parse.write); err != nil {
		return Sheet{}, err
	} // if

	if parse.found == false {
		return Sheet{}, errors.New("沒有工作表的內容")
	} // if

	return parse.sheet, nil
}

// find 依種類尋找關聯的檔案
func find(relation map[string]target, kind string) string {
	for _, v := range relation {
		if v.kind == kind {
			return v.path
		} // if
	} // for

	return ""
}

// sheetParser 解析工作表的內容
type sheetParser struct {
	share   []string
	style   []Format
	sheet   Sheet
	row     Row
	column  int
	cell    Cell
	kind    string // 儲存格的類型
	found   bool   // 有工作表的內容
	formula bool   // 有公式
	exist   bool   // 有內容的標籤
	value   bool   // 正在讀取內容
	inline  bool   // 正在讀取直接寫在儲存格的文字
	data    []byte
	text    phrase
}

func (this *sheetParser) open(name string, attr []xml.Attr) (err error) {
	switch name {
	case "sheetData":
		this.found = true

	case "row":
		index := this.row.Index + 1

		if text := attribute(attr, "r"); text != "" {
			if index, err = strconv.Atoi(text); err != nil {
				return fmt.Errorf("列號 %s 不正確", text)
			} // if
		} // if

		if index <= this.row.Index || index > rowMax {
			return fmt.Errorf("列號 %d 不正確", index)
		} // if

		this.row = Row{Index: index}
		this.column = 0

	case "c":
		return this.openCell(attr)

	case "f":
		this.formula = true

	case "v":
		this.value, this.exist = true, true

	case "is":
		this.inline, this.exist = true, true

	case "mergeCell":
		return this.merge(attribute(attr, "ref"))

	default:
		if this.inline {
			this.text.open(name)
		} // if
	} // switch

	return nil
}

func (this *sheetParser) openCell(attr []xml.Attr) (err error) {
	row, column := this.row.Index, this.column+1
	this.cell, this.kind, this.text = Cell{}, "", phrase{}
	this.formula, this.exist = false, false
	this.data = this.data[:0]

	for _, itor := range attr {
		switch itor.Name.Local {
		case "r":
			if row, column, err = position(itor.Value); err != nil {
				return err
			} // if

		case "t":
			this.kind = itor.Value

		case "s":
			if len(this.style) == 0 { // 檔案沒有定義格式時, 都是通用格式
				continue
			} // if

			index, err := strconv.Atoi(itor.Value)

			if err != nil || index < 0 || index >= len(this.style) {
				return fmt.Errorf("格式 %s 不存在", itor.Value)
			} // if

			this.cell.Format = this.style[index]
		} // switch
	} // for

	if row != this.row.Index || column <= this.column || column > columnMax {
		return fmt.Errorf("第 %d 列的儲存格位置不正確", this.row.Index)
	} // if

	this.column, this.cell.Column = column, column
	return nil
}

func (this *sheetParser) close(name string) error {
	switch name {
	case "v":
		this.value = false

	case "is":
		this.inline = false

	case "c":
		return this.closeCell()

	case "row":
		if len(this.row.Cell) > 0 {
			this.sheet.Row = append(this.sheet.Row, this.row)
		} // if

	default:
		if this.inline {
			this.text.close(name)
		} // if
	} // switch

	return nil
}

func (this *sheetParser) closeCell() error {
	text := string(this.data)

	switch this.kind {
	case "s":
		if text == "" {
			return nil
		} // if

		index, err := strconv.Atoi(text)

		if err != nil || index < 0 || index >= len(this.share) {
			return fmt.Errorf("共用文字 %s 不存在", text)
		} // if

		text = this.share[index]

	case "inlineStr":
		if inline := this.text.result(); inline != "" {
			text = inline
		} // if

	case "str":
		text = unescape(text)

	case "b":
		this.cell.Kind = KindBool

		switch text {
		case "1":
			text = "TRUE"

		case "0":
			text = "FALSE"

		default:
			text = strings.ToUpper(text)
		} // switch

	case "e":
		this.cell.Kind = KindError

	case "d":
		this.cell.Kind, this.cell.Format = KindNumber, FormatDate

	default:
		this.cell.Kind = KindNumber
	} // switch

	if text == "" {
		if this.formula == false || (this.kind == "str" && this.exist) { // 公式的結果可以是空字串
			return nil
		} // if

		this.cell.Kind = KindNoResult
	} // if

	this.cell.Text = text
	this.row.Cell = append(this.row.Cell, this.cell)
	return nil
}

func (this *sheetParser) write(data []byte) {
	if this.value {
		this.data = append(this.data, data...)
	} else if this.inline {
		this.text.write(data)
	} // if
}

func (this *sheetParser) merge(reference string) error {
	from, to, ok := strings.Cut(reference, ":")

	if ok == false {
		to = from
	} // if

	top, left, err := position(from)

	if err != nil {
		return err
	} // if

	bottom, right, err := position(to)

	if err != nil {
		return err
	} // if

	this.sheet.Merge = append(this.sheet.Merge, Range{Top: top, Left: left, Bottom: bottom, Right: right})
	return nil
}
