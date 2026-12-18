package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestWebBuildsCarryTheNotificationWorker checks that every web build writes nsgo-sw.js with its notification part, which an offline release's worker carries after its caching.
func TestWebBuildsCarryTheNotificationWorker(t *testing.T) {
	plain := t.TempDir()
	if err := writeNotificationWorker(plain); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(plain, offlineWorkerName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `addEventListener("notificationclick"`) || strings.Contains(string(source), `addEventListener("fetch"`) {
		t.Errorf("a build that is not offline has a worker that hears no clicks or serves fetches:\n%s", source)
	}

	offline := t.TempDir()
	writeFiles(t, offline, map[string]string{"index.html": "<!doctype html>"})
	if err := writeOfflineWorker(offline, []string{"index.html"}, nil); err != nil {
		t.Fatal(err)
	}
	if source, err = os.ReadFile(filepath.Join(offline, offlineWorkerName)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), `addEventListener("notificationclick"`) || !strings.Contains(string(source), `addEventListener("fetch"`) {
		t.Errorf("an offline release's worker lacks its caching or its clicks:\n%s", source)
	}
}

// TestNotificationWorkerKeepsClicksForThePage runs the worker's notification part: a click is kept until a page takes it, an action leaves the page where it is, a press focuses it, and with no page open the click opens the app, which takes it as it starts.
func TestNotificationWorkerKeepsClicksForThePage(t *testing.T) {
	jsBin := findJSRuntime(t)
	dir := t.TempDir()
	if err := writeNotificationWorker(dir); err != nil {
		t.Fatal(err)
	}
	harness := `
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";

// Objects from the worker's realm have its prototypes, so compare their JSON.
const same = (got, want) => assert.equal(JSON.stringify(got), JSON.stringify(want));
const scope = "https://example.com/app/";
const store = new Map();
const caches = {
  async open(name) {
    if (!store.has(name)) store.set(name, new Map());
    const map = store.get(name);
    return {
      async match(key) { return map.has(key) ? new Response(map.get(key)) : undefined; },
      async put(key, res) { map.set(key, await res.text()); },
      async delete(key) { return map.delete(key); },
    };
  },
};
const listeners = {};
let windows = [];
const opened = [];
const clients = {
  async matchAll(options) {
    same(options, { type: "window", includeUncontrolled: true });
    return windows;
  },
  async openWindow(url) { opened.push(url); return null; },
};
const self = {
  registration: { scope },
  clients,
  addEventListener(name, fn) { listeners[name] = fn; },
};
vm.runInNewContext(fs.readFileSync(path.join(process.argv[2], "nsgo-sw.js"), "utf8"), {
  self, caches, clients, Response, URL, Promise, JSON, encodeURIComponent,
});

function page(url, focused = false) {
  return { url, focused, messages: [], focusedBy: 0,
    postMessage(m) { this.messages.push(m); },
    async focus() { this.focusedBy++; return this; } };
}
async function click(data, action = "") {
  let closed = false, wait;
  listeners.notificationclick({
    action,
    notification: { data, close() { closed = true; } },
    waitUntil(p) { wait = p; },
  });
  if (wait) await wait;
  return closed;
}
async function take(source) {
  let wait;
  listeners.message({ data: { nsgo: "notification-take" }, source, waitUntil(p) { wait = p; } });
  await wait;
}

// Another worker's notification is left alone.
assert.equal(await click({ other: 1 }), false);

// With the app open, an action pings its pages without focusing one.
const a = page(scope), b = page(scope + "notes/3"), other = page("https://example.com/elsewhere/");
windows = [a, b, other];
assert.equal(await click({ nsgo: "tool:42" }, "allow"), true);
assert.equal(a.focusedBy + b.focusedBy, 0);
same(a.messages, [{ nsgo: "notification" }]);
same(b.messages, [{ nsgo: "notification" }]);
same(other.messages, []);

// The first page to take the click gets it, the second nothing.
await take(a);
await take(b);
same(a.messages.at(-1), { nsgo: "notification-responses", responses: [{ id: "tool:42", action: "allow" }] });
assert.equal(b.messages.length, 1);

// A press focuses the focused page.
b.focused = true;
await click({ nsgo: "chat" });
assert.equal(b.focusedBy, 1);
assert.equal(a.focusedBy, 0);
await take(b);
same(b.messages.at(-1), { nsgo: "notification-responses", responses: [{ id: "chat", action: "" }] });

// With no page open, clicks are kept and the app opens; it takes them as it starts.
windows = [other];
await click({ nsgo: "tool:43" }, "deny");
await click({ nsgo: "tool:44" }, "allow");
same(opened, [scope, scope]);
const started = page(scope);
await take(started);
same(started.messages, [{ nsgo: "notification-responses", responses: [
  { id: "tool:43", action: "deny" }, { id: "tool:44", action: "allow" },
] }]);
await take(started);
assert.equal(started.messages.length, 1);
`
	harnessPath := filepath.Join(t.TempDir(), "notifications.mjs")
	if err := os.WriteFile(harnessPath, []byte(harness), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(jsBin, harnessPath, dir).CombinedOutput(); err != nil {
		t.Fatalf("worker: %v\n%s", err, out)
	}
}
