//go:build linux && !android

package linux

import (
	"fmt"
	"os"
	"time"
)

// diagStall asks the workflow's watcher to attach gdb to this process and print every thread's C frames.
func diagStall() {
	name := fmt.Sprintf("/tmp/diag/stall.%d.%d", os.Getpid(), time.Now().UnixNano())
	os.MkdirAll("/tmp/diag", 0o755)
	os.WriteFile(name, nil, 0o644)
}
