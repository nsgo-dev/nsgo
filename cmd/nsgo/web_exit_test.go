package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
)

// exitApp is a js/wasm program that draws its first frame through the loader's shown, then returns from main, exits with 3, or panics in a js callback the page calls, as its --nsgo-case flag says.
const exitApp = `package main

import (
	"os"
	"strings"
	"syscall/js"
)

func main() {
	mode := ""
	for _, arg := range os.Args[1:] {
		if v, ok := strings.CutPrefix(arg, "--nsgo-case="); ok {
			mode = v
		}
	}
	js.Global().Get(os.Getenv("NSGO_WASM")).Call("shown")
	switch mode {
	case "exit":
		os.Exit(3)
	case "panic":
		js.Global().Set("crash", js.FuncOf(func(js.Value, []js.Value) any { panic("boom") }))
		select {}
	}
}
`

// TestWebLoaderReportsExitAndPanic runs a real Go program through nsgo.js and Go's wasm_exec.js, and checks that onPanic and onExit, from the mount options or the host module, hear its panic and exit codes, and that without them the console and the launch screen behave as before.
func TestWebLoaderReportsExitAndPanic(t *testing.T) {
	fullmatrix.Skip(t, "for the web")
	if testing.Short() {
		t.Skip("builds a js/wasm program")
	}
	jsBin := findJSRuntime(t)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":   "module exitapp\n\ngo 1.26\n",
		"main.go":  exitApp,
		"nsgo.mjs": string(loaderJS),
		"host.mjs": `export function onPanic(panic) { globalThis.events.push(["panic", panic]); }
export function onExit(code) { globalThis.events.push(["exit", code]); }
`,
	})
	goroot, err := exec.CommandContext(ctx, "go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	execJS, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(goroot)), "lib", "wasm", "wasm_exec.js"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wasm_exec.cjs"), execJS, 0o644); err != nil {
		t.Fatal(err)
	}
	build := exec.CommandContext(ctx, "go", "build", "-o", "app.wasm", ".")
	build.Dir = dir
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "CGO_ENABLED=0", "GOWORK=off", "GOFLAGS="+goFlagsWith())
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	harness := `
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { createRequire } from "node:module";
import path from "node:path";
import { pathToFileURL } from "node:url";

const dir = process.argv[2];
createRequire(import.meta.url)(path.join(dir, "wasm_exec.cjs"));
const { mount } = await import(pathToFileURL(path.join(dir, "nsgo.mjs")).href);
const module = await WebAssembly.compile(await readFile(path.join(dir, "app.wasm")));

const console_ = [];
for (const level of ["log", "warn", "error"]) {
  console[level] = (...args) => { console_.push(args.join(" ")); };
}

function element() {
  const classes = new Set();
  return {
    dataset: {},
    style: {},
    classList: { add(c) { classes.add(c); }, contains(c) { return classes.has(c); } },
    addEventListener() {},
    removeEventListener() {},
    remove() { this.removed = true; },
  };
}
let launch = null;
globalThis.matchMedia = () => ({ matches: false });
globalThis.document = {
  baseURI: pathToFileURL(dir + "/").href,
  querySelector(sel) { return sel === "body > .nsgo-launch" ? launch : null; },
};

globalThis.events = [];
const config = { wasm: "app.wasm", exec: "wasm_exec.js" };
const recorder = {
  onPanic(panic) { globalThis.events.push(["panic", panic]); },
  onExit(code) { globalThis.events.push(["exit", code]); },
};

async function run(mode, options, el = element()) {
  globalThis.events = [];
  globalThis.crash = undefined;
  console_.length = 0;
  globalThis.location = { search: mode ? "?nsgo-case=" + mode : "" };
  await mount(el, pathToFileURL(path.join(dir, "nsgo.json")).href, { config, module, ...options });
  if (mode === "panic") {
    assert.equal(typeof globalThis.crash, "function", "the app did not register its callback");
    globalThis.crash();
  }
  // The callbacks run once go.run settles; give any second call time to show.
  const deadline = Date.now() + 10000;
  while (!globalThis.events.some(([kind]) => kind === "exit") && Date.now() < deadline) {
    await new Promise((r) => setTimeout(r, 10));
  }
  await new Promise((r) => setTimeout(r, 50));
  return globalThis.events;
}

function assertPanic(events) {
  assert.equal(events.length, 2, "events: " + JSON.stringify(events));
  const [[kind, panic], [exitKind, code]] = events;
  assert.equal(kind, "panic");
  assert.ok(panic.message.startsWith("panic: boom"), "message: " + panic.message);
  assert.ok(panic.stack.includes("goroutine"), "stack: " + panic.stack);
  assert.ok(!panic.stack.includes("panic: boom"), "the stack repeats the message: " + panic.stack);
  assert.equal(panic.code, 2);
  assert.equal(exitKind, "exit");
  assert.equal(code, 2);
}

// A panic in a js callback after the first frame.
assertPanic(await run("panic", recorder));
assert.ok(console_.some((l) => l.includes("panic: boom")), "the console lost the trace: " + console_.join("\n"));

// Returning from main and exiting with 3 are exits, not panics.
assert.deepEqual(await run("", recorder), [["exit", 0]]);
assert.deepEqual(await run("exit", recorder), [["exit", 3]]);

// onExit alone hears a panic's exit.
assert.deepEqual(await run("panic", { onExit: recorder.onExit }), [["exit", 2]]);

// The host module's exports, without a host.
assertPanic(await run("panic", { config: { ...config, host: "host.mjs" } }));
assert.deepEqual(await run("exit", { config: { ...config, host: "host.mjs" } }), [["exit", 3]]);

// A mount option wins over the host module's export.
const own = [];
await run("exit", { config: { ...config, host: "host.mjs" }, onExit(code) { own.push(code); globalThis.events.push(["exit", code]); } });
assert.deepEqual(own, [3]);
assert.deepEqual(globalThis.events, [["exit", 3]]);

// Without callbacks the console prints the trace and the exit code, and the launch screen leaves.
launch = element();
assert.deepEqual(await run("panic", {}, null), []);
const quiet = console_.slice();
assert.ok(quiet.some((l) => l.includes("panic: boom")), "console: " + quiet.join("\n"));
assert.ok(quiet.some((l) => l.includes("goroutine")), "console: " + quiet.join("\n"));
assert.ok(quiet.some((l) => l.includes("exit code: 2")), "console: " + quiet.join("\n"));
assert.ok(launch.classList.contains("nsgo-launched"), "the launch screen stayed");
launch = null;

// The callbacks print the same console lines.
await run("panic", recorder);
assert.deepEqual(console_, quiet);
`
	harnessPath := filepath.Join(dir, "exit_test.mjs")
	if err := os.WriteFile(harnessPath, []byte(harness), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, jsBin, harnessPath, dir).CombinedOutput(); err != nil {
		t.Fatalf("nsgo.js exit test failed: %v\n%s", err, out)
	}
}
