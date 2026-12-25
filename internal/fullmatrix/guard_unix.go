//go:build unix

package fullmatrix

import (
	"fmt"
	"os"
	"syscall"
)

const exeSuffix = ""

// runGo becomes the real go, so signals and a kill reach it as they would without the guard.
func runGo(real string, args []string) int {
	err := syscall.Exec(real, append([]string{real}, args...), os.Environ())
	fmt.Fprintln(os.Stderr, "fullmatrix:", err)
	return 1
}
