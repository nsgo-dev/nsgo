//go:build android && nsgotest

package android

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// A canvas whose elements are hidden (core.Canvas.ElementsHidden) stays unimportant to TalkBack and offers no virtual views for its CanvasNodes, as each redraw that changes how many nodes it has once made it important again; a labelled canvas offers them (#5408).
func TestCanvasElementsHiddenNative(t *testing.T) {
	ready := make(chan *core.Scope, 1)
	var count *core.Signal[int]
	window, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		ready <- cx
		count = core.NewSignal(cx, 1)
		scene := func(d *core.Drawing, _ core.Size) {
			for i := range count.Get() {
				d.Node(core.CanvasNode{ID: "door" + strconv.Itoa(i), Bounds: core.Bounds{Origin: core.Point{X: core.Points(30 * i)}, Size: core.Size{Width: 20, Height: 20}}, Role: core.RoleButton, Label: "Door"})
			}
		}
		size := core.Style{Width: core.Pt(200), Height: core.Pt(100)}
		return core.View{Children: []core.Node{
			core.Canvas{TestID: "scene", ElementsHidden: true, Label: "Stage", Style: size, Draw: scene},
			core.Canvas{TestID: "chart", Label: "Sales", Style: size, Draw: scene},
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := window.(*testSurface)
	defer s.s.engine.Close()
	cx := <-ready
	s.Sync()
	type access struct {
		Important    bool
		VirtualViews int
	}
	state := func(testID string) (access, string) {
		metrics, err := s.ask(map[string]any{"op": "view-metrics", "testID": testID})
		var views []access
		if err != nil || json.Unmarshal([]byte(metrics), &views) != nil || len(views) != 1 {
			return access{VirtualViews: -1}, metrics
		}
		return views[0], metrics
	}
	for _, nodes := range []int{1, 2} {
		if nodes != 1 {
			cx.Post(func() { count.Set(nodes) })
			s.Sync()
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			if got, _ := state("chart"); got.Important && got.VirtualViews == nodes {
				break
			}
			if time.Now().After(deadline) {
				_, metrics := state("chart")
				t.Fatalf("%d nodes: the labelled canvas offers no virtual view for each node: %s", nodes, metrics)
			}
			time.Sleep(20 * time.Millisecond)
		}
		if got, metrics := state("scene"); got.Important || got.VirtualViews != 0 {
			t.Errorf("%d nodes: the hidden canvas reaches TalkBack: %s", nodes, metrics)
		}
	}
}
