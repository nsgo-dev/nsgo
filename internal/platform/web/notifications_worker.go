//go:build js && wasm

package web

import (
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Browsers show buttons only on a service worker's notifications, so a notification with actions shows through the worker the tool writes beside the page (nsgo-sw.js, cmd/nsgo/web/notifications.js), which hears its click as notificationclick. The worker keeps each click until a page of the app takes it, so a click that opened the app anew reaches it as it starts. A page with no worker, and an app mounted into another's page, which has none of its own, shows the notification without its buttons. Browsers have no reply field.

// notificationWorkerName is the worker's file beside the page.
const notificationWorkerName = "nsgo-sw.js"

// notificationWorker is the surface's way to the worker.
type notificationWorker struct {
	// url is the worker's address, empty where the surface is not the page's whole app.
	url string
	// reg is the worker's registration once it has an active worker.
	reg       js.Value
	started   bool
	listeners listeners
}

// notificationActionsAvailable reports whether the browser shows the buttons of a worker's notifications at url: it has service workers, the page is a secure context and Notification takes actions, as Chromium's does and Firefox's and Safari's do not.
func notificationActionsAvailable(g js.Value, url string) bool {
	if url == "" || !g.Get("isSecureContext").Truthy() || !g.Get("navigator").Get("serviceWorker").Truthy() {
		return false
	}
	api := g.Get("Notification")
	if !api.Truthy() {
		return false
	}
	max := api.Get("maxActions")
	return max.Type() == js.TypeNumber && max.Int() > 0
}

// startNotificationWorker listens to the worker and takes the clicks it keeps, registering it where no worker controls the page's directory yet. It does nothing where notifications take no actions.
func (s *surface) startNotificationWorker() {
	w := &s.worker
	g := js.Global()
	if w.started || !notificationActionsAvailable(g, w.url) {
		return
	}
	w.started = true
	container := g.Get("navigator").Get("serviceWorker")
	w.listeners.on(container, "message", func(e js.Value) { s.notificationWorkerMessage(e.Get("data")) })
	// Messages wait in a queue until the page says it listens.
	if container.Get("startMessages").Type() == js.TypeFunction {
		container.Call("startMessages")
	}
	ready := func(reg js.Value) {
		if s.closed || !w.started || !reg.Truthy() || !reg.Get("active").Truthy() {
			return
		}
		w.reg = reg
		reg.Get("active").Call("postMessage", map[string]any{"nsgo": "notification-take"})
	}
	ignore := func(js.Value) {}
	then(container.Call("getRegistration", w.url), func(reg js.Value) {
		if reg.Truthy() {
			// Leave a worker of another's alone.
			if workerScript(reg) == w.url {
				then(container.Get("ready"), ready, ignore)
			}
			return
		}
		then(container.Call("register", w.url, map[string]any{"updateViaCache": "none"}), func(js.Value) {
			then(container.Get("ready"), ready, ignore)
		}, func(e js.Value) {
			g.Get("console").Call("warn", "Notifications show without their buttons:", e)
		})
	}, ignore)
}

// workerScript is the address of reg's newest worker's script.
func workerScript(reg js.Value) string {
	for _, state := range []string{"installing", "waiting", "active"} {
		if sw := reg.Get(state); sw.Truthy() {
			return sw.Get("scriptURL").String()
		}
	}
	return ""
}

// notificationWorkerMessage hears the worker: that it keeps a click, which the page takes, or the clicks it took.
func (s *surface) notificationWorkerMessage(data js.Value) {
	if s.closed || data.Type() != js.TypeObject {
		return
	}
	switch data.Get("nsgo").String() {
	case "notification":
		if s.worker.reg.Truthy() && s.worker.reg.Get("active").Truthy() {
			s.worker.reg.Get("active").Call("postMessage", map[string]any{"nsgo": "notification-take"})
		}
	case "notification-responses":
		list := data.Get("responses")
		if list.Type() != js.TypeObject {
			return
		}
		for i := range list.Length() {
			r := list.Index(i)
			if r.Type() != js.TypeObject || r.Get("id").Type() != js.TypeString {
				continue
			}
			ev := driver.Event{Kind: driver.EventNotificationPress, Text: r.Get("id").String()}
			if a := r.Get("action"); a.Type() == js.TypeString && a.String() != "" {
				ev.Data = &driver.NotificationResponse{ActionID: a.String()}
			}
			s.engine.Dispatch(ev)
		}
	}
}

// showWorkerNotification shows n with its actions through the worker's registration, with the page notification's options opts, revoking its pictures' objectURLs once the browser has it.
func (s *surface) showWorkerNotification(n driver.Notification, opts map[string]any, objectURLs []string) bool {
	actions := make([]any, len(n.Actions))
	for i, a := range n.Actions {
		actions[i] = map[string]any{"action": a.ID, "title": a.Title}
	}
	opts["actions"] = actions
	opts["data"] = map[string]any{"nsgo": n.ID}
	then(s.worker.reg.Call("showNotification", n.Title, opts), func(js.Value) {
		revokeObjectURLs(objectURLs)
	}, func(e js.Value) {
		revokeObjectURLs(objectURLs)
		js.Global().Get("console").Call("warn", "The notification could not be shown:", e)
	})
	return true
}

// closeWorkerNotifications closes the worker's notification of id, or all the app's where id is empty.
func (s *surface) closeWorkerNotifications(id string) {
	if !s.worker.reg.Truthy() {
		return
	}
	then(s.worker.reg.Call("getNotifications"), func(list js.Value) {
		for i := range list.Length() {
			note := list.Index(i)
			if own := note.Get("data"); own.Type() == js.TypeObject && own.Get("nsgo").Type() == js.TypeString && (id == "" || own.Get("nsgo").String() == id) {
				note.Call("close")
			}
		}
	}, func(js.Value) {})
}

// stopNotificationWorker stops listening to the worker as the surface closes.
func (s *surface) stopNotificationWorker() {
	s.worker.listeners.release()
	s.worker.reg = js.Value{}
	s.worker.started = false
}
