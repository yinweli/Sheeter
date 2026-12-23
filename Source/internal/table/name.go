package table

import (
	"path"
	"regexp"
	"strings"
)

var (
	nameFile  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`) // 檔名與欄位名稱
	nameSheet = regexp.MustCompile(`^[A-Za-z0-9_]+$`)         // 工作表名稱
	nameTag   = regexp.MustCompile(`^[A-Za-z0-9]+$`)          // 標籤
)

// FileName 取得表格輸出的檔名, 不含副檔名
func FileName(name string) string {
	return strings.ToLower(name[:1]) + name[1:]
}

// joinName 以檔名與工作表名稱組成表格名稱
func joinName(file, sheet string) string {
	file, sheet = camel(file), camel(sheet)

	if strings.EqualFold(file, sheet) {
		return file
	} // if

	return file + sheet
}

// camel 移除底線, 並把第一個字母與底線後的第一個字母改為大寫
func camel(text string) string {
	result := strings.Builder{}

	for itor := range strings.SplitSeq(text, "_") {
		result.WriteString(capital(itor))
	} // for

	return result.String()
}

// capital 把第一個字母改為大寫
func capital(text string) string {
	if text == "" {
		return ""
	} // if

	return strings.ToUpper(text[:1]) + text[1:]
}

// baseName 取得檔名, 不含目錄與副檔名
func baseName(file string) string {
	file = path.Base(file)
	return strings.TrimSuffix(file, path.Ext(file))
}
