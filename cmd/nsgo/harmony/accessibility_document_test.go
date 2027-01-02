package harmony

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/evanw/esbuild/pkg/api"
	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAccessibilityDocumentPiecesMatchesDriver runs AccessibilityDocument.ets
// in the JS VM and verifies that documentPieces matches
// driver.AccessibilityDocument.Pieces across single runs, multi-run merges,
// surrogate pairs, carets between runs, empty runs, and unmapped breaks.
func TestAccessibilityDocumentPiecesMatchesDriver(t *testing.T) {
	source, err := templates.ReadFile("templates/entry/src/main/ets/pages/AccessibilityDocument.ets")
	if err != nil {
		t.Fatal(err)
	}
	js := api.Transform(string(source), api.TransformOptions{
		Loader:     api.LoaderTS,
		Format:     api.FormatIIFE,
		GlobalName: "a11yDoc",
	})
	if len(js.Errors) > 0 {
		t.Fatal(js.Errors)
	}
	vm := jsvm.New()
	if _, err := vm.RunString(string(js.Code)); err != nil {
		t.Fatal(err)
	}

	doc := driver.AccessibilityDocument{
		Text:      "🚲 @Alice\n\nend",
		Selection: driver.TextRange{Start: 3, End: 9},
		Runs: []driver.AccessibilityRun{
			{Start: 0, End: 3, View: 10, From: 0, To: 3},
			{Start: 3, End: 9, View: 10, From: 3, To: 9},
			{Start: 10, End: 10, View: 11, From: 0, To: 0},
			{Start: 11, End: 14, View: 12, From: 2, To: 5},
			// Non-1:1 atomic replacement run (e.g. inline badge).
			{Start: 14, End: 16, View: 13, From: 0, To: 1},
		},
	}
	var flat []int
	for _, r := range doc.Runs {
		flat = append(flat, r.Start, r.End, int(r.View), r.From, r.To)
	}
	payload, err := json.Marshal(struct {
		T string `json:"t"`
		S int    `json:"s"`
		E int    `json:"e"`
		R []int  `json:"r"`
	}{T: doc.Text + "XX", S: 3, E: 9, R: flat})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`var parsed = a11yDoc.parseAccessibilityDoc(` + jsonQuote(string(payload)) + `);`); err != nil {
		t.Fatal(err)
	}

	for _, r := range []driver.TextRange{
		{Start: 0, End: 0},
		{Start: 3, End: 3},
		{Start: 9, End: 9},
		{Start: 10, End: 10},
		{Start: 0, End: 9},
		{Start: 9, End: 0},
		{Start: 2, End: 13},
		{Start: 9, End: 10},
		{Start: 14, End: 15},
		{Start: 15, End: 15},
		{Start: 14, End: 16},
	} {
		want := doc.Pieces(r)
		val, err := vm.RunString(`JSON.stringify(a11yDoc.documentPieces(parsed, ` + itoa(r.Start) + `, ` + itoa(r.End) + `))`)
		if err != nil {
			t.Fatalf("range %+v: %v", r, err)
		}
		var raw []struct {
			View int `json:"view"`
			From int `json:"from"`
			To   int `json:"to"`
		}
		if err := json.Unmarshal([]byte(val.String()), &raw); err != nil {
			t.Fatalf("range %+v unmarshal %s: %v", r, val.String(), err)
		}
		got := make([]driver.AccessibilityPiece, len(raw))
		for i, p := range raw {
			got[i] = driver.AccessibilityPiece{View: driver.NodeID(p.View), From: p.From, To: p.To}
		}
		if !slices.Equal(got, want) {
			t.Errorf("range %+v: got %+v, want %+v", r, got, want)
		}
	}
}

