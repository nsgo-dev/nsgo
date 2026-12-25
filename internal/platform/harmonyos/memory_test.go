//go:build js && wasm

package harmonyos

import (
	"testing"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewStructSize(t *testing.T) {
	// Guards against embedding the batch's large value structs (ViewStyle,
	// ViewProps) in the mounter's views and the touch scene's nodes again.
	if got := unsafe.Sizeof(view{}); got > 512 {
		t.Errorf("harmonyos.view size = %d B, want <= 512 B", got)
	}
	if got := unsafe.Sizeof(touchNode{}); got > 256 {
		t.Errorf("harmonyos.touchNode size = %d B, want <= 256 B", got)
	}
}

func TestViewSharesBatchConfigs(t *testing.T) {
	m := &mounter{views: map[driver.NodeID]*view{}, scene: newTouchScene(nil)}
	style := &driver.ViewStyle{Opacity: 0.5}
	props := &driver.ViewProps{Label: "Save"}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemCreate, ID: 1, View: driver.KindView})
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemCreate, ID: 2, View: driver.KindView})
	if m.views[2].viewStyle() != &driver.DefaultViewStyle {
		t.Fatal("a new view does not share the default style")
	}
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemViewStyle, ID: 1, ViewStyle: style})
	m.item(&driver.MountBatch{}, &driver.MountItem{Kind: driver.ItemViewProps, ID: 1, ViewProps: props})
	if m.views[1].viewStyle() != style {
		t.Fatal("the view copied the batch's style")
	}
	n := m.scene.nodes[1]
	if n == nil || n.viewStyle() != style || n.viewProps() != props {
		t.Fatal("the touch scene copied the batch's style or props")
	}
	if m.scene.nodes[2].viewProps() != &driver.ZeroViewProps {
		t.Fatal("a node given no props holds props of its own")
	}
}
