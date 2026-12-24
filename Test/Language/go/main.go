// Package main 以產生的 Go 程式碼載入資料, 說明見 Test/language_test.go
package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math"
	"os"
	"strings"
	"testing/fstest"

	"game/sheeter"
)

func main() {
	file := os.DirFS(os.Args[1])
	data, err := sheeter.Load(file)

	if err != nil {
		panic(err)
	} // if

	if data.Value.Get(99) != nil || data.Word.Get("none") != nil {
		panic("沒有這個索引時必須是 nil")
	} // if

	dump(data)
	fmt.Println("---")
	failed(file, os.Args[2])
}

// dump 輸出所有內容
func dump(data *sheeter.Sheeter) {
	for _, k := range data.Value.Keys() {
		item := data.Value.Get(k)
		fmt.Printf("Value %d\n", item.ID)
		fmt.Println("  Flag=" + text(item.Flag))
		fmt.Println("  Count=" + text(item.Count))
		fmt.Println("  Big=" + text(item.Big))
		fmt.Println("  Rate=" + text(item.Rate))
		fmt.Println("  Far=" + text(item.Far))
		fmt.Println("  Text=" + text(item.Text))
		fmt.Println("  FlagList=" + list(item.FlagList))
		fmt.Println("  CountList=" + list(item.CountList))
		fmt.Println("  BigList=" + list(item.BigList))
		fmt.Println("  RateList=" + list(item.RateList))
		fmt.Println("  FarList=" + list(item.FarList))
		fmt.Println("  TextList=" + list(item.TextList))
	} // for

	for _, k := range data.Word.Keys() {
		fmt.Println("Word " + text(data.Word.Get(k).ID) + " " + text(data.Word.Get(k).Text))
	} // for

	for _, k := range data.Near.Keys() {
		fmt.Println("Near " + text(data.Near.Get(k).ID))
	} // for

	for _, k := range data.Far.Keys() {
		item := data.Far.Get(k)
		fmt.Println("Far " + text(item.ID) + " " + text(item.Big) + " " + list(item.BigList))
	} // for
}

// text 輸出一個值; 浮點數輸出二進位的內容, 避免各語言的寫法不同
func text(value any) string {
	switch v := value.(type) {
	case float32:
		return fmt.Sprintf("%08X", math.Float32bits(v))

	case float64:
		return fmt.Sprintf("%016X", math.Float64bits(v))

	case string:
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(v) + `"`

	default:
		return fmt.Sprint(v)
	} // switch
}

// list 輸出陣列
func list[T any](value []T) string {
	if value == nil {
		return "nil"
	} // if

	result := []string{}

	for _, itor := range value {
		result = append(result, text(itor))
	} // for

	return "[" + strings.Join(result, ", ") + "]"
}

// failed 輸出每個案例的錯誤
func failed(file fs.FS, path string) {
	source, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	} // if

	testcase := []struct {
		Name    string
		Content *string
	}{}

	if err = json.Unmarshal(source, &testcase); err != nil {
		panic(err)
	} // if

	other := fstest.MapFS{}
	entry, err := fs.Glob(file, "*.json")

	if err != nil {
		panic(err)
	} // if

	for _, itor := range entry {
		if itor != "sample.json" {
			data, err := fs.ReadFile(file, itor)

			if err != nil {
				panic(err)
			} // if

			other[itor] = &fstest.MapFile{Data: data}
		} // if
	} // for

	for _, itor := range testcase {
		delete(other, "sample.json")

		if itor.Content != nil {
			other["sample.json"] = &fstest.MapFile{Data: []byte(*itor.Content)}
		} // if

		message := "接受"

		if _, err := sheeter.Load(other); err != nil {
			message = "拒絕 " + strings.ReplaceAll(err.Error(), "\n", " ")
		} // if

		fmt.Println(itor.Name + "\t" + message)
	} // for
}
