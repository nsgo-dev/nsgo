//go:build !unix && !windows

package fullmatrix

const exeSuffix = ""

func runGo(real string, args []string) int { return runChild(real, args) }
