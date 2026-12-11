//go:build windows && nsgo_noglass

package windows

import "github.com/nsgo-dev/nsgo/internal/driver"

type glassProgram struct{}

type glassView struct{}

func (*glassView) release() {}

func (*glassView) cached() bool { return false }

func (*glassView) invalidate() {}

func (*painter) drawGlass(*view, *driver.ViewStyle, *box, matrix) bool { return false }
