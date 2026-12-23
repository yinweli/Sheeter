// Package output 比較, 寫入與清理輸出目錄的檔案
package output

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/yinweli/Sheeter/v4/Source/internal/render"
)

const (
	manifest = ".sheeter" // 清單的檔名, 記錄 Sheeter 在這個目錄產生的檔案
	retry    = 20         // 取代檔案失敗時的重試次數
	interval = 25 * time.Millisecond
)

// Change 輸出目錄需要的改變
type Change struct {
	Directory string            // 輸出目錄
	Write     []string          // 要寫入的檔名, 已排序
	Delete    []string          // 要刪除的檔名, 已排序
	content   map[string][]byte // 要寫入的內容
	claim     []byte            // 寫入前先更新的清單, 包含舊的與這次的檔名; 沒有新的檔名時是 nil
}

// Compare 比較輸出目錄與檔案; CRLF 視為 LF, 因為 Git 在 Windows 上可能轉換換行
func Compare(directory string, file []render.File) (change *Change, err error) {
	return compare(directory, file, equal)
}

// Prepare 準備寫入輸出目錄, 還不會改變任何檔案
func Prepare(directory string, file []render.File) (change *Change, err error) {
	return compare(directory, file, bytes.Equal)
}

// Empty 是否沒有改變
func (this *Change) Empty() bool {
	return len(this.Write) == 0 && len(this.Delete) == 0
}

// Apply 寫入輸出目錄; 先寫完所有的暫存檔才開始取代, 避免留下寫到一半的內容
func (this *Change) Apply() error {
	if this.Empty() {
		return nil
	} // if

	if err := os.MkdirAll(this.Directory, 0o755); err != nil {
		return fmt.Errorf("無法建立輸出目錄（%w）", err)
	} // if

	temp := map[string]string{} // 檔名對應的暫存檔

	defer func() {
		for _, v := range temp {
			_ = os.Remove(v)
		} // for
	}()

	for _, itor := range this.Write {
		path, err := this.temp(this.content[itor])

		if path != "" {
			temp[itor] = path
		} // if

		if err != nil {
			return fmt.Errorf("無法寫入 %s（%w）", itor, err)
		} // if
	} // for

	// 先在清單記錄新的檔名, 中途失敗時, 下一次才知道這些檔案是 Sheeter 產生的
	if this.claim != nil {
		path, err := this.temp(this.claim)

		if err == nil {
			err = repeat(func() error { return os.Rename(path, filepath.Join(this.Directory, manifest)) })
		} // if

		if err != nil {
			_ = os.Remove(path)
			return fmt.Errorf("無法寫入 %s，可能是唯讀或正被其他程式使用（%w）", manifest, err)
		} // if
	} // if

	// 先刪除再取代, 只有大小寫不同的檔名才會換成新的
	for _, itor := range this.Delete {
		if err := repeat(func() error { return os.Remove(filepath.Join(this.Directory, itor)) }); err != nil && errors.Is(err, fs.ErrNotExist) == false {
			return fmt.Errorf("無法刪除 %s（%w）", itor, err)
		} // if
	} // for

	// 清單最後才更新, 中途失敗時仍然記得舊的檔案
	for _, itor := range append(slices.DeleteFunc(slices.Clone(this.Write), func(name string) bool { return name == manifest }), manifest) {
		path, ok := temp[itor]

		if ok == false {
			continue
		} // if

		if err := repeat(func() error { return os.Rename(path, filepath.Join(this.Directory, itor)) }); err != nil {
			return fmt.Errorf("無法寫入 %s，可能是唯讀或正被其他程式使用（%w）", itor, err)
		} // if

		delete(temp, itor)
	} // for

	return nil
}

// temp 寫入暫存檔
func (this *Change) temp(content []byte) (path string, err error) {
	file, err := os.CreateTemp(this.Directory, manifest+"-*.tmp")

	if err != nil {
		return "", err
	} // if

	_, err = file.Write(content)
	err = errors.Join(err, file.Close())

	if err == nil {
		err = os.Chmod(file.Name(), 0o644) // 暫存檔預設只有自己能讀取
	} // if

	return file.Name(), err
}

// repeat 執行到成功為止; Windows 上防毒軟體或其他程式可能短暫占用檔案
func repeat(run func() error) error {
	err := run()

	for i := 0; i < retry && busy(err); i++ {
		time.Sleep(interval)
		err = run()
	} // for

	return err
}

// read 讀取檔案
func read(path string) (data []byte, err error) {
	err = repeat(func() (err error) {
		data, err = os.ReadFile(path)
		return err
	})
	return data, err
}

