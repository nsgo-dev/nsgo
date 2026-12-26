// Command fmaprobe calls the driver's color helpers, its keyframe animations and easing curves, and the color-space conversions from functions of its own, for TestColorHelpersEmitNoFusedMultiplyAdd to disassemble: the helpers small enough to inline, inlined here as into any app's code, and the others linked whole.
package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nsgo-dev/nsgo/internal/colorspace"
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

//go:noinline
func probeLinearize(c float64) float64 { return colorspace.Linearize(c) }

//go:noinline
func probeDelinearize(c float64) float64 { return colorspace.Delinearize(c) }

//go:noinline
func probeLuminance(c colorspace.RGB) float64 { return c.Luminance() }

//go:noinline
func probeOKLab(c colorspace.RGB) colorspace.Lab { return c.OKLab() }

//go:noinline
func probeLabRGB(c colorspace.Lab) colorspace.RGB { return c.RGB() }

//go:noinline
func probeLCh(c colorspace.Lab) colorspace.LCh { return c.LCh() }

//go:noinline
func probeLChLab(c colorspace.LCh) colorspace.Lab { return c.Lab() }

//go:noinline
func probeLChRGB(c colorspace.LCh) colorspace.RGB { return c.RGB() }

//go:noinline
func probeHCT(c colorspace.RGB) colorspace.HCT { return c.HCT() }

//go:noinline
func probeHCTRGB(c colorspace.HCT) colorspace.RGB { return c.RGB() }

//go:noinline
func probeLstar(y float64) (float64, float64) {
	return colorspace.LstarFromY(y), colorspace.YFromLstar(y)
}

//go:noinline
func probeKeyframe(a driver.KeyframeAnimation, t time.Duration) (driver.Keyframe, bool) {
	return a.At(t)
}

//go:noinline
func probeCurve(c driver.Curve, x float64) float64 { return c.At(x) }

func main() {
	f := float32(len(os.Args)) / 3
	c := probeRGBA(0x336699, f)
	fmt.Println(c, probeFaded(c, f), probeWithAlpha(c, f), probeMix(c, driver.RGB(0xffffff), f),
		driver.MixColors(c, driver.RGB(0xffffff), f, driver.ColorSpaceSRGB),
		driver.ResolveColor(driver.CurrentColor.Faded(f).WithAlpha(f), c, nil))
	v := float64(f)
	rgb := colorspace.RGB{v, v / 2, v / 3}
	lab := probeOKLab(rgb)
	lch := probeLCh(lab)
	hct := probeHCT(rgb)
	fmt.Println(probeLinearize(v), probeDelinearize(v), probeLuminance(rgb), probeLabRGB(lab), probeLChLab(lch), probeLChRGB(lch), probeHCTRGB(hct))
	fmt.Println(probeLstar(v * 100))
	fmt.Println(probeKeyframe(driver.KeyframeAnimation{Keyframes: driver.KeyframesBounce}, time.Duration(v*float64(time.Second))))
	fmt.Println(probeCurve(driver.EaseInOut, v))
	fmt.Println((&driver.Gradient{Stops: []driver.ColorStop{{Color: c}, {Color: driver.RGB(0xffffff)}}}).Paint(driver.Size{Width: 10, Height: 10}))
}
