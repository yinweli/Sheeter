//go:build !windows

package output

// busy 錯誤是否因為檔案暫時被其他程式占用; 只有 Windows 會發生
func busy(error) bool {
	return false
}
