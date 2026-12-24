// Package config 讀取設定檔, 並找出要讀取的 Excel 檔案
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/yinweli/Sheeter/v4/Source/internal/report"
)

// Config 設定; 路徑都是絕對路徑
type Config struct {
	Path      string   // 設定檔
	Directory string   // 設定檔所在的目錄
	Source    []string // Excel 檔案或目錄
	Output    []Output // 各組輸出, 至少有一組
	After     []string // 成功後執行的命令
}

// Output 一組輸出
type Output struct {
	Line int    // 在設定檔的行號, 寫在最外層時是 0
	Tag  string // 要輸出的標籤
	Data string // JSON 的輸出目錄
	Code []Code // 各語言的程式碼
}

// Code 一種語言的程式碼
type Code struct {
	Language  string // 語言
	Directory string // 輸出目錄
	name      string // 在設定檔中的名稱
}

// Language 可以輸出的語言, 也是設定檔中的名稱
var Language = []string{"go", "csharp", "typescript", "python", "gdscript", "cpp"}

const codeName = "code" // 寫在最外層時, go 的另一個名稱

var tagRule = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// Load 讀取設定檔; tag 不是空字串時取代設定檔的標籤
func Load(path, tag string) (result *Config, issue []report.Issue) {
	load := &loader{file: filepath.Base(path)}
	absolute, err := filepath.Abs(path)

	if err != nil {
		load.add(0, "無法取得設定檔的路徑（%v）", err)
		return nil, load.issue
	} // if

	data, err := os.ReadFile(absolute)

	if errors.Is(err, fs.ErrNotExist) {
		load.add(0, "找不到設定檔「%s」", path)
		return nil, load.issue
	} // if

	if err != nil {
		load.add(0, "無法讀取設定檔（%v）", err)
		return nil, load.issue
	} // if

	root := load.parse(data)

	if root == nil {
		return nil, load.issue
	} // if

	result = &Config{Path: absolute, Directory: filepath.Dir(absolute)}
	result.Source = root.list("source", true)
	result.Output = root.output(result)
	result.After = root.list("after", false)

	switch {
	case tag == "":

	case len(result.Output) > 1:
		load.add(0, "設定檔有兩組以上的輸出，不可使用 --tag")

	default:
		if tagRule.MatchString(tag) == false {
			load.add(0, "標籤「%s」只能使用英文字母與數字", tag)
		} // if

		for i := range result.Output {
			result.Output[i].Tag = tag
		} // for
	} // switch

	for i, itor := range result.Source {
		result.Source[i] = result.absolute(itor)
	} // for

	load.issue = append(load.issue, result.Shared()...)

	if len(load.issue) > 0 {
		return nil, load.issue
	} // if

	return result, nil
}

// Name 取得一組輸出的名稱, 供錯誤訊息使用; index 是在 Output 中的順序
func (this *Config) Name(index int) string {
	return groupName(index, this.Output[index].Tag)
}

// Shared 檢查各組的輸出目錄是否相同; 目錄已經存在時, 也能認出連結與其他寫法
func (this *Config) Shared() []report.Issue {
	type target struct {
		index     int // 第幾組
		name      string
		directory string
	}

	list := []target{}

	for i, itor := range this.Output {
		for _, code := range itor.Code {
			list = append(list, target{i, code.name, code.Directory})
		} // for

		if itor.Data != "" { // 沒有設定時已經回報過
			list = append(list, target{i, "data", itor.Data})
		} // if
	} // for

	var issue []report.Issue

	for i, itor := range list {
		for _, other := range list[:i] {
			// 有些平台的檔名不分大小寫, 所以一律視為相同
			if strings.EqualFold(itor.directory, other.directory) == false && same(itor.directory, other.directory) == false {
				continue
			} // if

			line := this.Output[itor.index].Line
			message := fmt.Sprintf("%s的「%s」與%s的「%s」不可是同一個目錄", this.Name(itor.index), itor.name, this.Name(other.index), other.name)

			if line == 0 { // 寫在最外層時沒有組別
				message = fmt.Sprintf("「%s」與「%s」不可是同一個目錄", other.name, itor.name)
			} // if

			issue = append(issue, report.Issue{File: filepath.Base(this.Path), Row: line, Message: message})
		} // for
	} // for

	return issue
}

// Relative 取得相對於設定檔目錄的路徑, 使用 /
func (this *Config) Relative(path string) string {
	if result, err := filepath.Rel(this.Directory, path); err == nil {
		path = result
	} // if

	return filepath.ToSlash(path)
}

