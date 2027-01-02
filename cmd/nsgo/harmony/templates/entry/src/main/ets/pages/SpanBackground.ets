// Paint carried by a text run, in points or percentages of each font box.
export interface SpanBackgroundPaint {
  c: string;
  r?: number;
  t?: number;
  b?: number;
  tp?: boolean;
  bp?: boolean;
}

export interface SpanBand {
  x: number;
  y: number;
  width: number;
  height: number;
  radius: number;
  color: string;
}

export interface SpanRange {
  start: number;
  end: number;
}

export interface SpanRectangle {
  left: number;
  top: number;
  right: number;
  bottom: number;
}

export interface SpanPoint {
  x: number;
  y: number;
}

export interface SpanQuadSegment {
  cx: number;
  cy: number;
  x: number;
  y: number;
}

export interface SpanDashPattern {
  dash: number;
  gap: number;
}

export interface PositionedRunMetrics {
  left: number;
  top: number;
  right: number;
  bottom: number;
  baseline: number;
  descent: number;
}

// positionedRunMetrics returns the vp box, baseline and descent of an
// explicitly positioned run (used for tabbed text runs in SpanTextView).
export function positionedRunMetrics(x: number, y: number, w: number, h: number, fontSize: number): PositionedRunMetrics {
  const fs = fontSize > 0 ? fontSize : 16;
  const height = h > 0 ? h : fs * 1.2;
  const width = Math.max(0, w);
  const baseline = y + height / 2 + 0.3 * fs;
  const descent = Math.max(y + height - baseline, 0.2 * fs);
  return { left: x, top: y, right: x + width, bottom: y + height, baseline: baseline, descent: descent };
}

// internal/driver's TextDecorationStyle values.
export const DEC_STYLE_SOLID: number = 1;
export const DEC_STYLE_DOUBLE: number = 2;
export const DEC_STYLE_DOTTED: number = 3;
export const DEC_STYLE_DASHED: number = 4;
export const DEC_STYLE_WAVY: number = 5;
export const DEC_STYLE_ZIGZAG: number = 6;

// One native line may contain several font runs, including emoji fallback. Join touching boxes before rounding so their internal edges stay square.
export function joinSpanBoxes(rects: SpanRectangle[]): SpanRectangle[] {
  const sorted = rects.slice().sort((a: SpanRectangle, b: SpanRectangle) => a.left - b.left);
  const out: SpanRectangle[] = [];
  sorted.forEach((rect: SpanRectangle) => {
    const last = out.length > 0 ? out[out.length - 1] : undefined;
    if (last !== undefined && rect.left <= last.right + 0.01 && rect.top < last.bottom && rect.bottom > last.top) {
      last.left = Math.min(last.left, rect.left);
      last.top = Math.min(last.top, rect.top);
      last.right = Math.max(last.right, rect.right);
      last.bottom = Math.max(last.bottom, rect.bottom);
    } else {
      out.push({ left: rect.left, top: rect.top, right: rect.right, bottom: rect.bottom });
    }
  });
  return out;
}

// spanLineRange clips a run to the visible characters of one native line. JavaScript and ArkUI both address the text with UTF-16 offsets.
export function spanLineRange(value: string, lineStart: number, lineEnd: number,
  runStart: number, runEnd: number): SpanRange | undefined {
  let end = Math.min(value.length, lineEnd);
  while (end > lineStart && /\s/.test(value.charAt(end - 1))) {
    end--;
  }
  const start = Math.max(lineStart, runStart);
  end = Math.min(end, runEnd);
  return end > start ? { start: start, end: end } : undefined;
}

// backgroundBand resolves insets after native layout supplied a font box. It changes only paint, leaving the text's dimensions and selection alone.
export function backgroundBand(left: number, top: number, right: number, bottom: number,
  paint: SpanBackgroundPaint): SpanBand | undefined {
  const fullHeight = bottom - top;
  const topInset = Math.min(fullHeight, Math.max(0, (paint.t ?? 0) * (paint.tp ? fullHeight / 100 : 1)));
  const bottomInset = Math.min(fullHeight, Math.max(0, (paint.b ?? 0) * (paint.bp ? fullHeight / 100 : 1)));
  const height = fullHeight - topInset - bottomInset;
  const width = right - left;
  if (width <= 0 || height <= 0) {
    return undefined;
  }
  return { x: left, y: top + topInset, width: width, height: height,
    radius: Math.max(0, Math.min(paint.r ?? 0, width / 2, height / 2)), color: paint.c };
}

