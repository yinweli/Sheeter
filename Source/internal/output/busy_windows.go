package output

import (
	"errors"
	"syscall"
)

// busy 錯誤是否因為檔案暫時被其他程式占用
func busy(err error) bool {
	const (
		sharingViolation = syscall.Errno(32)
		lockViolation    = syscall.Errno(33)
	)

	return errors.Is(err, syscall.ERROR_ACCESS_DENIED) || errors.Is(err, sharingViolation) || errors.Is(err, lockViolation)
}
