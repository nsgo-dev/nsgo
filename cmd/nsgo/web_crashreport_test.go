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

// crashApp is a js/wasm program that reports NSGO_CRASH_LAUNCH and either
// returns cleanly, exits with code 3, or panics inside a JS callback.
const crashApp = `package main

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
	js.Global().Set("lastCrashLaunch", os.Getenv("NSGO_CRASH_LAUNCH"))
	js.Global().Get(os.Getenv("NSGO_WASM")).Call("shown")
	switch mode {
	case "exit":
		os.Exit(3)
	case "panic":
		js.Global().Set("crash", js.FuncOf(func(js.Value, []js.Value) any { panic("web release boom") }))
		select {}
	case "stay":
		select {}
	}
}
`

// TestWebLoaderPersistsCrashReports runs a real Go js/wasm binary through
// nsgo.js and wasm_exec.js, verifying that release panics and standalone JS
// error/unhandledrejection events persist to localStorage under nsgo-crash:<id>:,
// survive across a simulated restart with distinct NSGO_CRASH_LAUNCH IDs,
// respect quota/unavailable degradation, and leave normal exits unrecorded.
func TestWebLoaderPersistsCrashReports(t *testing.T) {
	fullmatrix.Needs(t, "js/wasm")
	if testing.Short() {
		t.Skip("builds a js/wasm program")
	}
	jsBin := findJSRuntime(t)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()

	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":   "module crashapp\n\ngo 1.26\n",
		"main.go":  crashApp,
		"nsgo.mjs": string(loaderJS),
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

for (const level of ["log", "warn", "error"]) {
  console[level] = () => {};
}

// EventTarget shim on globalThis for error/unhandledrejection.
const listeners = new Map();
globalThis.addEventListener = (type, fn) => {
  if (!listeners.has(type)) listeners.set(type, new Set());
  listeners.get(type).add(fn);
};
globalThis.removeEventListener = (type, fn) => {
  listeners.get(type)?.delete(fn);
};
function dispatch(type, ev) {
  for (const fn of [...(listeners.get(type) ?? [])]) fn(ev);
}

// In-memory localStorage with controllable quota / failure modes.
const storeData = Object.create(null);
let maxBytes = 0;
let throwStorage = null;
const totalBytes = () => Object.entries(storeData).reduce((n, [k, v]) => n + k.length + String(v).length, 0);
globalThis.localStorage = {
  get length() {
    if (throwStorage) throw throwStorage;
    return Object.keys(storeData).length;
  },
  key(i) {
    if (throwStorage) throw throwStorage;
    const ks = Object.keys(storeData).sort();
    return i >= 0 && i < ks.length ? ks[i] : null;
  },
  getItem(k) {
    if (throwStorage) throw throwStorage;
    return Object.prototype.hasOwnProperty.call(storeData, k) ? storeData[k] : null;
  },
  setItem(k, v) {
    if (throwStorage) throw throwStorage;
    const s = String(v);
    if (maxBytes > 0) {
      const prev = Object.prototype.hasOwnProperty.call(storeData, k) ? k.length + String(storeData[k]).length : 0;
      if (totalBytes() - prev + k.length + s.length > maxBytes) {
        const err = new Error("QuotaExceededError");
        err.name = "QuotaExceededError";
        throw err;
      }
    }
    storeData[k] = s;
  },
  removeItem(k) {
    if (throwStorage) throw throwStorage;
    delete storeData[k];
  },
};

function clearStore() {
  for (const k of Object.keys(storeData)) delete storeData[k];
}

function crashEntries(prefix) {
  return Object.keys(storeData)
    .filter((k) => k.startsWith(prefix))
    .sort()
    .map((k) => {
      const raw = storeData[k];
      const nl = raw.indexOf("\n");
      return { key: k, header: JSON.parse(raw.slice(0, nl)), body: raw.slice(nl + 1) };
    });
}

globalThis.matchMedia = () => ({ matches: false });
globalThis.document = {
  baseURI: pathToFileURL(dir + "/").href,
  querySelector() { return null; },
};

const baseConfig = {
  id: "dev.example.web",
  version: "1.5.0",
  build: "50",
  release: true,
  wasm: "app.wasm",
  exec: "wasm_exec.js",
};
const prefix = "nsgo-crash:dev.example.web:";

async function runCase(mode, el = null, extraOpts = {}) {
  let exited = false;
  globalThis.crash = undefined;
  globalThis.lastCrashLaunch = "";
  globalThis.location = { search: mode ? "?nsgo-case=" + mode : "" };
  const player = await mount(el, pathToFileURL(path.join(dir, "nsgo.json")).href, {
    config: baseConfig,
    module,
    onExit() { exited = true; },
    ...extraOpts,
  });
  if (mode === "panic") {
    assert.equal(typeof globalThis.crash, "function");
    globalThis.crash();
  }
  if (mode !== "stay") {
    const deadline = Date.now() + 10000;
    while (!exited && Date.now() < deadline) await new Promise((r) => setTimeout(r, 10));
    await new Promise((r) => setTimeout(r, 30));
  }
  return { player, launch: globalThis.lastCrashLaunch };
}

// 1. Go panic persists a "go" crash report with exact header metadata & stack trace.
clearStore();
const { launch: launch1 } = await runCase("panic", null);
assert.ok(launch1.length > 0, "NSGO_CRASH_LAUNCH was empty");
let entries = crashEntries(prefix);
assert.equal(entries.length, 1, "expected 1 panic crash report, got " + entries.length);
assert.equal(entries[0].header.platform, "web");
assert.equal(entries[0].header.version, "1.5.0");
assert.equal(entries[0].header.build, "50");
assert.equal(entries[0].header.kind, "go");
assert.equal(entries[0].header.launch, launch1);
assert.ok(entries[0].header.time > 0);
assert.ok(entries[0].body.includes("panic: web release boom"));
assert.ok(entries[0].body.includes("goroutine"));

// 2. Simulated restart gets a distinct launch ID while prior report remains stored.
const { player: p2, launch: launch2 } = await runCase("stay", null);
assert.ok(launch2.length > 0 && launch2 !== launch1, "restart must get a distinct launch ID");
assert.equal(crashEntries(prefix).length, 1, "prior report must remain across restart");

// 3. Standalone page captures window error & unhandledrejection events, and unmount detaches them.
dispatch("error", { message: "boom in script", filename: "main.js", lineno: 9, colno: 2 });
dispatch("unhandledrejection", { reason: new Error("rejected fetch") });
entries = crashEntries(prefix);
assert.equal(entries.length, 3, "expected 3 reports after error + rejection, got " + entries.length);
assert.equal(entries[1].header.kind, "js");
assert.equal(entries[1].header.launch, launch2);
assert.ok(entries[1].body.includes("boom in script"));
assert.equal(entries[2].header.kind, "js");
assert.ok(entries[2].body.includes("Unhandled promise rejection"));
assert.ok(entries[2].body.includes("rejected fetch"));
p2.unmount();
dispatch("error", { message: "after unmount" });
assert.equal(crashEntries(prefix).length, 3, "unmount must detach crash listeners");

// 4. Normal exit (0) and explicit os.Exit(3) do not persist crash reports.
clearStore();
await runCase("", null);
await runCase("exit", null);
assert.equal(crashEntries(prefix).length, 0, "clean exits must not record crashes");

// 5. Embedded element mount does not install page-global error listeners, but still captures Go panics.
clearStore();
const embeddedEl = { dataset: {}, style: {} };
const { player: pEmb } = await runCase("stay", embeddedEl);
dispatch("error", { message: "host page error" });
assert.equal(crashEntries(prefix).length, 0, "embedded mount must not record host-page window errors");
pEmb.unmount();
await runCase("panic", embeddedEl);
assert.equal(crashEntries(prefix).length, 1, "embedded mount must still persist Go panics");

// 6. Throwing localStorage degrades gracefully without breaking onPanic/onExit.
clearStore();
throwStorage = new Error("SecurityError: storage disabled");
let sawPanic = false;
await runCase("panic", null, { onPanic() { sawPanic = true; } });
assert.ok(sawPanic, "onPanic must still run when localStorage throws");
throwStorage = null;
`
	harnessPath := filepath.Join(dir, "crashreport_test.mjs")
	if err := os.WriteFile(harnessPath, []byte(harness), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(ctx, jsBin, harnessPath, dir).CombinedOutput(); err != nil {
		t.Fatalf("nsgo.js crash report test failed: %v\n%s", err, out)
	}
}