// TestAccessibilityDocumentParseClamping verifies parseAccessibilityDoc handles
// empty/malformed strings and clamps/orders UTF-16 selection endpoints.
func TestAccessibilityDocumentParseClamping(t *testing.T) {
	source, err := templates.ReadFile("templates/entry/src/main/ets/pages/AccessibilityDocument.ets")
	if err != nil {
		t.Fatal(err)
	}
	js := api.Transform(string(source), api.TransformOptions{
		Loader:     api.LoaderTS,
		Format:     api.FormatIIFE,
		GlobalName: "a11yDoc",
	})
	if len(js.Errors) > 0 {
		t.Fatal(js.Errors)
	}
	vm := jsvm.New()
	if _, err := vm.RunString(string(js.Code)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, expr string
	}{
		{"empty returns undefined", `a11yDoc.parseAccessibilityDoc('') === undefined`},
		{"invalid JSON returns undefined", `a11yDoc.parseAccessibilityDoc('{bad') === undefined`},
		{"reversed and out-of-range selection clamps", `JSON.stringify(a11yDoc.parseAccessibilityDoc('{"t":"hello","s":99,"e":-2}')) === '{"t":"hello","s":0,"e":5}'`},
		{"preserves runs", `JSON.stringify(a11yDoc.parseAccessibilityDoc('{"t":"ab","s":1,"e":2,"r":[0,2,7,0,2]}')) === '{"t":"ab","s":1,"e":2,"r":[0,2,7,0,2]}'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res, err := vm.RunString(tc.expr)
			if err != nil || !res.ToBoolean() {
				t.Fatalf("%s: res=%v err=%v", tc.expr, res, err)
			}
		})
	}
}

// TestRendererAccessibilityDocumentLifecycleAndBounds runs Index.ets's own
// VNode, Tree and Renderer over arkStub to verify TextArea mounting, selection
// updates, hidden-sink editor sizing, edit/selection round-trips, document
// clearing, and per-range / per-character bounds resolution.
func TestRendererAccessibilityDocumentLifecycleAndBounds(t *testing.T) {
	for _, tc := range []struct {
		name, script, want string
	}{
		{
			"doc op mounts TextArea with full text, selection, and editor host bounds",
			`const inp = (id) => ['in',id,'',16,400,'#000','',false,false,0,0,1,20,false,false,0,0,0,0,false,'',false,0,0,0,0,false,'',''];
			const doc1 = JSON.stringify({t:'first\nsecond', s:6, e:12, r:[0,5,10,0,5,6,12,11,0,6]});
			batch(...view(1,0,0,0,400,800), ...view(2,1,20,40,300,200), ...view(3,2,5,8,1,20,false,3), inp(3), ['doc',3,doc1]);
			flushTimers();
			const n = renderer.nodes.get(3);
			const ctrl = renderer.areaControllers.get(3);
			JSON.stringify({
				type: n.type,
				text: n.inits[n.inits.length - 1][0].text,
				sel: ctrl.selections,
				w: n.attrs.width,
				h: n.attrs.height,
				pos: n.attrs.position,
				hit: n.attrs.hitTestBehavior
			})`,
			`{"type":"TextArea","text":"first\nsecond","sel":[[6,12,{"menuPolicy":"HIDE"}]],"w":300,"h":200,"pos":{"x":0,"y":0},"hit":"None"}`,
		},
		{
			"collapsed doc selection places caret and updates in place without recreating TextArea",
			`const inp = (id) => ['in',id,'',16,400,'#000','',false,false,0,0,1,20,false,false,0,0,0,0,false,'',false,0,0,0,0,false,'',''];
			batch(...view(1,0,0,0,400,800), ...view(2,1,0,0,300,200), ...view(3,2,0,0,1,20,false,3), inp(3), ['doc',3,JSON.stringify({t:'ab\ncd', s:2, e:2})]);
			flushTimers();
			const firstNode = renderer.nodes.get(3);
			batch(['doc',3,JSON.stringify({t:'ab!\ncd', s:3, e:5})]);
			flushTimers();
			const sameNode = renderer.nodes.get(3) === firstNode;
			const ctrl = renderer.areaControllers.get(3);
			JSON.stringify({same: sameNode, carets: ctrl.carets, sels: ctrl.selections, text: firstNode.inits[firstNode.inits.length - 1][0].text})`,
			`{"same":true,"carets":[2],"sels":[[3,5,{"menuPolicy":"HIDE"}]],"text":"ab!\ncd"}`,
		},
		{
			"clearing doc switches back to TextInput and restores value",
			`const inp = (id) => ['in',id,'',16,400,'#000','',false,false,0,0,100,40,false,false,0,0,0,0,false,'',false,0,0,0,0,false,'',''];
			batch(...view(1,0,0,0,400,800), ...view(2,1,0,0,100,40,false,3), inp(2), ['iv',2,'sink'], ['doc',2,JSON.stringify({t:'full doc', s:0, e:4})]);
			const t1 = renderer.nodes.get(2).type;
			batch(['doc',2,''], ['iv',2,'sink']);
			const n2 = renderer.nodes.get(2);
			JSON.stringify({t1: t1, t2: n2.type, text: n2.inits[n2.inits.length - 1][0].text, isDoc: renderer.docInputs.has(2)})`,
			`{"t1":"TextArea","t2":"TextInput","text":"sink","isDoc":false}`,
		},
		{
			"programmatic selection suppresses echo while user selection and edits dispatch to host",
			`const inp = (id) => ['in',id,'',16,400,'#000','',false,false,0,0,1,20,false,false,0,0,0,0,false,'',false,0,0,0,0,false,'',''];
			batch(...view(1,0,0,0,400,800), ...view(2,1,0,0,300,200), ...view(3,2,0,0,1,20,false,3), inp(3), ['doc',3,JSON.stringify({t:'hello\nworld', s:6, e:11})]);
			flushTimers();
			sent.length = 0;
			const n = renderer.nodes.get(3);
			// Echo of programmatic selection is ignored.
			n.handlers.onTextSelectionChange(6, 11);
			// User moves selection: forwarded.
			n.handlers.onTextSelectionChange(7, 9);
			// Echo of current text is ignored; real edit is forwarded.
			n.handlers.onChange('hello\nworld');
			n.handlers.onChange('hello\nworld!');
			JSON.stringify(sent)`,
			`[["selection",3,7,9,""],["input",3,0,0,"hello\nworld!"]]`,
		},
		{
			"documentRangeBounds and documentCharBounds resolve plain Text, SpanText, non-text views, carets, and host fallback",
			`const inp = (id) => ['in',id,'',16,400,'#000','',false,false,0,0,1,20,false,false,0,0,0,0,false,'',false,0,0,0,0,false,'',''];
			const doc = JSON.stringify({
				t: 'hi\nwo*',
				s: 0, e: 2,
				r: [
					0, 2, 10, 0, 2,
					3, 5, 11, 0, 2,
					5, 6, 12, 0, 1
				]
			});
			batch(
				...view(1,0,0,0,400,800),
				...view(2,1,10,20,300,200),
				...view(3,2,0,0,1,20,false,3), inp(3), ['doc',3,doc],
				...view(10,2,4,10,100,20,false,2), ['t',10,'hi',16,400,false,'','#000',0,0,0,0],
				...view(11,2,4,34,100,20,false,2), ['t',11,'wo',16,400,false,'','#000',0,0,0,0],
				...view(12,2,28,34,14,14,false,1)
			);
			// Install fake LayoutManagers on plain Text(10) and spanned Text(11).
			renderer.textControllers.get(10).layout = {
				getRectsForRange(r) {
					return [{ rect: { left: r.start * 10, top: 2, right: r.end * 10, bottom: 18 } }];
				}
			};
			spanTextControllers.set(11, {
				getLayoutManager() {
					return {
						getRectsForRange(r) {
							return [{ rect: { left: r.start * 8, top: 0, right: r.end * 8, bottom: 16 } }];
						}
					};
				}
			});
			// Delete plain textController for 11 to test spanTextControllers lookup.
			renderer.textControllers.delete(11);
			const across = renderer.documentRangeBounds(3, 1, 6);
			const caret = renderer.documentRangeBounds(3, 1, 1);
			const newlineFallback = renderer.documentRangeBounds(3, 2, 3);
			const chars = renderer.documentCharBounds(3, 0, 6);
			JSON.stringify({ across, caret, newlineFallback, chars })`,
			`{"across":[{"x":24,"y":32,"w":10,"h":16},{"x":14,"y":54,"w":16,"h":16},{"x":38,"y":54,"w":14,"h":14}],"caret":[{"x":24,"y":32,"w":1,"h":16}],"newlineFallback":[{"x":10,"y":20,"w":300,"h":200}],"chars":[{"x":14,"y":32,"w":10,"h":16},{"x":24,"y":32,"w":10,"h":16},null,{"x":14,"y":54,"w":8,"h":16},{"x":22,"y":54,"w":8,"h":16},{"x":38,"y":54,"w":14,"h":14}]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vm := arkRenderer(t)
			got, err := vm.RunString(tc.script)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != tc.want {
				t.Errorf("got  %s\nwant %s", got.String(), tc.want)
			}
		})
	}
}

// TestHostWiresAccessibilityDocument checks that Index.ets wires op "doc",
// TextAreaController, TextController binding, and Bridge.docBounds.
func TestHostWiresAccessibilityDocument(t *testing.T) {
	data, err := templates.ReadFile("templates/entry/src/main/ets/pages/Index.ets")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	for _, want := range []string{
		"from './AccessibilityDocument'",
		"else if (code === 'doc')",
		"parseAccessibilityDoc(v.docRaw)",
		"typeNode.createNode(ui, 'TextArea')",
		"new TextAreaController()",
		"typeNode.bindController(t, tc, 'Text')",
		"MenuPolicy.HIDE",
		"documentRangeBounds(",
		"documentCharBounds(",
		"'docBounds'",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Index.ets missing AccessibilityDocument wiring %q", want)
		}
	}
}

func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
