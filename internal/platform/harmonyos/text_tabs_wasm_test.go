//go:build js && wasm

package harmonyos

import (
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTextEngineAndMounterEmitPositionedTabRuns(t *testing.T) {
	bridge := js.Global().Get("Object").New()
	measureFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		text := args[0].String()
		size := args[1].Float()
		charW := size * 0.5
		return fmt.Sprintf("[%g,%g]", float64(len([]rune(text)))*charW, size*1.25)
	})
	defer measureFn.Release()
	bridge.Set("measure", measureFn)

	eng := &textEngine{bridge: bridge}
	at := &driver.AttributedText{
		Text:  "a\tb",
		Style: driver.TextStyle{Font: driver.Font{Size: 10, Weight: 400}, Color: driver.RGB(0x112233), LetterSpacing: 2},
	}
	p := eng.prepare(at)
	sz := p.Measure(driver.Auto)
	// 8 * (5 + 2) + (5 + 2) = 63
	if sz.Width != 63 {
		t.Fatalf("Measure width = %v, want 63", sz.Width)
	}
	lay := p.Layout(sz)
	tl, ok := lay.(*tabLayout)
	if !ok {
		t.Fatalf("Layout type = %T, want *tabLayout", lay)
	}
	if len(tl.runs) != 2 || tl.runs[0].x != 0 || tl.runs[1].x != 56 {
		t.Fatalf("tabLayout runs = %+v, want a@0 and b@56", tl.runs)
	}

	m := &mounter{views: map[driver.NodeID]*view{3: {id: 3, kind: driver.KindText}}}
	m.item(&driver.MountBatch{}, &driver.MountItem{
		Kind: driver.ItemText,
		ID:   3,
		Text: &driver.TextContent{Text: at.Text, Style: at.Style, Layout: lay},
	})
	var ops [][]any
	if err := json.Unmarshal(m.o.bytes(), &ops); err != nil {
		t.Fatal(err)
	}
	var gotLabel, gotPlain, gotRuns string
	for _, op := range ops {
		switch op[0] {
		case "al":
			gotLabel = op[2].(string)
		case "t":
			gotPlain = op[2].(string)
		case "tr":
			gotRuns = op[2].(string)
		}
	}
	if gotLabel != "a\tb" {
		t.Errorf("spoken label = %q, want original text %q", gotLabel, "a\tb")
	}
	if gotPlain != "" {
		t.Errorf("t op plain text = %q, want empty so raw tab is never drawn", gotPlain)
	}
	if strings.Contains(gotRuns, `\t`) || strings.Contains(gotRuns, "\t") {
		t.Fatalf("tr op contains raw tab: %s", gotRuns)
	}
	var runs []textRun
	if err := json.Unmarshal([]byte(gotRuns), &runs); err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 || runs[0].X == nil || *runs[0].X != 0 || runs[1].X == nil || *runs[1].X != 56 || runs[1].LS != 2 {
		t.Fatalf("tr runs = %+v, want a@0 and b@56 with ls=2", runs)
	}
}
