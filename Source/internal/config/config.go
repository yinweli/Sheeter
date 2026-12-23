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
	Tag       string   // 要輸出的標籤
	Code      string   // Go 程式碼的輸出目錄, 空字串表示不輸出
	Data      string   // JSON 的輸出目錄
	After     []string // 成功後執行的命令
}

// SharedMessage 輸出目錄相同的錯誤訊息
const SharedMessage = "「code」與「data」不可是同一個目錄"

var tagRule = regexp.MustCompile(`^[A-Za-z0-9]+$`)

// Load 讀取設定檔; tag 不是空字串時取代設定檔的標籤
func Load(path, tag string) (result *Config, issue []report.Issue) {
	load := &loader{file: filepath.Base(path), node: map[string]*yaml.Node{}}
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

	if load.parse(data) == false {
		return nil, load.issue
	} // if

	result = &Config{Path: absolute, Directory: filepath.Dir(absolute)}
	result.Source = load.list("source", true)
	result.Tag = load.text("tag", true)
	result.Code = load.text("code", false)
	result.Data = load.text("data", true)
	result.After = load.list("after", false)

	if result.Tag != "" && tagRule.MatchString(result.Tag) == false {
		load.add(load.node["tag"].Line, "標籤「%s」只能使用英文字母與數字", result.Tag)
	} // if

	if tag != "" {
		result.Tag = tag

		if tagRule.MatchString(tag) == false {
			load.add(0, "標籤「%s」只能使用英文字母與數字", tag)
		} // if
	} // if

	for i, itor := range result.Source {
		result.Source[i] = result.absolute(itor)
	} // for

	if result.Code != "" {
		result.Code = result.absolute(result.Code)
	} // if

	if result.Data != "" {
		result.Data = result.absolute(result.Data)

		if result.Shared() {
			load.add(0, SharedMessage)
		} // if
	} // if

	if len(load.issue) > 0 {
		return nil, load.issue
	} // if

	return result, nil
}

// Shared 程式碼與 JSON 的輸出目錄是否相同; 目錄已經存在時, 也能認出連結與其他寫法
func (this *Config) Shared() bool {
	// 有些平台的檔名不分大小寫, 所以一律視為相同
	return this.Code != "" && (strings.EqualFold(this.Code, this.Data) || same(this.Code, this.Data))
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

// loader 讀取設定檔的內容, 並收集錯誤
type loader struct {
	file  string
	node  map[string]*yaml.Node // 各項目的內容
	issue []report.Issue
}

func (this *loader) add(line int, format string, argument ...any) {
	this.issue = append(this.issue, report.Issue{File: this.file, Row: line, Message: fmt.Sprintf(format, argument...)})
}

// parse 解析成各項目的內容; 格式不正確時回傳 false
func (this *loader) parse(data []byte) bool {
	root := yaml.Node{}

	if err := yaml.Unmarshal(bytes.TrimPrefix(data, []byte("\uFEFF")), &root); err != nil {
		this.add(0, "格式不正確（%v）", err)
		return false
	} // if

	if len(root.Content) == 0 {
		return true // 空白的檔案, 由缺少的項目回報錯誤
	} // if

	body := root.Content[0]

	if body.Kind != yaml.MappingNode {
		this.add(body.Line, "格式不正確，每一行必須是「項目: 內容」")
		return false
	} // if

	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], follow(body.Content[i+1])

		if slices.Contains([]string{"source", "tag", "code", "data", "after"}, key.Value) == false {
			this.add(key.Line, "不認得設定「%s」", key.Value)
			continue
		} // if

		if _, ok := this.node[key.Value]; ok {
			this.add(key.Line, "設定「%s」重複", key.Value)
			continue
		} // if

		this.node[key.Value] = value
	} // for

	return true
}

// text 取得文字
func (this *loader) text(name string, required bool) string {
	node, ok := this.node[name]

	if ok == false {
		if required {
			this.add(0, "缺少設定「%s」", name)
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
func (this *loader) list(name string, required bool) []string {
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

// follow 取得別名指向的內容
func follow(node *yaml.Node) *yaml.Node {
	if node.Kind == yaml.AliasNode {
		return node.Alias
	} // if

	return node
}

// filled 是否為有內容的文字
func filled(node *yaml.Node) bool {
	return node.Kind == yaml.ScalarNode && node.Tag != "!!null" && strings.TrimSpace(node.Value) != ""
}
