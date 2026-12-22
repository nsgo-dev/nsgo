package watchos

import (
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestViewStructSize(t *testing.T) {
	// Guards against embedding the batch's large value structs (ViewStyle,
	// ViewProps, ScrollConfig) in watchNode, which every watchOS view
	// holds, again.
	if got := unsafe.Sizeof(watchNode{}); got > 768 {
		t.Errorf("watchos.watchNode size = %d B, want <= 768 B", got)
	}
}

func TestViewSharesBatchConfigs(t *testing.T) {
	t0 := time.Unix(100, 0)
	var tr watchTree
	tr.epoch = t0
	n := tr.createNode(driver.KindView, 1)
	if n.viewStyle() != &driver.DefaultViewStyle || n.viewProps() != &driver.ZeroViewProps || n.scrollConfig() != &zeroScrollConfig {
		t.Fatal("a new node holds configurations of its own")
	}
	style := &driver.ViewStyle{Opacity: 0.5}
	tr.setNodeStyle(n, style, t0, false)
	if n.viewStyle() != style {
		t.Fatal("the node copied the batch's style")
	}
	n.ownStyle().Hidden = true
	n.ownProps().Label = "Saved"
	if style.Hidden || driver.DefaultViewStyle.Hidden || driver.ZeroViewProps.Label != "" {
		t.Fatal("changing a node's style or props in place changed the batch's or the shared ones")
	}
}

func TestBoxIsKeptOnlyForNodesThatPaint(t *testing.T) {
	plain, filled := driver.DefaultViewStyle, driver.DefaultViewStyle
	filled.Background = driver.RGB(0xff0000)
	if paints(&plain) {
		t.Fatal("the default style paints a box")
	}
	if back, front := boxOps(&plain, 10, 10); len(back) > 0 || len(front) > 0 {
		t.Fatal("a style that paints nothing draws a box")
	}
	if !paints(&filled) {
		t.Fatal("a background does not paint")
	}
}
