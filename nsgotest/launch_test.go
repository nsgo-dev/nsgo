package nsgotest_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestLaunchDataOrderingAndReopenSuppression(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("checks the headless model")
	}
	var order []string
	var payloads []string
	var reopens int

	app := nsgotest.StartApp(t, func(cx *core.Scope) {
		desktop.OnReopen(cx, func() {
			reopens++
			order = append(order, "reopen")
		})
		desktop.OnLaunchData(cx, func(data []byte) {
			order = append(order, "data:"+string(data))
			payloads = append(payloads, string(data))
		})
		desktop.OnOpenFiles(cx, func(paths []string) {
			order = append(order, "files:"+paths[0])
		})
		desktop.OnOpenLinks(cx, func(links []string) {
			order = append(order, "links:"+links[0])
		})
		cx.SetMainView(func(cx *core.Scope) core.Node {
			return core.Text{Content: "ready"}
		})
	}, nsgotest.Environment(core.Environment{OS: core.OSLinux}))

	// 1. Launch with Data + Files + Links delivers Data before Files and Links and suppresses Reopen.
	app.Launch(nsgotest.Launch{
		Data:  []byte(`{"mode":"tab","dir":"/tmp/日本 語"}`),
		Files: []string{"/tmp/notes.txt"},
		Links: []string{"xtty://open"},
	})
	if reopens != 0 {
		t.Fatalf("reopens = %d after LaunchData handoff, want 0", reopens)
	}
	wantOrder := []string{
		`data:{"mode":"tab","dir":"/tmp/日本 語"}`,
		"files:/tmp/notes.txt",
		"links:xtty://open",
	}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("event order = %q, want %q", order, wantOrder)
	}

	// 2. Empty Data keeps default Reopen behavior.
	order = nil
	app.Launch(nsgotest.Launch{Files: []string{"/tmp/other.txt"}})
	if reopens != 1 || !slices.Equal(order, []string{"reopen", "files:/tmp/other.txt"}) {
		t.Fatalf("file-only launch: reopens=%d order=%q, want 1 and [reopen files:/tmp/other.txt]", reopens, order)
	}

	// 3. Links-only launch suppresses Reopen.
	order = nil
	app.Launch(nsgotest.Launch{Links: []string{"xtty://settings"}})
	if reopens != 1 || !slices.Equal(order, []string{"links:xtty://settings"}) {
		t.Fatalf("links-only launch: reopens=%d order=%q, want 1 and [links:xtty://settings]", reopens, order)
	}

	// 4. Bare launch dispatches Reopen.
	order = nil
	app.Launch(nsgotest.Launch{})
	if reopens != 2 || !slices.Equal(order, []string{"reopen"}) {
		t.Fatalf("bare launch: reopens=%d order=%q, want 2 and [reopen]", reopens, order)
	}

	if len(payloads) != 1 {
		t.Fatalf("payloads = %q, want 1 entry", payloads)
	}
}

func TestLaunchDataQueuesUntilFirstHandlerAndDistinguishesModes(t *testing.T) {
	if nsgotest.Target() != "" {
		t.Skip("checks the headless model")
	}
	type action struct {
		Mode string `json:"mode"`
		Dir  string `json:"dir"`
	}
	var actions []action
	var mountHandler *core.Signal[bool]

	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		mountHandler = core.NewSignal(cx, false)
		return core.Show{
			When: mountHandler.Get,
			Then: func(cx *core.Scope) core.Node {
				desktop.OnLaunchData(cx, func(data []byte) {
					var a action
					if err := json.Unmarshal(data, &a); err != nil {
						t.Errorf("unmarshal launch data: %v", err)
						return
					}
					actions = append(actions, a)
				})
				return core.Text{Content: "mounted"}
			},
		}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomMac}))

	tabPayload, _ := json.Marshal(action{Mode: "tab", Dir: "/Users/demo/my folder/日本語"})
	winPayload, _ := json.Marshal(action{Mode: "window", Dir: "/Users/demo/second dir"})

	// Queue two distinct payloads before any handler registers.
	app.Launch(nsgotest.Launch{Data: tabPayload})
	app.Launch(nsgotest.Launch{Data: winPayload})
	if len(actions) != 0 {
		t.Fatalf("actions before mount = %+v, want empty", actions)
	}

	// Mounting the handler delivers both payloads separately in arrival order.
	mountHandler.Set(true)
	app.Settle()

	want := []action{
		{Mode: "tab", Dir: "/Users/demo/my folder/日本語"},
		{Mode: "window", Dir: "/Users/demo/second dir"},
	}
	if !slices.Equal(actions, want) {
		t.Fatalf("actions = %+v, want %+v", actions, want)
	}
}