export function decorationThickness(explicitThickness: number, fontSize: number): number {
  return explicitThickness > 0 ? explicitThickness : Math.max(fontSize / 14, 1);
}

// underlineTopOffset matches driver.TextStyle.UnderlineTop: an explicit offset
// wins; otherwise leave clearance below descenders including double lines and
// wave/zigzag peaks.
export function underlineTopOffset(fontSize: number, thickness: number, descent: number,
  style: number, explicitOffset: number | undefined): number {
  if (explicitOffset !== undefined) {
    return explicitOffset;
  }
  const fontTop = fontSize * 0.1;
  if (!(descent > 0)) {
    return fontTop;
  }
  let clearance = Math.max(thickness, 1);
  if (style === DEC_STYLE_DOUBLE) {
    clearance += thickness;
  } else if (style === DEC_STYLE_WAVY || style === DEC_STYLE_ZIGZAG) {
    clearance += Math.max(thickness, 1);
  }
  return Math.max(fontTop, descent + clearance);
}

// zigzagPoints returns the vertices of a 45° triangular zigzag polyline from
// x0 to x1 centered on y with stroke thickness, linearly interpolated at x1 so
// the stroke never overshoots (matching driver.DecorationZigzagPoints).
export function zigzagPoints(x0: number, x1: number, y: number, thickness: number): SpanPoint[] {
  const pts: SpanPoint[] = [];
  if (x1 <= x0) {
    return pts;
  }
  const t = thickness > 0 ? thickness : 1;
  const amp = Math.max(t, 1);
  const step = 2 * amp;
  pts.push({ x: x0, y: y });
  let cx = x0;
  let cy = y;
  for (let i = 0; ; i++) {
    const nx = x0 + amp + i * step;
    const ny = (i % 2 === 0) ? (y - amp) : (y + amp);
    if (nx >= x1) {
      const f = (x1 - cx) / (nx - cx);
      pts.push({ x: x1, y: cy + f * (ny - cy) });
      return pts;
    }
    pts.push({ x: nx, y: ny });
    cx = nx;
    cy = ny;
  }
}

// wavySegments returns the quadratic Bézier segments of a wavy decoration line
// from x0 to x1 centered on y, subdivided at x1 by de Casteljau's algorithm
// (matching driver.DecorationWavySegments).
export function wavySegments(x0: number, x1: number, y: number, thickness: number): SpanQuadSegment[] {
  const segs: SpanQuadSegment[] = [];
  if (x1 <= x0) {
    return segs;
  }
  const t = thickness > 0 ? thickness : 1;
  const amp = Math.max(t, 1);
  const step = 3 * amp;
  let up = true;
  for (let i = 0; ; i++) {
    const x = x0 + i * step;
    if (x >= x1 || (i > 0 && x1 - x <= 1e-9)) {
      break;
    }
    const nx = Math.min(x + step, x1);
    const u = (nx - x) / step;
    const dy = up ? -amp : amp;
    segs.push({
      cx: x + u * step / 2,
      cy: y + 2 * u * dy,
      x: nx,
      y: y + 4 * u * (1 - u) * dy
    });
    up = !up;
  }
  return segs;
}

// decorationDashes fits complete three-thickness dashes to both ends, matching driver.DecorationDashes.
export function decorationDashes(width: number, thickness: number): SpanDashPattern {
  const dash = 3 * thickness;
  if (!(dash > 0 && width > 2 * dash)) {
    return { dash: Math.max(width, 0), gap: 0 };
  }
  const ideal = 2 * thickness;
  const n = Math.floor((width + ideal) / (dash + ideal));
  const narrow = (width - (n + 1) * dash) / n;
  if (n > 1) {
    const wide = (width - n * dash) / (n - 1);
    if (narrow <= 0 || Math.abs(wide - ideal) < Math.abs(narrow - ideal)) {
      return { dash: dash, gap: wide };
    }
  }
  return { dash: dash, gap: narrow };
}
