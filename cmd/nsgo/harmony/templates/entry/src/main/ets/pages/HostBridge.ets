// Pure ArkTS helpers for Bridge.measure and coalesced ArkWeb runJavaScript
// input dispatch. Kept free of @kit.* and @ohos.* imports so host tests
// execute this exact source directly.

export interface MeasureTextRequest {
  textContent: string;
  fontSize: number;
  fontWeight: number;
  italic: boolean;
  fontFamily?: string;
  constraintWidth?: number;
  textIndent?: number;
}

export interface MeasureTextSize {
  width: number;
  height: number;
}

// measureTextJSON measures text via measureFn (returning pixel dimensions,
// matching @ohos.measure's MeasureText.measureTextSize) and formats "[w,h]"
// in vp. It forwards fontFamily when non-empty and measures unwrapped first so
// text that already fits within width (including explicit newlines) avoids a
// redundant second measureTextSize call. A positive indent starts the first
// line that far in, as the Text draws it (textIndent).
export function measureTextJSON(
  text: string,
  size: number,
  weight: number,
  italic: boolean,
  family: string,
  width: number,
  indent: number,
  pxToVp: (px: number) => number,
  measureFn: (opts: MeasureTextRequest) => MeasureTextSize
): string {
  const opts: MeasureTextRequest = {
    textContent: text,
    fontSize: size,
    fontWeight: weight,
    italic: italic
  };
  if (family !== '') {
    opts.fontFamily = family;
  }
  if (indent > 0) {
    opts.textIndent = indent;
  }
  const own = measureFn(opts);
  const ownPxW = Number(own.width);
  const ownVpW = pxToVp(ownPxW);
  if (width <= 0 || ownVpW <= width) {
    return '[' + ownVpW + ',' + pxToVp(Number(own.height)) + ']';
  }
  const wrapped: MeasureTextRequest = {
    textContent: text,
    fontSize: size,
    fontWeight: weight,
    italic: italic,
    constraintWidth: width
  };
  if (family !== '') {
    wrapped.fontFamily = family;
  }
  if (indent > 0) {
    wrapped.textIndent = indent;
  }
  const sw = measureFn(wrapped);
  const w = Math.min(Number(sw.width), ownPxW);
  return '[' + pxToVp(w) + ',' + pxToVp(Number(sw.height)) + ']';
}

// clipPathCommands is the SVG path a PathShape clips a view to: the rounded
// rectangle p holds in vp (x, y, width, height, then the top left, top
// right, bottom right and bottom left corners), in px as PathShape takes
// it; for none, a rectangle far past any view, which clips nothing.
export function clipPathCommands(p: number[], vpToPx: (vp: number) => number): string {
  if (p.length < 8) {
    return 'M-100000 -100000 H100000 V100000 H-100000 Z';
  }
  const x = vpToPx(p[0]);
  const y = vpToPx(p[1]);
  const w = vpToPx(p[2]);
  const h = vpToPx(p[3]);
  const tl = vpToPx(p[4]);
  const tr = vpToPx(p[5]);
  const br = vpToPx(p[6]);
  const bl = vpToPx(p[7]);
  const arc = (r: number, ex: number, ey: number): string =>
    r > 0 ? ' A' + r + ' ' + r + ' 0 0 1 ' + ex + ' ' + ey : '';
  return 'M' + (x + tl) + ' ' + y +
    ' H' + (x + w - tr) + arc(tr, x + w, y + tr) +
    ' V' + (y + h - br) + arc(br, x + w - br, y + h) +
    ' H' + (x + bl) + arc(bl, x, y + h - bl) +
    ' V' + (y + tl) + arc(tl, x + tl, y) + ' Z';
}

interface DispatchEntry {
  key: string;
  script: string;
}

// CoalescingDispatcher serializes ArkWeb runJavaScript evaluations so at most
// one input/event script is in flight at a time. Coalescable continuous streams
// (TouchMove, per-view scroll, per-view zoom) overwrite their pending entry in
// place while discrete events (Down/Up/Cancel, scroll phase transitions, taps,
// keys, replies) stay lossless and freeze earlier coalescable entries so causal
// order is preserved.
export class CoalescingDispatcher {
  private readonly run: (script: string) => Promise<string>;
  private queue: DispatchEntry[] = [];
  private active: Map<string, DispatchEntry> = new Map<string, DispatchEntry>();
  private inFlight: boolean = false;

  constructor(run: (script: string) => Promise<string>) {
    this.run = run;
  }

  enqueue(script: string): void {
    this.active.clear();
    this.queue.push({ key: '', script: script });
    this.drain();
  }

  enqueueCoalesced(key: string, script: string): void {
    const existing = this.active.get(key);
    if (existing !== undefined) {
      existing.script = script;
      return;
    }
    const entry: DispatchEntry = { key: key, script: script };
    this.active.set(key, entry);
    this.queue.push(entry);
    this.drain();
  }

  pendingCount(): number {
    return this.queue.length;
  }

  isInFlight(): boolean {
    return this.inFlight;
  }

  private drain(): void {
    while (!this.inFlight && this.queue.length > 0) {
      const entry = this.queue.shift();
      if (entry === undefined) {
        return;
      }
      if (entry.key !== '' && this.active.get(entry.key) === entry) {
        this.active.delete(entry.key);
      }
      this.inFlight = true;
      let settled = false;
      const finish = (): void => {
        if (settled) {
          return;
        }
        settled = true;
        this.inFlight = false;
        this.drain();
      };
      try {
        this.run(entry.script).then(finish).catch(finish);
      } catch (_e) {
        settled = true;
        this.inFlight = false;
      }
    }
  }
}

// The pointer kinds as NSGo's driver numbers them (driver.PointerKind);
// 0 leaves a touch's device to the engine, a finger at the default
// pressure.
export const POINTER_TOUCH = 2;
export const POINTER_PEN = 3;

// touchDeviceJSON is the fields nsgoTouches reads for a touch a TouchEvent
// is about: its device's kind, pressure and tilt in degrees, each written
// as a finite number so the list stays JSON.
export function touchDeviceJSON(kind: number, pressure: number, tiltX: number, tiltY: number): string {
  return ',"k":' + kind + ',"p":' + finiteOrZero(pressure) + ',"tx":' + finiteOrZero(tiltX) +
    ',"ty":' + finiteOrZero(tiltY);
}

function finiteOrZero(n: number): number {
  return Number.isFinite(n) ? n : 0;
}

// TEXT_SHEAR is the device-space shear textShear gives geometric-precision
// text: four times the 1/4096 under which Skia counts a transform
// axis-aligned and rounds glyphs to whole pixels down, while a run 500
// pixels wide tilts by under half a pixel end to end, as the web's player
// does (canvas2d's textShear).
export const TEXT_SHEAR = 1 / 1024;

// textShear is the transform(1, e, 0, 1, 0, f) that shears a run's y by x
// around its middle, so ArkUI's canvas, which has no textRendering, places
// its glyphs at fractional pixels on both axes: [e, f] for a context whose
// transform is a, b, c, d in units of density pixels and text drawn at x
// whose ink measures left and right of it; [] when the transform is
// degenerate.
export function textShear(a: number, b: number, c: number, d: number, density: number,
  x: number, left: number, right: number): number[] {
  const scale = Math.sqrt(Math.abs(a * d - b * c)) * density;
  if (!(scale > 0) || !Number.isFinite(scale)) {
    return [];
  }
  let mid = x;
  if (Number.isFinite(left) && Number.isFinite(right)) {
    mid += (right - left) / 2;
  }
  const e = TEXT_SHEAR / scale;
  return [e, -e * mid];
}
