// Persistent crash report capture for mini programs (WeChat, QQ, Douyin,
// Alipay) and mini games (WeChat, Douyin). Uses the normalized synchronous
// storage API (api.js) under "nsgo-crash:<appID>:", matching Go's
// driver.KVCrashReportStore wire format and bounds.

'use strict'

const KEY_PREFIX = 'nsgo-crash:'
const MAX_REPORTS = 10
const MAX_TRACE_CHARS = 64 * 1024
const FALLBACK_TRACE_CHARS = 4 * 1024
const TRUNCATED_SUFFIX = '\n... (truncated)'
const TRACE_CAPTURE_LIMIT = 1 << 20
const PANIC_HEADER = /^(?:panic|fatal error): /

let launchSeq = 0

function newLaunchID() {
  return (Date.now() || 1).toString(36) + '-' + (++launchSeq).toString(36)
}

function truncateTrace(trace, limit) {
  if (!trace || trace.length <= limit) return trace
  let keep = limit - TRUNCATED_SUFFIX.length
  if (keep <= 0) return trace.slice(0, limit)
  const code = trace.charCodeAt(keep - 1)
  if (code >= 0xd800 && code <= 0xdbff) keep--
  return trace.slice(0, keep) + TRUNCATED_SUFFIX
}

function formatError(err) {
  if (err == null) return ''
  if (typeof err === 'string') return err.trim()
  if (typeof err === 'object') {
    if (typeof err.stack === 'string' && err.stack.trim()) return err.stack.trim()
    const name = typeof err.name === 'string' ? err.name : ''
    const msg =
      typeof err.message === 'string'
        ? err.message
        : typeof err.errMsg === 'string'
          ? err.errMsg
          : typeof err.errorMessage === 'string'
            ? err.errorMessage
            : ''
    if (name && msg) return name + ': ' + msg
    if (msg) return msg
  }
  try {
    return String(err).trim()
  } catch {
    return ''
  }
}

function createCrashStore(api, opts = {}) {
  const appID = opts && typeof opts.id === 'string' && opts.id ? opts.id : 'default'
  const prefix = KEY_PREFIX + appID + ':'
  const kindPrefix = opts && opts.game ? 'minigame' : 'miniprogram'
  const platSuffix = opts && typeof opts.platform === 'string' && opts.platform ? '_' + opts.platform : ''
  const platform = kindPrefix + platSuffix
  const version = opts && typeof opts.version === 'string' ? opts.version : ''
  const build = opts && typeof opts.build === 'string' ? opts.build : ''
  const launch = opts && typeof opts.launch === 'string' && opts.launch ? opts.launch : newLaunchID()
  const nowFn = opts && typeof opts.now === 'function' ? opts.now : () => Date.now()
  let seq = 0

  function storageReady() {
    return (
      api &&
      typeof api.setStorageSync === 'function' &&
      typeof api.getStorageSync === 'function' &&
      typeof api.removeStorageSync === 'function' &&
      typeof api.getStorageInfoSync === 'function'
    )
  }

  function existingKeys() {
    const items = []
    let keys = []
    try {
      const info = api.getStorageInfoSync()
      if (info && Array.isArray(info.keys)) keys = info.keys
    } catch {
      return []
    }
    for (let i = 0; i < keys.length; i++) {
      const k = keys[i]
      if (typeof k !== 'string' || !k.startsWith(prefix)) continue
      let ts = 0
      let valid = false
      try {
        const raw = api.getStorageSync(k)
        const nl = typeof raw === 'string' ? raw.indexOf('\n') : -1
        if (nl > 0 && nl + 1 < raw.length) {
          const hdr = JSON.parse(raw.slice(0, nl))
          if (hdr && hdr.platform && hdr.kind && typeof hdr.time === 'number' && hdr.time > 0) {
            ts = hdr.time
            valid = true
          }
        }
      } catch {
        // Corrupt entry sorts first so it is evicted first.
      }
      items.push({ key: k, ts, valid })
    }
    items.sort((a, b) => {
      if (a.valid !== b.valid) return a.valid ? 1 : -1
      if (a.ts !== b.ts) return a.ts - b.ts
      return a.key < b.key ? -1 : a.key > b.key ? 1 : 0
    })
    return items.map((it) => it.key)
  }

  return {
    launch,
    prefix,
    platform,
    record(kind, trace) {
      if (!kind || typeof trace !== 'string' || !trace.trim()) return false
      if (!storageReady()) return false
      try {
        const now = nowFn() || 1
        const body = truncateTrace(trace, MAX_TRACE_CHARS)
        const header = JSON.stringify({ platform, version, build, kind, time: now, launch })
        const key = prefix + String(now).padStart(13, '0') + '-' + String(++seq).padStart(4, '0') + '-' + launch
        const existing = existingKeys()
        while (existing.length >= MAX_REPORTS) {
          try {
            api.removeStorageSync(existing.shift())
          } catch {
            break
          }
        }
        const write = (payload) => {
          try {
            api.setStorageSync(key, payload)
            return true
          } catch {
            return false
          }
        }
        const full = header + '\n' + body
        if (write(full)) return true
        while (existing.length > 0) {
          try {
            api.removeStorageSync(existing.shift())
          } catch {
            break
          }
          if (write(full)) return true
        }
        if (body.length > FALLBACK_TRACE_CHARS) {
          return write(header + '\n' + truncateTrace(body, FALLBACK_TRACE_CHARS))
        }
        return false
      } catch {
        return false
      }
    },
  }
}

