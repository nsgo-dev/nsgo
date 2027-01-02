package nsgotest_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestContrastColorsEnvironmentAndSetter(t *testing.T) {
	initial := core.ContrastColors{
		Window:        core.RGB(0x000000),
		WindowText:    core.RGB(0xffffff),
		Highlight:     core.RGB(0x1aebff),
		HighlightText: core.RGB(0x000000),
		ButtonFace:    core.RGB(0x000000),
		ButtonText:    core.RGB(0xffffff),
		DisabledText:  core.RGB(0x3ff23f),
		Link:          core.RGB(0xffff00),
	}
	var got core.ContrastColors
	var ok, dark, contrast bool
	var os core.OS
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			got, ok = cx.Env().ContrastColors()
			dark = cx.Env().Dark()
			contrast = cx.Env().IncreaseContrast()
			os = cx.Env().OS()
		})
		return core.View{}
	}, nsgotest.Environment(driver.Environment{
		OS:               driver.OSWindows,
		Dark:             true,
		IncreaseContrast: true,
		ContrastColors:   &initial,
	}))

	if !ok || got != initial {
		t.Fatalf("initial ContrastColors() = %+v, %v; want %+v, true", got, ok, initial)
	}
	if os != core.OSWindows || !dark || !contrast {
		t.Fatalf("env = os:%v dark:%v contrast:%v, want windows true true", os, dark, contrast)
	}

	next := initial
	next.Window = core.RGB(0x202020)
	next.Link = core.RGB(0x75e9fc)
	app.SetContrastColors(&next)
	if !ok || got != next {
		t.Fatalf("updated ContrastColors() = %+v, %v; want %+v, true", got, ok, next)
	}
	if os != core.OSWindows || !dark || !contrast {
		t.Fatalf("SetContrastColors disturbed other env fields: os:%v dark:%v contrast:%v", os, dark, contrast)
	}

	app.SetContrastColors(nil)
	if ok || got != (core.ContrastColors{}) {
		t.Fatalf("cleared ContrastColors() = %+v, %v; want zero, false", got, ok)
	}
	if os != core.OSWindows || !dark {
		t.Fatalf("SetContrastColors(nil) disturbed other env fields: os:%v dark:%v", os, dark)
	}
}
