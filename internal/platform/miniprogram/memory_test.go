package miniprogram

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewStructSize(t *testing.T) {
	// Guards against embedding the batch's large value structs (ViewStyle,
	// ViewProps, ScrollBehavior) in miniprogram.view again.
	if got := unsafe.Sizeof(view{}); got > 640 {
		t.Errorf("miniprogram.view size = %d B, want <= 640 B", got)
	}
}

func TestViewSharesBatchConfigs(t *testing.T) {
	m, _ := mounted()
	style := &driver.ViewStyle{Opacity: 0.5}
	props := &driver.ViewProps{Label: "Save"}
	scroll := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{Paging: true}}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemCreate, ID: 4, View: driver.KindScroll},
		{Kind: driver.ItemViewStyle, ID: 2, ViewStyle: style},
		{Kind: driver.ItemViewProps, ID: 2, ViewProps: props},
		{Kind: driver.ItemScrollConfig, ID: 4, Payload: scroll},
	}})
	v, sc := m.view(2), m.view(4)
	if v.viewStyle() != style || v.viewProps() != props || sc.scrollConfig() != scroll {
		t.Fatal("a view copied the batch's style, props or scroll configuration")
	}
	if sc.viewStyle() != &driver.DefaultViewStyle || sc.viewProps() != &driver.ZeroViewProps || v.scrollConfig() != &zeroScrollConfig {
		t.Fatal("a view holds a configuration of its own for what it was not given")
	}
	m.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemAccessibilityLabel, ID: 2, Value: "Saved"},
		{Kind: driver.ItemAccessibilityLabel, ID: 4, Value: "List"},
	}})
	if props.Label != "Save" || driver.ZeroViewProps.Label != "" {
		t.Fatal("a label changed the batch's or the shared zero props")
	}
	if v.viewProps().Label != "Saved" || sc.viewProps().Label != "List" {
		t.Fatalf("labels = %q, %q", v.viewProps().Label, sc.viewProps().Label)
	}
}