function watchGo(go, g, crashStore, TextDecoderCtor) {
  if (!crashStore) return null
  let exitCode = null
  let recorded = false
  if (go && typeof go.exit === 'function') {
    const origExit = go.exit
    go.exit = function (code) {
      exitCode = code
      return origExit.call(this, code)
    }
  }
  const decoder = TextDecoderCtor ? new TextDecoderCtor() : null
  let line = ''
  let header = null
  let stack = ''
  if (g && g.fs && typeof g.fs.writeSync === 'function' && decoder) {
    const origWrite = g.fs.writeSync
    g.fs.writeSync = function (fd, buf) {
      if (fd === 2 && buf) {
        try {
          const text = decoder.decode(buf)
          if (header !== null) {
            if (stack.length < TRACE_CAPTURE_LIMIT) stack += text
          } else {
            line += text
            for (let nl; header === null && (nl = line.indexOf('\n')) >= 0; ) {
              const head = line.slice(0, nl)
              line = line.slice(nl + 1)
              if (PANIC_HEADER.test(head)) {
                header = head
                stack = line
                line = ''
              }
            }
          }
        } catch {
          // Never interfere with Go's stderr logging.
        }
      }
      return origWrite.call(this, fd, buf)
    }
  }
  function panicTrace() {
    const message = header !== null ? header : PANIC_HEADER.test(line) ? line : null
    if (message === null) return ''
    const tail = stack.slice(0, TRACE_CAPTURE_LIMIT).replace(/^\n+/, '').trimEnd()
    return tail ? message + '\n\n' + tail : message
  }
  return {
    finish() {
      if (recorded || exitCode === null || exitCode === 0) return
      const trace = panicTrace()
      if (!trace) return
      recorded = true
      crashStore.record('go', trace)
    },
    fail(err) {
      if (recorded) return
      const trace = panicTrace() || formatError(err)
      if (!trace) return
      recorded = true
      crashStore.record('go', trace)
    },
  }
}

function attachHost(host, crashStore) {
  if (!host || !crashStore) return () => {}
  const onError = (err) => {
    const trace = formatError(err && err.error ? err.error : err)
    if (trace) crashStore.record('js', trace)
  }
  const onRejection = (ev) => {
    const reason = formatError(ev && ev.reason !== undefined ? ev.reason : ev)
    crashStore.record('js', reason ? 'Unhandled promise rejection: ' + reason : 'Unhandled promise rejection')
  }
  const unsubs = []
  const listen = (onName, offName, fn) => {
    if (typeof host.on === 'function') host.on(onName, fn)
    else if (host.api && typeof host.api[onName] === 'function') host.api[onName](fn)
    unsubs.push(() => {
      if (typeof host.off === 'function') host.off(offName, fn)
      else if (host.api && typeof host.api[offName] === 'function') host.api[offName](fn)
    })
  }
  listen('onError', 'offError', onError)
  listen('onUnhandledRejection', 'offUnhandledRejection', onRejection)
  return () => {
    for (const unsub of unsubs.splice(0)) {
      try {
        unsub()
      } catch {
        // Ignore teardown failures.
      }
    }
  }
}

module.exports = {
  KEY_PREFIX,
  MAX_REPORTS,
  MAX_TRACE_CHARS,
  FALLBACK_TRACE_CHARS,
  newLaunchID,
  truncateTrace,
  formatError,
  createCrashStore,
  watchGo,
  attachHost,
}
