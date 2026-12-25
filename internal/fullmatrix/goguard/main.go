// Command goguard is the go that fullmatrix.Guard puts ahead of the real one on PATH for a test binary.
package main

import "github.com/nsgo-dev/nsgo/internal/fullmatrix"

func main() { fullmatrix.RunGuard() }
