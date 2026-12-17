//go:build linux && !android

package linux

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewStructSize(t *testing.T) {
	// Guards against re-embedding the batch's large value structs
	// (ViewStyle, ViewProps, ScrollConfig, InputConfig, ImageConfig)
	// directly inside linux.view.
	if got := unsafe.Sizeof(view{}); got > 2048 {
		t.Errorf("linux.view size = %d B, want <= 2048 B", got)
	}
}

func TestViewSharesBatchConfigs(t *testing.T) {
	v := &view{style: &driver.DefaultViewStyle, props: &driver.ZeroViewProps}
	style := &driver.ViewStyle{Opacity: 0.5}
	props := &driver.ViewProps{Label: "Save"}
	scroll := &driver.ScrollConfig{Horizontal: true}
	v.style, v.props, v.scroll = style, props, scroll
	if v.viewStyle() != style || v.viewProps() != props || v.scrollConfig() != scroll {
		t.Fatal("view copied the batch's style, props or scroll configuration")
	}
	if v.inputConfig() != &zeroInputConfig || v.imageConfig() != &zeroImageConfig {
		t.Fatal("a view no input or image configured holds a configuration of its own")
	}

	v.ownStyle().Hidden = true
	v.ownProps().Label = "Saved"
	if style.Hidden || props.Label != "Save" {
		t.Fatal("changing a view's style or props in place changed the batch's")
	}
	if !v.viewStyle().Hidden || v.viewStyle().Opacity != 0.5 || v.viewProps().Label != "Saved" {
		t.Fatalf("own copies = %+v, %+v", *v.viewStyle(), *v.viewProps())
	}
	if driver.DefaultViewStyle.Hidden || driver.ZeroViewProps.Label != "" {
		t.Fatal("a view changed the shared default style or props")
	}
}

// ownScroll, ownInput and ownImage give v a configuration of its own for a
// test to change in place, as ownStyle does its style.
func (v *view) ownScroll() *driver.ScrollConfig {
	c := *v.scrollConfig()
	v.scroll = &c
	return v.scroll
}

func (v *view) ownInput() *driver.InputConfig {
	c := *v.inputConfig()
	v.input = &c
	return v.input
}

func (v *view) ownImage() *driver.ImageConfig {
	c := *v.imageConfig()
	v.image = &c
	return v.image
}
