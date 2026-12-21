package tui

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewStructSize(t *testing.T) {
	// Guards against embedding the batch's large value structs (ViewStyle,
	// ViewProps, InputConfig, ScrollConfig) in tui.view again.
	if got := unsafe.Sizeof(view{}); got > 512 {
		t.Errorf("tui.view size = %d B, want <= 512 B", got)
	}
}

func TestViewSharesBatchConfigs(t *testing.T) {
	tr := newTree(nil)
	style := &driver.ViewStyle{Opacity: 0.5}
	props := &driver.ViewProps{Label: "Save"}
	input := &driver.InputConfig{MaxLength: 3}
	scroll := &driver.ScrollConfig{Horizontal: true}
	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		{Kind: driver.ItemCreate, ID: 2, View: driver.KindInput},
		{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: style},
		{Kind: driver.ItemViewProps, ID: 1, ViewProps: props},
		{Kind: driver.ItemScrollConfig, ID: 1, Payload: scroll},
		{Kind: driver.ItemInput, ID: 2, Payload: input},
	}})
	v, in := tr.views[1], tr.views[2]
	if v.viewStyle() != style || v.viewProps() != props || v.scrollConfig() != scroll || in.inputConfig() != input {
		t.Fatal("a view copied the batch's style, props, scroll or input configuration")
	}
	if v.inputConfig() != &zeroInputConfig || in.scrollConfig() != &zeroScrollConfig || in.viewProps() != &driver.ZeroViewProps {
		t.Fatal("a view holds a configuration of its own for what it was not given")
	}
	if in.viewStyle() != &driver.DefaultViewStyle {
		t.Fatal("a new view does not share the default style")
	}

	tr.apply(&driver.MountBatch{Root: 1, Items: []driver.MountItem{
		{Kind: driver.ItemAccessibilityLabel, ID: 1, Value: "Saved"},
		{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Name"},
	}})
	if props.Label != "Save" || driver.ZeroViewProps.Label != "" {
		t.Fatal("a label changed the batch's or the shared zero props")
	}
	if v.viewProps().Label != "Saved" || in.viewProps().Label != "Name" {
		t.Fatalf("labels = %q, %q", v.viewProps().Label, in.viewProps().Label)
	}
}

// ownStyle and ownInput give v a style or input configuration of its own
// for a test to change in place, as ownProps does its props.
func (v *view) ownStyle() *driver.ViewStyle {
	s := *v.viewStyle()
	v.style = &s
	return v.style
}

func (v *view) ownInput() *driver.InputConfig {
	c := *v.inputConfig()
	v.input = &c
	return v.input
}
