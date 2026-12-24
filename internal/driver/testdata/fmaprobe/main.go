// Command fmaprobe calls the driver's color helpers from functions of its own, for TestColorHelpersEmitNoFusedMultiplyAdd to disassemble: the helpers small enough to inline, inlined here as into any app's code, and the others linked whole.
package main

import (
	"fmt"
	"os"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

//go:noinline
func probeRGBA(hex uint32, alpha float32) driver.Color { return driver.RGBA(hex, alpha) }

//go:noinline
func probeFaded(c driver.Color, f float32) driver.Color { return c.Faded(f) }

//go:noinline
func probeWithAlpha(c driver.Color, a float32) driver.Color { return c.WithAlpha(a) }

//go:noinline
func probeMix(c, other driver.Color, t float32) driver.Color { return c.Mix(other, t) }

func main() {
	f := float32(len(os.Args)) / 3
	c := probeRGBA(0x336699, f)
	fmt.Println(c, probeFaded(c, f), probeWithAlpha(c, f), probeMix(c, driver.RGB(0xffffff), f),
		driver.MixColors(c, driver.RGB(0xffffff), f, driver.ColorSpaceSRGB),
		driver.ResolveColor(driver.CurrentColor.Faded(f).WithAlpha(f), c, nil))
}
