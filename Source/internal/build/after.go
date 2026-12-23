package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/yinweli/Sheeter/v4/Source/internal/config"
)

// After 執行設定檔的後續檢查; 沒有設定時不做任何事
func After(config *config.Config, stdout, stderr io.Writer) error {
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

	command := exec.CommandContext(context.Background(), path, config.After[1:]...)
	command.Dir = config.Directory
	command.Stdout, command.Stderr = stdout, stderr
	err := command.Run()

	if err == nil {
		return nil
	} // if

	var exit *exec.ExitError

	if errors.As(err, &exit) && exit.ExitCode() >= 0 {
		return fmt.Errorf("結束碼 %d", exit.ExitCode())
	} // if

	return fmt.Errorf("無法執行 %s（%w）", name, err)
}
