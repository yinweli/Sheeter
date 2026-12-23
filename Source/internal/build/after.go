package build

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/config"
)

// After 執行設定檔的後續檢查; 沒有設定時不做任何事
func After(ctx context.Context, config *config.Config, stdout, stderr io.Writer) error {
	if len(config.After) == 0 {
		return nil
	} // if

	name := config.After[0]
	path := name

	if strings.ContainsAny(path, `/\`) { // 包含路徑時以設定檔所在的目錄為準
		path = filepath.FromSlash(strings.ReplaceAll(path, `\`, "/"))

		if filepath.IsAbs(path) == false {
			path = filepath.Join(config.Directory, path)
		} // if
	} // if

	path, err := find(path)

	if err != nil {
		return err
	} // if

	command := exec.CommandContext(ctx, path, config.After[1:]...)
	command.Dir = config.Directory
	command.Stdout, command.Stderr = stdout, stderr
	err = command.Run()

	if err == nil {
		return nil
	} // if

	var exit *exec.ExitError

	if errors.As(err, &exit) && exit.ExitCode() >= 0 {
		return fmt.Errorf("結束碼 %d", exit.ExitCode())
	} // if

	return fmt.Errorf("無法執行 %s（%w）", name, err)
}

var errScript = errors.New("不支援 .bat 與 .cmd，請直接指定要執行的程式")

// script 是否為批次檔; Windows 會把它交給命令列直譯器, 參數中的 > 與 & 等符號會有特殊意義
func script(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".bat" || ext == ".cmd"
}

// find 找出要執行的程式; 只寫名稱時從 PATH 尋找
func find(name string) (path string, err error) {
	if script(name) { // 先判斷, 各平台的訊息才會相同
		return "", errScript
	} // if

	path, err = exec.LookPath(name)

	if errors.Is(err, exec.ErrDot) { // Windows 會先找目前目錄, 所以改為逐一尋找 PATH 的目錄
		path, err = "", nil

		for _, itor := range filepath.SplitList(os.Getenv("PATH")) {
			if filepath.IsAbs(itor) == false {
				continue
			} // if

			if path, err = exec.LookPath(filepath.Join(itor, name)); err == nil {
				break
			} // if
		} // for

		if path == "" {
			err = cmp.Or(err, exec.ErrNotFound)
		} // if
	} // if

	if err != nil {
		return "", fmt.Errorf("無法執行 %s（%w）", name, err)
	} // if

	if script(path) { // 只寫名稱時, Windows 可能找到批次檔
		return "", errScript
	} // if

	return path, nil
}
