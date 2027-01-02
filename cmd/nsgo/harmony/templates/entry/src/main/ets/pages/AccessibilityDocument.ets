// Pure ArkTS helpers for custom editors' AccessibilityDocument: parsing the
// "doc" op payload, resolving UTF-16 document ranges onto rendered view pieces
// (matching driver.AccessibilityDocument.Pieces), and computing per-range and
// per-character window rectangles with host-box fallback. Kept free of @kit.*
// imports so host tests execute this exact source directly.

export interface AccessibilityDocSpec {
  t: string;
  s: number;
  e: number;
  r?: number[];
}

export interface AccessibilityPiece {
  view: number;
  from: number;
  to: number;
}

export interface AccessibilityRect {
  x: number;
  y: number;
  w: number;
  h: number;
}

// parseAccessibilityDoc decodes the JSON payload of op "doc" and clamps its
// UTF-16 selection into [0, text.length] with s <= e, returning undefined for
// empty or malformed input.
export function parseAccessibilityDoc(raw: string): AccessibilityDocSpec | undefined {
  if (raw === '') {
    return undefined;
  }
  try {
    const parsed = JSON.parse(raw) as AccessibilityDocSpec;
    if (parsed === null || parsed === undefined || typeof parsed.t !== 'string') {
      return undefined;
    }
    const len = parsed.t.length;
    let s = typeof parsed.s === 'number' && Number.isFinite(parsed.s) ? Math.trunc(parsed.s) : 0;
    let e = typeof parsed.e === 'number' && Number.isFinite(parsed.e) ? Math.trunc(parsed.e) : s;
    if (s > e) {
      const tmp = s;
      s = e;
      e = tmp;
    }
    s = Math.min(Math.max(s, 0), len);
    e = Math.min(Math.max(e, s), len);
    const runs = Array.isArray(parsed.r) ? parsed.r : undefined;
    return { t: parsed.t, s: s, e: e, r: runs };
  } catch (_e) {
    return undefined;
  }
}

function runOffset(runs: number[], i: number, offset: number): number {
  const start = runs[i];
  const end = runs[i + 1];
  const from = runs[i + 3];
  const to = runs[i + 4];
  if (end - start === to - from) {
    return from + offset - start;
  }
  return offset > start ? to : from;
}

// documentPieces maps UTF-16 range [start, end) of doc onto the views and text
// sub-ranges that display it, matching driver.AccessibilityDocument.Pieces.
export function documentPieces(doc: AccessibilityDocSpec | undefined, start: number, end: number): AccessibilityPiece[] {
  if (doc === undefined || doc.r === undefined || doc.r.length < 5) {
    return [];
  }
  const runs = doc.r;
  let a = start;
  let b = end;
  if (a > b) {
    const tmp = a;
    a = b;
    b = tmp;
  }
  if (a === b) {
    let found = -1;
    for (let i = 0; i + 4 < runs.length; i += 5) {
      if (runs[i] <= a && a < runs[i + 1]) {
        found = i;
        break;
      }
      if (runs[i] <= a && a === runs[i + 1]) {
        found = i;
      }
    }
    if (found < 0) {
      return [];
    }
    const o = runOffset(runs, found, a);
    return [{ view: runs[found + 2], from: o, to: o }];
  }
  const out: AccessibilityPiece[] = [];
  for (let i = 0; i + 4 < runs.length; i += 5) {
    const rStart = runs[i];
    const rEnd = runs[i + 1];
    if (rStart >= b || rEnd <= a) {
      continue;
    }
    let from = runs[i + 3];
    let to = runs[i + 4];
    if (rEnd - rStart === to - from) {
      from = runOffset(runs, i, Math.max(a, rStart));
      to = runOffset(runs, i, Math.min(b, rEnd));
    }
    const view = runs[i + 2];
    const n = out.length;
    if (n > 0 && out[n - 1].view === view && out[n - 1].to === from) {
      out[n - 1].to = to;
      continue;
    }
    out.push({ view: view, from: from, to: to });
  }
  return out;
}

// unionRects returns the smallest bounding rectangle covering all rects with
// non-negative size, or undefined when none exist.
export function unionRects(rects: AccessibilityRect[]): AccessibilityRect | undefined {
  let has = false;
  let minX = 0;
  let minY = 0;
  let maxX = 0;
  let maxY = 0;
  for (let i = 0; i < rects.length; i++) {
    const r = rects[i];
    if (r.w <= 0 && r.h <= 0) {
      continue;
    }
    const x2 = r.x + Math.max(r.w, 0);
    const y2 = r.y + Math.max(r.h, 0);
    if (!has) {
      has = true;
      minX = r.x;
      minY = r.y;
      maxX = x2;
      maxY = y2;
    } else {
      minX = Math.min(minX, r.x);
      minY = Math.min(minY, r.y);
      maxX = Math.max(maxX, x2);
      maxY = Math.max(maxY, y2);
    }
  }
  if (!has) {
    return undefined;
  }
  return { x: minX, y: minY, w: maxX - minX, h: maxY - minY };
}

// documentRangeBounds returns the window-coordinate rectangles covering UTF-16
// range [start, end) in doc, falling back to hostBox when no mounted run shows
// the range (such as a block break).
export function documentRangeBounds(
  doc: AccessibilityDocSpec | undefined,
  start: number,
  end: number,
  measurePiece: (view: number, from: number, to: number) => AccessibilityRect[],
  hostBox: () => AccessibilityRect | undefined
): AccessibilityRect[] {
  if (doc === undefined) {
    return [];
  }
  const pieces = documentPieces(doc, start, end);
  const out: AccessibilityRect[] = [];
  for (let i = 0; i < pieces.length; i++) {
    const p = pieces[i];
    const rects = measurePiece(p.view, p.from, p.to);
    for (let j = 0; j < rects.length; j++) {
      if (rects[j].w > 0 || rects[j].h > 0) {
        out.push(rects[j]);
      }
    }
  }
  if (out.length === 0) {
    const fallback = hostBox();
    if (fallback !== undefined && (fallback.w > 0 || fallback.h > 0)) {
      out.push(fallback);
    }
  }
  return out;
}

// documentCharacterBounds returns one bounding rectangle per UTF-16 code unit
// in [start, start+length), or undefined for units shown by no run.
export function documentCharacterBounds(
  doc: AccessibilityDocSpec | undefined,
  start: number,
  length: number,
  measurePiece: (view: number, from: number, to: number) => AccessibilityRect[]
): Array<AccessibilityRect | undefined> {
  if (doc === undefined || start < 0 || length <= 0 || start >= doc.t.length) {
    return [];
  }
  const count = Math.min(length, doc.t.length - start);
  const out: Array<AccessibilityRect | undefined> = [];
  for (let i = 0; i < count; i++) {
    const pieces = documentPieces(doc, start + i, start + i + 1);
    const rects: AccessibilityRect[] = [];
    for (let p = 0; p < pieces.length; p++) {
      const part = measurePiece(pieces[p].view, pieces[p].from, pieces[p].to);
      for (let j = 0; j < part.length; j++) {
        rects.push(part[j]);
      }
    }
    out.push(unionRects(rects));
  }
  return out;
}
