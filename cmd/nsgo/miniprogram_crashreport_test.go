package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/internal/jsvm"
)

func TestMiniProgramAndMiniGameWriteCrashReportConfigAndModule(t *testing.T) {
	for _, mp := range miniProgramPlatforms {
		t.Run("miniprogram_"+mp.name, func(t *testing.T) {
			dir := t.TempDir()
			p := &project{Dir: t.TempDir(), Name: "Demo", ID: "dev.demo.mp", Version: "1.2.3", BuildNumber: 45, Release: true}
			if err := writeMiniProgram(p, mp, dir, []byte("module")); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dir, "nsgo", "crashreport.js")); err != nil {
				t.Fatalf("missing nsgo/crashreport.js: %v", err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
			if err != nil {
				t.Fatal(err)
			}
			body := strings.TrimPrefix(strings.TrimSpace(string(raw)), "module.exports = ")
			var cfg miniprogramConfig
			if err := json.Unmarshal([]byte(body), &cfg); err != nil {
				t.Fatalf("parse config.js: %v\n%s", err, raw)
			}
			if cfg.ID != "dev.demo.mp" || cfg.Version != "1.2.3" || cfg.Build != "45" || !cfg.Release {
				t.Fatalf("config.js metadata = %+v", cfg)
			}
		})
	}
	for _, mg := range miniGamePlatforms {
		t.Run("minigame_"+mg.name, func(t *testing.T) {
			dir := t.TempDir()
			p := &project{Dir: t.TempDir(), Name: "DemoGame", ID: "dev.demo.mg", Version: "2.0.0", BuildNumber: 7, Release: true}
			if _, err := writeMiniGame(p, mg, dir, []byte("module"), false); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(dir, "nsgo", "crashreport.js")); err != nil {
				t.Fatalf("missing nsgo/crashreport.js: %v", err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "nsgo", "config.js"))
			if err != nil {
				t.Fatal(err)
			}
			body := strings.TrimPrefix(strings.TrimSpace(string(raw)), "module.exports = ")
			var cfg minigameConfig
			if err := json.Unmarshal([]byte(body), &cfg); err != nil {
				t.Fatalf("parse config.js: %v\n%s", err, raw)
			}
			if cfg.ID != "dev.demo.mg" || cfg.Version != "2.0.0" || cfg.Build != "7" || !cfg.Release {
				t.Fatalf("config.js metadata = %+v", cfg)
			}
		})
	}
}