// absolute 取得絕對路徑; 設定檔的路徑可以使用 / 或 \
func (this *Config) absolute(path string) string {
	path = filepath.FromSlash(strings.ReplaceAll(path, `\`, "/"))

	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	} // if

	return filepath.Join(this.Directory, path)
}

// loader 收集設定檔的錯誤
type loader struct {
	file  string
	issue []report.Issue
}

func (this *loader) add(line int, format string, argument ...any) {
	this.issue = append(this.issue, report.Issue{File: this.file, Row: line, Message: fmt.Sprintf(format, argument...)})
}

// parse 解析成最外層的項目; 格式不正確時回傳 nil
func (this *loader) parse(data []byte) *section {
	root := yaml.Node{}

	if err := yaml.Unmarshal(bytes.TrimPrefix(data, []byte("\uFEFF")), &root); err != nil {
		this.add(0, "格式不正確（%v）", err)
		return nil
	} // if

	result := &section{load: this, node: map[string]*yaml.Node{}}

	if len(root.Content) > 0 && result.parse(root.Content[0], slices.Concat([]string{"source", "output", "after", "tag", "data", codeName}, Language)) == false {
		return nil
	} // if

	return result // 空白的檔案, 由缺少的項目回報錯誤
}

// section 設定檔中的一組項目: 最外層, 或 output 的一項
type section struct {
	load *loader
	name string                // 名稱, 加在錯誤訊息的前面; 最外層是空字串
	line int                   // 行號, 最外層是 0
	node map[string]*yaml.Node // 各項目的內容
	key  map[string]int        // 各項目的行號
}

func (this *section) add(line int, format string, argument ...any) {
	this.load.add(line, "%s%s", this.name, fmt.Sprintf(format, argument...))
}

// parse 解析成各項目的內容, allow 是可以使用的項目; 格式不正確時回傳 false
func (this *section) parse(body *yaml.Node, allow []string) bool {
	if body.Kind != yaml.MappingNode {
		this.add(body.Line, "格式不正確，每一行必須是「項目: 內容」")
		return false
	} // if

	this.key = map[string]int{}

	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], follow(body.Content[i+1])

		if slices.Contains(allow, key.Value) == false {
			this.add(key.Line, "不認得設定「%s」", key.Value)
			continue
		} // if

		if _, ok := this.node[key.Value]; ok {
			this.add(key.Line, "設定「%s」重複", key.Value)
			continue
		} // if

		this.node[key.Value] = value
		this.key[key.Value] = key.Line
	} // for

	return true
}

// output 取得各組輸出; 沒有 output 時, 最外層的項目就是唯一的一組
func (this *section) output(config *Config) []Output {
	node, ok := this.node["output"]

	if ok == false {
		return []Output{this.group(config)}
	} // if

	for _, itor := range slices.Concat([]string{"tag", "data", codeName}, Language) {
		if line, ok := this.key[itor]; ok {
			this.add(line, "「%s」不可與「output」同時使用，請移到其中一組", itor)
		} // if
	} // for

	if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		this.add(node.Line, "設定「output」必須是清單，而且至少有一項")
		return nil
	} // if

	result := []Output{}

	for i, itor := range node.Content {
		itor = follow(itor)
		tag := ""

		if itor.Kind == yaml.MappingNode {
			for j := 0; j+1 < len(itor.Content); j += 2 {
				if value := follow(itor.Content[j+1]); tag == "" && itor.Content[j].Value == "tag" && filled(value) {
					tag = value.Value
				} // if
			} // for
		} // if

		group := &section{load: this.load, name: groupName(i, tag) + "：", line: itor.Line, node: map[string]*yaml.Node{}}

		if group.parse(itor, append([]string{"tag", "data"}, Language...)) {
			result = append(result, group.group(config))
		} else {
			result = append(result, Output{Line: itor.Line})
		} // if
	} // for

	return result
}

// group 取得一組輸出
func (this *section) group(config *Config) Output {
	result := Output{Line: this.line, Tag: this.text("tag", true)}

	if result.Tag != "" && tagRule.MatchString(result.Tag) == false {
		this.add(this.node["tag"].Line, "標籤「%s」只能使用英文字母與數字", result.Tag)
	} // if

	if line, ok := this.key["go"]; ok && this.node[codeName] != nil {
		this.add(max(line, this.key[codeName]), "「code」與「go」相同，不可同時使用")
		delete(this.node, codeName)
	} // if

	if data := this.text("data", true); data != "" {
		result.Data = config.absolute(data)
	} // if

	for _, itor := range Language {
		name := itor

		if itor == "go" && this.node[codeName] != nil {
			name = codeName
		} // if

		if directory := this.text(name, false); directory != "" {
			result.Code = append(result.Code, Code{Language: itor, Directory: config.absolute(directory), name: name})
		} // if
	} // for

	return result
}

// text 取得文字
func (this *section) text(name string, required bool) string {
	node, ok := this.node[name]

	if ok == false {
		if required {
			this.add(this.line, "缺少設定「%s」", name)
		} // if

		return ""
	} // if

	if filled(node) == false {
		this.add(node.Line, "設定「%s」必須是文字，而且不可空白", name)
		return ""
	} // if

	return node.Value
}

// list 取得清單
func (this *section) list(name string, required bool) []string {
	node, ok := this.node[name]

	if ok == false {
		if required {
			this.add(0, "缺少設定「%s」", name)
		} // if

		return nil
	} // if

	if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		this.add(node.Line, "設定「%s」必須是清單，而且至少有一項", name)
		return nil
	} // if

	result := []string{}

	for i, itor := range node.Content {
		itor = follow(itor)

		switch {
		case name == "after" && i == 0 && filled(itor) == false:
			this.add(itor.Line, "設定「after」的第一項必須是程式的名稱或路徑")

		case name == "after" && itor.Kind != yaml.ScalarNode:
			this.add(itor.Line, "設定「after」的內容必須是文字")

		case name != "after" && filled(itor) == false:
			this.add(itor.Line, "設定「%s」的內容必須是文字，而且不可空白", name)

		default:
			result = append(result, itor.Value)
		} // switch
	} // for

	return result
}

// groupName 取得一組輸出的名稱
func groupName(index int, tag string) string {
	if tag == "" {
		return fmt.Sprintf("第 %d 組輸出", index+1)
	} // if

	return fmt.Sprintf("第 %d 組輸出（標籤「%s」）", index+1, tag)
}

// follow 取得別名指向的內容; 行號是使用別名的位置, 不是定義的位置
func follow(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode {
		result := *node.Alias
		result.Line = node.Line
		return &result
	} // if

	return node
}

// filled 是否為有內容的文字
func filled(node *yaml.Node) bool {
	return node.Kind == yaml.ScalarNode && node.Tag != "!!null" && strings.TrimSpace(node.Value) != ""
}
