//go:build !(darwin && !ios) && !(linux && !android) && !windows

package systrash

import (
	"errors"
	"fmt"
)

const supported = false

var errUnsupported = fmt.Errorf("desktop: moving a file to the trash is not supported on this platform: %w", errors.ErrUnsupported)

func move(string) (string, error) { return "", errUnsupported }