func TestMiniProgramCrashReportJSCaptureAndPlatforms(t *testing.T) {
	crashSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/crashreport.js")
	if err != nil {
		t.Fatal(err)
	}
	apiSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/api.js")
	if err != nil {
		t.Fatal(err)
	}
	rtSrc, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/runtime.js")
	if err != nil {
		t.Fatal(err)
	}
	mgSrc, err := minigameRuntime.ReadFile("minigame/nsgo/minigame.js")
	if err != nil {
		t.Fatal(err)
	}

	vm := jsvm.New()
	vm.Set("console", map[string]any{"log": func(...any) {}, "warn": func(...any) {}, "error": func(...any) {}})
	vm.Set("crashSrc", string(crashSrc))
	vm.Set("apiSrc", string(apiSrc))
	vm.Set("rtSrc", string(rtSrc))
	vm.Set("mgSrc", string(mgSrc))
	vm.Set("randomSrc", func() string {
		b, err := miniprogramRuntime.ReadFile("miniprogram/common/nsgo/random.js")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}())
	vm.Set("polyfillsSrc", func() string {
		b, err := minigameRuntime.ReadFile("minigame/nsgo/polyfills.js")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}())
	vm.Set("netSrc", func() string {
		b, err := minigameRuntime.ReadFile("minigame/nsgo/net.js")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}())

	script := `
function loadMod(src, req) {
  const m = { exports: {} }
  new Function('module', 'require', src)(m, req || (() => { throw new Error('unexpected require') }))
  return m.exports
}

const crashreport = loadMod(crashSrc)
const { apiOf } = loadMod(apiSrc)
const random = loadMod(randomSrc)

function fail(msg) { throw new Error(msg) }
function check(cond, msg) { if (!cond) fail(msg) }

function makeWXStorage(opts = {}) {
  const data = Object.create(null)
  const state = { data, maxBytes: opts.maxBytes || 0, setErr: null, infoErr: null, listeners: {} }
  const totalBytes = () => Object.keys(data).reduce((n, k) => n + k.length + String(data[k]).length, 0)
  const base = {
    getStorageInfoSync() {
      if (state.infoErr) throw state.infoErr
      return { keys: Object.keys(data).sort() }
    },
    getStorageSync(k) { return data[k] },
    setStorageSync(k, v) {
      if (state.setErr) throw state.setErr
      const s = String(v)
      if (state.maxBytes > 0) {
        const prev = Object.prototype.hasOwnProperty.call(data, k) ? k.length + String(data[k]).length : 0
        if (totalBytes() - prev + k.length + s.length > state.maxBytes) {
          throw { errMsg: 'setStorageSync:fail exceed storage max size' }
        }
      }
      data[k] = s
    },
    removeStorageSync(k) { delete data[k] },
    onError(fn) { (state.listeners.onError = state.listeners.onError || []).push(fn) },
    offError(fn) { state.listeners.onError = (state.listeners.onError || []).filter((f) => f !== fn) },
    onUnhandledRejection(fn) { (state.listeners.onUnhandledRejection = state.listeners.onUnhandledRejection || []).push(fn) },
    offUnhandledRejection(fn) { state.listeners.onUnhandledRejection = (state.listeners.onUnhandledRejection || []).filter((f) => f !== fn) },
  }
  return { base, state }
}

function makeAlipayStorage() {
  const data = Object.create(null)
  const listeners = {}
  const base = {
    getStorageInfoSync() { return { keys: Object.keys(data).sort() } },
    getStorageSync(o) { return { data: data[o.key] } },
    setStorageSync(o) { data[o.key] = o.data },
    removeStorageSync(o) { delete data[o.key] },
    onError(fn) { (listeners.onError = listeners.onError || []).push(fn) },
    offError(fn) { listeners.onError = (listeners.onError || []).filter((f) => f !== fn) },
    onUnhandledRejection(fn) { (listeners.onUnhandledRejection = listeners.onUnhandledRejection || []).push(fn) },
    offUnhandledRejection(fn) { listeners.onUnhandledRejection = (listeners.onUnhandledRejection || []).filter((f) => f !== fn) },
  }
  return { base, data, listeners }
}

function parseAll(data, prefix) {
  return Object.keys(data)
    .filter((k) => k.startsWith(prefix))
    .sort()
    .map((k) => {
      const raw = data[k]
      const nl = raw.indexOf('\n')
      return { key: k, header: JSON.parse(raw.slice(0, nl)), body: raw.slice(nl + 1) }
    })
}

// 1. WeChat, QQ, Douyin, Alipay mini programs and WeChat/Douyin mini games persist crashes cleanly.
for (const tc of [
  { platform: 'wechat', game: false, wantPlatform: 'miniprogram_wechat' },
  { platform: 'qq', game: false, wantPlatform: 'miniprogram_qq' },
  { platform: 'douyin', game: false, wantPlatform: 'miniprogram_douyin' },
  { platform: 'wechat', game: true, wantPlatform: 'minigame_wechat' },
  { platform: 'douyin', game: true, wantPlatform: 'minigame_douyin' },
]) {
  const { base, state } = makeWXStorage()
  const api = apiOf(tc.platform, base)
  const store = crashreport.createCrashStore(api, {
    id: 'dev.app',
    version: '1.2.3',
    build: '9',
    platform: tc.platform,
    game: tc.game,
    launch: 'launch-a',
  })
  const host = {
    api,
    on(name, fn) { if (typeof api[name] === 'function') api[name](fn) },
    off(name, fn) { if (typeof api[name] === 'function') api[name](fn) },
  }
  const detach = crashreport.attachHost(host, store)
  state.listeners.onError[0]('TypeError: undefined is not a function\n    at app.js:10')
  state.listeners.onUnhandledRejection[0]({ reason: new Error('network failed') })
  detach()
  check((state.listeners.onError || []).length === 0, tc.wantPlatform + ' did not detach onError')
  check((state.listeners.onUnhandledRejection || []).length === 0, tc.wantPlatform + ' did not detach onUnhandledRejection')

  const entries = parseAll(state.data, 'nsgo-crash:dev.app:')
  check(entries.length === 2, tc.wantPlatform + ' entries = ' + entries.length)
  check(entries[0].header.platform === tc.wantPlatform, 'platform = ' + entries[0].header.platform)
  check(entries[0].header.version === '1.2.3' && entries[0].header.build === '9', 'version/build mismatch')
  check(entries[0].header.kind === 'js' && entries[0].header.launch === 'launch-a', 'kind/launch mismatch')
  check(entries[0].body.indexOf('TypeError: undefined is not a function') >= 0, 'onError body = ' + entries[0].body)
  check(entries[1].body.indexOf('Unhandled promise rejection') >= 0 && entries[1].body.indexOf('network failed') >= 0, 'rejection body = ' + entries[1].body)
}

// 2. Alipay storage adapter ({ key, data }) works seamlessly through apiOf('alipay', my).
{
  const alipay = makeAlipayStorage()
  const api = apiOf('alipay', alipay.base)
  const store = crashreport.createCrashStore(api, {
    id: 'dev.alipay',
    version: '3.0.0',
    build: '12',
    platform: 'alipay',
    game: false,
    launch: 'ali-1',
  })
  check(store.record('go', 'panic: alipay crash\n\ngoroutine 1 [running]:'), 'alipay record failed')
  const entries = parseAll(alipay.data, 'nsgo-crash:dev.alipay:')
  check(entries.length === 1, 'alipay entries = ' + entries.length)
  check(entries[0].header.platform === 'miniprogram_alipay', 'alipay platform = ' + entries[0].header.platform)
  check(entries[0].header.kind === 'go', 'alipay kind = ' + entries[0].header.kind)
  check(entries[0].body.indexOf('panic: alipay crash') >= 0, 'alipay body = ' + entries[0].body)
}

// 3. watchGo captures Go panic stderr + exit(2), ignores normal exit(0)/exit(3), and captures Wasm traps.
{
  const { base, state } = makeWXStorage()
  const store = crashreport.createCrashStore(base, { id: 'dev.go', version: '1.0', build: '1', platform: 'wechat', launch: 'l1' })
  const decoder = function () {
    this.decode = (s) => (typeof s === 'string' ? s : '')
  }
  const g = { fs: { writeSync(fd, buf) { return buf.length } } }
  const go = { exit() {} }
  const w = crashreport.watchGo(go, g, store, decoder)
  g.fs.writeSync(2, 'ordinary log line\n')
  g.fs.writeSync(2, 'panic: go wasm boom\n\n')
  g.fs.writeSync(2, 'goroutine 1 [running]:\nmain.main()\n')
  go.exit(2)
  w.finish()
  const entries = parseAll(state.data, 'nsgo-crash:dev.go:')
  check(entries.length === 1, 'watchGo panic entries = ' + entries.length)
  check(entries[0].header.kind === 'go', 'watchGo kind = ' + entries[0].header.kind)
  check(entries[0].body.indexOf('panic: go wasm boom') === 0 && entries[0].body.indexOf('goroutine 1') > 0, 'watchGo body = ' + entries[0].body)

  // Non-panic exit(3) does not record.
  const g2 = { fs: { writeSync(fd, buf) { return buf.length } } }
  const go2 = { exit() {} }
  const w2 = crashreport.watchGo(go2, g2, store, decoder)
  go2.exit(3)
  w2.finish()
  check(parseAll(state.data, 'nsgo-crash:dev.go:').length === 1, 'non-panic exit(3) recorded a crash')

  // Wasm trap via fail(err) records a go crash.
  const g3 = { fs: { writeSync(fd, buf) { return buf.length } } }
  const go3 = { exit() {} }
  const w3 = crashreport.watchGo(go3, g3, store, decoder)
  w3.fail(new Error('RuntimeError: unreachable'))
  const entriesAfterTrap = parseAll(state.data, 'nsgo-crash:dev.go:')
  check(entriesAfterTrap.length === 2, 'wasm trap entries = ' + entriesAfterTrap.length)
  check(entriesAfterTrap[1].body.indexOf('RuntimeError: unreachable') >= 0, 'trap body = ' + entriesAfterTrap[1].body)
}

// 4. Retention cap, quota eviction, compact fallback, and unavailable storage degradation.
{
  const { base, state } = makeWXStorage()
  let ts = 1700000000000
  const store = crashreport.createCrashStore(base, {
    id: 'dev.cap',
    version: '1.0',
    build: '1',
    platform: 'wechat',
    launch: 'cap-1',
    now: () => (ts += 1000),
  })
  for (let i = 1; i <= crashreport.MAX_REPORTS + 3; i++) {
    check(store.record('js', 'err #' + i), 'record #' + i + ' failed')
  }
  const entries = parseAll(state.data, 'nsgo-crash:dev.cap:')
  check(entries.length === crashreport.MAX_REPORTS, 'cap len = ' + entries.length)
  check(entries[0].body === 'err #4', 'oldest kept = ' + entries[0].body)
  check(entries[entries.length - 1].body === 'err #13', 'newest kept = ' + entries[entries.length - 1].body)

  // Tight quota evicts oldest crash reports to make room for new crash.
  const used = Object.keys(state.data).reduce((n, k) => n + k.length + String(state.data[k]).length, 0)
  state.maxBytes = used
  check(store.record('js', 'quota-surviving crash'), 'record under quota failed')
  const afterQuota = parseAll(state.data, 'nsgo-crash:dev.cap:')
  check(afterQuota[afterQuota.length - 1].body === 'quota-surviving crash', 'newest after quota missing')

  // Permanent storage failure degrades cleanly without throwing.
  state.setErr = { errMsg: 'setStorageSync:fail exceed storage max size' }
  check(store.record('js', 'cannot fit') === false, 'permanent quota error should return false')
}

// 5. runtime.js passes NSGO_CRASH_LAUNCH and wires crashreport.js end-to-end.
var rtState, rtEnvLog, rtHost, rtMod, rtApp1, rtApp2, rtErr
{
  const { base, state } = makeWXStorage()
  rtState = state
  rtEnvLog = []
  function req(name) {
    switch (name) {
      case './config.js': return { id: 'dev.rt', version: '4.0.0', build: '40', release: true, platform: 'wechat', wasm: '/nsgo-app/app.wasm.br', subpackage: 'nsgo-app', env: {} }
      case './tree.js': return { Tree: class { add() {} take() { return {} } typed() {} scrolled() {} } }
      case './pixels.js': return { clear() {} }
      case './canvases.js': return { listen() {}, clear() {}, node() { return null } }
      case './signin.js': return { available: () => false, signIn() {} }
      case './host.js': return { createHost: () => ({ apis: 0 }) }
      case './speak.js': return { createSpeaker: () => ({ available: false, voices() { return [] }, start() {}, stop() {}, close() {} }) }
      case './updates.js': return { updateManager: () => null }
      case './crashreport.js': return crashreport
      case './api.js': return { globalOf() {}, apiOf() {} }
      case './atlas.js': return function () {}
      case './random.js': return Object.assign({}, random, { seed: () => Promise.resolve({ secure: true, stop() {} }) })
      case './wasm_exec.js': return function (g) {
        g.fs = { writeSync(fd, buf) { return buf.length } }
        g.Go = function () {
          this.importObject = {}
          this.exit = () => {}
          this.run = () => {
            rtEnvLog.push(Object.assign({}, this.env))
            g.nsgoMP.ready()
            return new Promise(() => {})
          }
        }
      }
    }
    throw new Error('require ' + name)
  }
  rtMod = loadMod(rtSrc, req)
  rtHost = {
    api: base,
    loadSubpackage: () => Promise.resolve(),
    instantiate: () => Promise.resolve({ instance: {} }),
    device: () => ({ width: 375, height: 812 }),
    measure: () => 0,
    setTimeout: () => 1,
    clearTimeout() {},
    on(name, fn) { if (typeof base[name] === 'function') base[name](fn) },
    off(name, fn) { if (typeof base[name] === 'function') base[name](fn) },
  }
  rtMod.start({ setData() {} }, rtHost).then((a) => { rtApp1 = a }, (e) => { rtErr = e })
}

// 6. minigame.js passes NSGO_CRASH_LAUNCH and wires crashreport.js with game: true.
var mgState, mgEnvLog, mgGame, mgErr
{
  const { base, state } = makeWXStorage()
  mgState = state
  mgEnvLog = []
  const loaded = {}
  function req(name) {
    if (loaded[name]) return loaded[name]
    let m
    switch (name) {
      case './config.js': m = { id: 'dev.mg', version: '5.0.0', build: '50', release: true, platform: 'wechat', wasm: 'nsgo-app/app.wasm.br', subpackage: 'nsgo-app', moduleBytes: 100, env: {} }; break
      case './runtime.js': m = loadMod(rtSrc, req); break
      case './polyfills.js': m = loadMod(polyfillsSrc, req); break
      case './net.js': m = loadMod(netSrc, req); break
      case './tree.js': m = { Tree: class {} }; break
      case './pixels.js': m = {}; break
      case './canvases.js': m = {}; break
      case './signin.js': m = { available: () => false, signIn() {} }; break
      case './host.js': m = { createHost: () => ({ apis: 0 }) }; break
      case './speak.js': m = { createSpeaker() {} }; break
      case './updates.js': m = { updateManager: () => null }; break
      case './crashreport.js': m = crashreport; break
      case './api.js': m = { globalOf() {}, apiOf() {} }; break
      case './atlas.js': m = function () {}; break
      case './random.js': m = Object.assign({}, random, { seed: () => Promise.resolve({ secure: true, stop() {} }) }); break
      case './wasm_exec.js': m = function (g) {
        g.fs = { writeSync(fd, buf) { return buf.length } }
        g.Go = function () {
          this.importObject = {}
          this.exit = () => {}
          this.run = () => {
            mgEnvLog.push(Object.assign({}, this.env))
            g.nsgoMP.ready()
            return new Promise(() => {})
          }
        }
      }; break
      default: throw new Error('require ' + name)
    }
    loaded[name] = m
    return m
  }
  const mg = loadMod(mgSrc, req)
  const host = {
    api: base,
    screen: { width: 375, height: 812, getContext() { return null } },
    loadSubpackage: () => Promise.resolve(),
    instantiate: () => Promise.resolve({ instance: {} }),
    device: () => ({ width: 375, height: 812, pixelRatio: 2, dark: false }),
    measure: () => 0,
    setTimeout: () => 1,
    clearTimeout() {},
    requestFrame: () => 1,
    cancelFrame() {},
    on(name, fn) { if (typeof base[name] === 'function') base[name](fn) },
    off(name, fn) { if (typeof base[name] === 'function') base[name](fn) },
  }
  mg.start(host).then((g) => { mgGame = g }, (e) => { mgErr = e })
}
`
	if _, err := vm.RunString(script); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
if (rtErr) throw rtErr
check(rtApp1 && rtEnvLog.length === 1 && rtEnvLog[0].NSGO_CRASH_LAUNCH, 'runtime did not set NSGO_CRASH_LAUNCH')
rtState.listeners.onError[0]('runtime crash 1')
rtApp1.stop()
rtMod.start({ setData() {} }, rtHost).then((a) => { rtApp2 = a }, (e) => { rtErr = e })

if (mgErr) throw mgErr
check(mgGame && mgEnvLog.length === 1 && mgEnvLog[0].NSGO_CRASH_LAUNCH, 'minigame did not set NSGO_CRASH_LAUNCH')
mgState.listeners.onError[0]('game crash 1')
mgGame.stop()
const mgEntries = parseAll(mgState.data, 'nsgo-crash:dev.mg:')
check(mgEntries.length === 1 && mgEntries[0].header.platform === 'minigame_wechat', 'minigame crash platform = ' + (mgEntries[0] && mgEntries[0].header.platform))
`); err != nil {
		t.Fatal(err)
	}
	if _, err := vm.RunString(`
if (rtErr) throw rtErr
check(rtApp2 && rtEnvLog.length === 2 && rtEnvLog[1].NSGO_CRASH_LAUNCH !== rtEnvLog[0].NSGO_CRASH_LAUNCH, 'second launch did not get distinct NSGO_CRASH_LAUNCH')
rtApp2.stop()
const entries = parseAll(rtState.data, 'nsgo-crash:dev.rt:')
check(entries.length === 1 && entries[0].header.launch === rtEnvLog[0].NSGO_CRASH_LAUNCH, 'runtime crash not recorded with launch 1')
`); err != nil {
		t.Fatal(err)
	}
}