// compare 比較輸出目錄與檔案; same 判斷磁碟上的內容是否相同
func compare(directory string, file []render.File, same func(disk, content []byte) bool) (change *Change, err error) {
	disk, err := list(directory)

	if err != nil {
		return nil, err
	} // if

	owned, err := readManifest(directory)

	if err != nil {
		return nil, err
	} // if

	change = &Change{Directory: directory, content: map[string][]byte{}}
	name, other := []string{}, []string{} // 這次的檔名, 不是 Sheeter 產生的檔名

	for _, itor := range file {
		name = append(name, itor.Name)

		if slices.Contains(disk, itor.Name) {
			data, err := read(filepath.Join(directory, itor.Name))

			if err != nil {
				return nil, fmt.Errorf("無法讀取 %s（%w）", itor.Name, err)
			} // if

			if same(data, itor.Content) {
				continue
			} // if

			if own(owned, disk, itor.Name) == false && equal(data, itor.Content) == false {
				other = append(other, itor.Name)
			} // if
		} else {
			for _, v := range disk {
				if strings.EqualFold(v, itor.Name) && own(owned, disk, v) == false {
					other = append(other, v)
				} // if
			} // for
		} // if

		change.Write = append(change.Write, itor.Name)
		change.content[itor.Name] = itor.Content
	} // for

	if len(other) > 0 {
		slices.Sort(other)
		issue := []error{}

		for _, itor := range other {
			issue = append(issue, fmt.Errorf("%s 已經存在，而且不是 Sheeter 產生的，請先移走", itor))
		} // for

		return nil, errors.Join(issue...)
	} // if

	for _, itor := range disk {
		if slices.Contains(name, itor) || own(owned, disk, itor) == false {
			continue
		} // if

		if slices.Contains(owned, itor) == false && contain(name, itor) == false && insensitive(directory, itor) == false {
			continue
		} // if

		if info, err := os.Lstat(filepath.Join(directory, itor)); err == nil && info.IsDir() { // Sheeter 不會產生目錄
			continue
		} // if

		change.Delete = append(change.Delete, itor)
	} // for

	content := text(name)
	data, err := read(filepath.Join(directory, manifest))

	if err != nil || same(data, content) == false {
		change.Write = append(change.Write, manifest)
		change.content[manifest] = content
	} // if

	if slices.ContainsFunc(name, func(itor string) bool { return slices.Contains(owned, itor) == false }) {
		change.claim = text(append(name, owned...))
	} // if

	slices.Sort(change.Write)
	slices.Sort(change.Delete)
	return change, nil
}

// equal 內容是否相同; CRLF 視為 LF
func equal(disk, content []byte) bool {
	return bytes.Equal(bytes.ReplaceAll(disk, []byte("\r\n"), []byte("\n")), content)
}

// text 產生清單的內容
func text(name []string) []byte {
	name = slices.Clone(name)
	slices.Sort(name)
	return []byte(strings.Join(slices.Compact(name), "\n") + "\n")
}

// list 列出目錄的內容; 目錄不存在時是空的
func list(directory string) (name []string, err error) {
	// Windows 讀取檔案當成目錄時, 錯誤與目錄不存在相同, 所以先判斷
	if info, err := os.Stat(directory); err == nil && info.IsDir() == false {
		return nil, errors.New("無法讀取輸出目錄，它是一個檔案")
	} // if

	entry, err := os.ReadDir(directory)

	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} // if

	if err != nil {
		return nil, fmt.Errorf("無法讀取輸出目錄（%w）", err)
	} // if

	for _, itor := range entry {
		if itor.Name() != manifest {
			name = append(name, itor.Name())
		} // if
	} // for

	return name, nil
}

// readManifest 讀取清單
func readManifest(directory string) (name []string, err error) {
	data, err := read(filepath.Join(directory, manifest))

	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} // if

	if err != nil {
		return nil, fmt.Errorf("無法讀取 %s（%w）", manifest, err)
	} // if

	for itor := range strings.Lines(strings.TrimPrefix(string(data), "\uFEFF")) {
		itor = strings.TrimSpace(itor)

		if itor == "" {
			continue
		} // if

		if strings.ContainsAny(itor, `/\:`) || itor == "." || itor == ".." {
			return nil, fmt.Errorf("%s 只能包含檔名，但是有「%s」", manifest, itor)
		} // if

		name = append(name, itor)
	} // for

	return name, nil
}

// own 磁碟上的檔案是否為 Sheeter 產生的; 只有大小寫不同時也算, 除非清單中的檔案另外存在
func own(owned, disk []string, name string) bool {
	return slices.Contains(owned, name) || slices.ContainsFunc(owned, func(itor string) bool {
		return strings.EqualFold(itor, name) && slices.Contains(disk, itor) == false
	})
}

// contain 是否包含檔名, 不分大小寫
func contain(list []string, name string) bool {
	return slices.ContainsFunc(list, func(itor string) bool { return strings.EqualFold(itor, name) })
}

// insensitive 目錄的檔名是否不分大小寫
func insensitive(directory, name string) bool {
	left, err := os.Stat(filepath.Join(directory, strings.ToLower(name)))

	if err != nil {
		return false
	} // if

	right, err := os.Stat(filepath.Join(directory, strings.ToUpper(name)))
	return err == nil && os.SameFile(left, right)
}
