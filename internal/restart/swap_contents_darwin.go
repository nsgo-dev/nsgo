//go:build darwin && !ios

package restart

import (
	"errors"

	"golang.org/x/sys/unix"
)

func platformSwapPath(a, b string) error {
	err := unix.RenamexNp(a, b, unix.RENAME_SWAP)
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.ENOSYS) {
		return errSwapUnsupported
	}
	return err
}
