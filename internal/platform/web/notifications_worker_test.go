//go:build js && wasm

package web

import (
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Run in a browser, with stand-ins for Notification and the service worker container: nsgo test -target web.
func TestNotificationActionsGoThroughTheWorker(t *testing.T) {
	g := js.Global()
	doc := g.Get("document")
	if !doc.Truthy() {
		t.Skip("no document here: run with nsgo test -target web")
	}
	if !g.Get("isSecureContext").Truthy() {
		t.Skip("service workers need a secure context")
	}
	nav := g.Get("navigator")
	object := g.Get("Object")
	wasNotification := object.Call("getOwnPropertyDescriptor", g, "Notification")
	defer func() {
		if wasNotification.IsUndefined() {
			g.Delete("Notification")
		} else {
			object.Call("defineProperty", g, "Notification", wasNotification)
		}
		nav.Delete("serviceWorker") // the prototype's comes back
	}()
	fakes := g.Get("Function").New(`
		const N = function (title, options) { this.title = title; this.options = options; N.made.push(this) };
		N.prototype.close = function () {};
		N.permission = "granted";
		N.maxActions = 2;
		N.made = [];
		const reg = {
			active: { scriptURL: "", posted: [], postMessage(m) { this.posted.push(m) } },
			shown: [], notes: [],
			showNotification(title, options) { this.shown.push({ title, options }); return Promise.resolve() },
			getNotifications() { return Promise.resolve(this.notes) },
		};
		const container = {
			listeners: {}, started: false, registered: null,
			addEventListener(name, fn) { this.listeners[name] = fn },
			removeEventListener(name, fn) { if (this.listeners[name] === fn) delete this.listeners[name] },
			startMessages() { this.started = true },
			getRegistration(url) { reg.active.scriptURL = url; return Promise.resolve(undefined) },
			register(url, options) { this.registered = [url, options.updateViaCache]; return Promise.resolve(reg) },
			ready: Promise.resolve(reg),
		};
		return { N, reg, container };`).Invoke()
	object.Call("defineProperty", g, "Notification", map[string]any{"value": fakes.Get("N"), "configurable": true, "writable": true})
	object.Call("defineProperty", nav, "serviceWorker", map[string]any{"value": fakes.Get("container"), "configurable": true})
	reg, container := fakes.Get("reg"), fakes.Get("container")

	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-notification-actions")
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")
	actions := make(chan core.NotificationResponse, 4)
	presses := make(chan string, 4)
	s := open(func(cx *core.Scope) core.Node {
		cx.OnNotificationAction(func(r core.NotificationResponse) { actions <- r })
		cx.OnNotificationPress(func(id string) { presses <- id })
		return core.View{}
	}, Options{Mount: "#nsgo-notification-actions"}, nil)
	defer s.engine.Close()

	// An app mounted into another's page has no worker of its own.
	if notificationActionsAvailable(g, "") || s.worker.started {
		t.Fatal("a mounted app shows notification actions")
	}
	url := g.Get("URL").New(notificationWorkerName, doc.Get("baseURI")).Get("href").String()
	if !notificationActionsAvailable(g, url) {
		t.Fatal("notificationActionsAvailable = false with service workers and Notification.maxActions")
	}
	s.worker.url = url
	s.EnableNotifications()
	posted := reg.Get("active").Get("posted")
	waitFor(t, "the page takes the worker's kept clicks", func() bool { return posted.Length() == 1 })
	if got := posted.Index(0).Get("nsgo").String(); got != "notification-take" {
		t.Errorf("posted %q, want notification-take", got)
	}
	if r := container.Get("registered"); !r.Truthy() || r.Index(0).String() != url || r.Index(1).String() != "none" || !container.Get("started").Bool() {
		t.Errorf("registered %v, started %v; want %s without the HTTP cache, and messages started", r, container.Get("started"), url)
	}

	s.notify(&driver.MountItem{Kind: driver.ItemShowNotification, Payload: &driver.Notification{ID: "tool:42", Title: "Run make test?", Body: "make test", Actions: []driver.NotificationAction{
		{ID: "allow", Title: "Allow"}, {ID: "deny", Title: "Deny", Destructive: true},
	}}})
	if n := reg.Get("shown").Length(); n != 1 {
		t.Fatalf("the worker showed %d notifications, want 1", n)
	}
	shown := reg.Get("shown").Index(0)
	opts := shown.Get("options")
	if shown.Get("title").String() != "Run make test?" || opts.Get("tag").String() != "tool:42" || opts.Get("data").Get("nsgo").String() != "tool:42" {
		t.Errorf("worker notification %s, tag %s, data %v", shown.Get("title"), opts.Get("tag"), opts.Get("data"))
	}
	if acts := opts.Get("actions"); acts.Length() != 2 || acts.Index(0).Get("action").String() != "allow" || acts.Index(1).Get("title").String() != "Deny" {
		t.Errorf("actions %v", g.Get("JSON").Call("stringify", acts))
	}
	// One without actions is the page's.
	s.notify(&driver.MountItem{Kind: driver.ItemShowNotification, Payload: &driver.Notification{ID: "plain", Title: "Plain"}})
	if reg.Get("shown").Length() != 1 || fakes.Get("N").Get("made").Length() != 1 {
		t.Errorf("a notification without actions went to the worker")
	}

	// The worker says it keeps a click; the page takes it and hears the clicks.
	message := func(data map[string]any) {
		container.Get("listeners").Call("message", map[string]any{"data": data})
	}
	message(map[string]any{"nsgo": "notification"})
	if posted.Length() != 2 {
		t.Errorf("the page did not take a kept click")
	}
	message(map[string]any{"nsgo": "notification-responses", "responses": []any{
		map[string]any{"id": "tool:42", "action": "allow"},
		map[string]any{"id": "chat", "action": ""},
	}})
	select {
	case r := <-actions:
		if r != (core.NotificationResponse{NotificationID: "tool:42", ActionID: "allow"}) {
			t.Errorf("OnNotificationAction heard %+v", r)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the action did not reach OnNotificationAction")
	}
	select {
	case id := <-presses:
		if id != "chat" {
			t.Errorf("OnNotificationPress heard %q, want chat", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the press did not reach OnNotificationPress")
	}

	// Closing one closes the worker's of its ID, and no other worker's.
	notes := g.Get("Function").New(`return [
		{ data: { nsgo: "tool:42" }, closed: false, close() { this.closed = true } },
		{ data: { nsgo: "tool:43" }, closed: false, close() { this.closed = true } },
		{ data: null, closed: false, close() { this.closed = true } },
	]`).Invoke()
	reg.Set("notes", notes)
	s.notify(&driver.MountItem{Kind: driver.ItemCloseNotification, Value: "tool:42"})
	waitFor(t, "the worker's notification closes", func() bool { return notes.Index(0).Get("closed").Bool() })
	s.notify(&driver.MountItem{Kind: driver.ItemCloseNotification})
	waitFor(t, "all the app's close", func() bool { return notes.Index(1).Get("closed").Bool() })
	if notes.Index(2).Get("closed").Bool() {
		t.Error("closed another worker's notification")
	}

	s.closeNotifications()
	if container.Get("listeners").Get("message").Truthy() {
		t.Error("the surface still listens to the worker after closing")
	}
}

// waitFor waits for done, letting the page's promises settle.
func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for range 200 {
		if done() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out: %s", what)
}
