package dev.oneo.nsgo;

import java.util.ArrayList;
import java.util.Arrays;

/**
 * Blurred canvas shadows drawn from cached masks instead of blurred per draw:
 * the keys, stretchable straight-side bands and cache of {@link CanvasNode}'s
 * fill shadows.
 *
 * <p>{@code Paint.setShadowLayer} makes Skia blur each shadowed shape in an
 * offscreen render target; Skia's own mask cache is keyed on subpixel position,
 * so moving shadowed shapes churn GPU scratch targets every frame. A solid
 * fill's shadow depends only on the shape and blur: {@link CanvasNode} blurs it
 * once into an {@code ALPHA_8} bitmap and draws it tinted with the shadow color
 * (one mask serves every shadow color and global alpha).
 *
 * <p>Shapes that differ only in the length of straight sides share one mask: a
 * band crossed only by straight lines across an axis is shortened to
 * {@code 2 * pad + 1} pixels (plus phase rounding) and drawn in slices with its
 * middle row or column repeated.
 *
 * <p>Pure Java (no {@code android.*} imports) so host JVM tests cover keys,
 * bands, shortening and eviction directly. UI thread only.
 */
final class CanvasShadows {
    /** Shapes with more path elements keep Skia's shadow layer. */
    static final int MAX_ELEMENTS = 256;
    /** Masks kept, and their pixels (bytes, as {@code ALPHA_8}). */
    static final int MAX_ENTRIES = 128;
    static final long MAX_PIXELS = 8L << 20;
    /** A larger mask keeps Skia's shadow layer. */
    static final int MAX_SIDE = 1024;
    /** Deviations (device pixels) from which masks are placed at whole pixels (blur of 24 px). */
    static final float WHOLE_PIXEL_SIGMA = 12f;
    /** A mask drawn this recently is in use and is not evicted for another. */
    static final long IN_USE_NANOS = 250_000_000L;

    /** Path verbs of a {@link Shape}. */
    static final int MOVE = 0, LINE = 1, QUAD = 2, CUBIC = 3, CLOSE = 4;

    /** The UI thread's shared cache. */
    static final CanvasShadows UI = new CanvasShadows();

    /** Lets go of the UI thread's masks under memory pressure (UI thread). */
    static void clearCaches() {
        UI.clear();
    }

    /**
     * A path's elements as the player adds them to its {@code Path}, in view
     * space (the canvas transform applied), allocated once per player.
     */
    static final class Shape {
        final int[] verbs = new int[MAX_ELEMENTS];
        final float[] points = new float[MAX_ELEMENTS * 6];
        int verbCount, pointCount;
        /** More than {@link #MAX_ELEMENTS} elements: not cached. */
        boolean overflow;

        void reset() {
            verbCount = 0;
            pointCount = 0;
            overflow = false;
        }

        /** Adds an element of {@code verb} with its {@code n} points from {@code pts} (x, y pairs). */
        void add(int verb, float[] pts, int n) {
            if (verbCount == MAX_ELEMENTS) {
                overflow = true;
                return;
            }
            verbs[verbCount++] = verb;
            for (int k = 0; k < 2 * n; k++) points[pointCount++] = pts[k];
        }
    }

    static final class Entry {
        final int[] key;
        final int hash;
        /** The blurred mask (a {@code Bitmap}) and how far it reaches past the shape's bounds. */
        final Object mask;
        final int margin;
        final int pixels;
        long used, usedAt;

        Entry(int[] key, int hash, Object mask, int margin, int pixels) {
            this.key = key;
            this.hash = hash;
            this.mask = mask;
            this.margin = margin;
            this.pixels = pixels;
        }
    }

    private final ArrayList<Entry> entries = new ArrayList<>();
    private long pixels, clock;

    /**
     * The key: verbs and coordinates (1/64 pixels from the bounds' start, bands
     * shortened), then {@link #TRAILER} words: fill rule, deviation, quarters
     * and the bands' middle columns and rows.
     */
    final int[] key = new int[MAX_ELEMENTS * 7 + TRAILER];
    static final int TRAILER = 6;
    int keyLength, hash;
    /** The whole pixel and quarter where the shadow's bounds start, and the mask's margin and size. */
    int originX, originY, quarterX, quarterY, margin, maskWidth, maskHeight;
    /**
     * Stretchable bands ({@link #prepare}): the mask's column and row repeated,
     * -1 for none, and how many more times they are drawn.
     */
    int bandColumn, bandRow, extraX, extraY;

    /** 1/64 of a pixel: the unit of keys and bands. */
    private static final int UNIT = 64;

    // Scratch buffers so lookups allocate nothing.
    private final int[] units = new int[MAX_ELEMENTS * 6];
    private final int[] segmentFrom = new int[MAX_ELEMENTS * 2];
    private final int[] segmentFirst = new int[MAX_ELEMENTS * 2];
    private final int[] segmentLast = new int[MAX_ELEMENTS * 2];
    private final boolean[] segmentLine = new boolean[MAX_ELEMENTS * 2];
    private int segmentCount;
    private final int[] values = new int[MAX_ELEMENTS * 3];
    private long[] crossing = new long[MAX_ELEMENTS * 2];
    private long[] previous = new long[MAX_ELEMENTS * 2];
    private int crossingCount, previousCount;
    /** The band {@link #band} found, and the shortened band {@link #shorten} made (1/64 pixels). */
    int bandStart, bandEnd, bandLength, bandShift, bandRemoved;

    /**
     * Keys the shadow of filling {@code shape} at {@code scale} device pixels
     * per view point, blurred by {@code sigma} device pixels and moved by
     * {@code offsetX}, {@code offsetY} device pixels. False when not cached.
     */
    boolean prepare(Shape shape, float scale, float sigma, boolean evenOdd, float offsetX, float offsetY) {
        if (shape.overflow || shape.pointCount == 0 || !(sigma >= 0) || Float.isInfinite(sigma)
                || !(scale > 0) || Float.isInfinite(scale)) {
            return false;
        }
        int count = shape.pointCount;
        float[] p = shape.points;
        float loX = Float.POSITIVE_INFINITY, loY = Float.POSITIVE_INFINITY;
        float hiX = Float.NEGATIVE_INFINITY, hiY = Float.NEGATIVE_INFINITY;
        for (int k = 0; k < count; k += 2) {
            float x = p[k] * scale, y = p[k + 1] * scale;
            if (x != x || y != y) return false;
            loX = Math.min(loX, x);
            hiX = Math.max(hiX, x);
            loY = Math.min(loY, y);
            hiY = Math.max(hiY, y);
        }
        if (!(hiX - loX < 1e7f && hiY - loY < 1e7f)) return false;
        for (int k = 0; k < count; k += 2) {
            units[k] = round(((double) p[k] * scale - loX) * UNIT);
            units[k + 1] = round(((double) p[k + 1] * scale - loY) * UNIT);
        }
        segments(shape);
        int sigma16 = round(sigma * 16.0);
        int m = margin(sigma16 / 16f);
        int steps = sigma >= WHOLE_PIXEL_SIGMA ? 1 : 4;
        int pad = m - 1;
        int minLength = (2 * pad + 1) * UNIT;
        int startX = 0, endX = 0, startY = 0, endY = 0, farX = 0, farY = 0;
        double endRealX = 0, endRealY = 0;
        margin = m;
        for (int axis = 0; axis < 2; axis++) {
            float lo = axis == 0 ? loX : loY, hi = axis == 0 ? hiX : hiY;
            float shadowAt = lo + (axis == 0 ? offsetX : offsetY);
            if (!(Math.abs(shadowAt) < 1e7f)) return false;
            long ph = phase(shadowAt, steps);
            int pixel = (int) (ph >> 8), quarter = (int) (ph & 0xff);
            int error = round(((double) shadowAt - pixel - quarter / 4.0) * UNIT);
            boolean banded = band(shape, axis, count / 2, minLength)
                    && shorten(bandStart, bandEnd, minLength, error, steps);
            int cut = banded
                    ? (int) Math.floor(bandStart / (double) UNIT + quarter / 4.0 + m + bandLength / (double) UNIT / 2)
                    : -1;
            float size = hi - lo - (banded ? bandShift / (float) UNIT : 0);
            if (!(size + 2 * m + 1 <= MAX_SIDE)) return false;
            if (axis == 0) {
                originX = pixel;
                quarterX = quarter;
                bandColumn = cut;
                extraX = banded ? bandRemoved : 0;
                startX = bandStart;
                endX = bandEnd;
                farX = bandStart + bandLength;
                if (banded) endRealX = endReal(shape, scale, 0, lo, bandEnd);
            } else {
                originY = pixel;
                quarterY = quarter;
                bandRow = cut;
                extraY = banded ? bandRemoved : 0;
                startY = bandStart;
                endY = bandEnd;
                farY = bandStart + bandLength;
                if (banded) endRealY = endReal(shape, scale, 1, lo, bandEnd);
            }
        }
        int n = 0, at = 0, extentX = 0, extentY = 0;
        for (int v = 0; v < shape.verbCount; v++) {
            int verb = shape.verbs[v];
            key[n++] = verb;
            int points = verb == MOVE || verb == LINE ? 1 : verb == QUAD ? 2 : verb == CUBIC ? 3 : 0;
            for (int k = 0; k < points; k++, at += 2) {
                key[n++] = bandColumn < 0 ? units[at]
                        : shifted(units[at], (double) p[at] * scale - loX, startX, endX, endRealX, farX);
                key[n++] = bandRow < 0 ? units[at + 1]
                        : shifted(units[at + 1], (double) p[at + 1] * scale - loY, startY, endY, endRealY, farY);
                extentX = Math.max(extentX, key[n - 2]);
                extentY = Math.max(extentY, key[n - 1]);
            }
        }
        maskWidth = (int) Math.ceil(extentX / (double) UNIT + 2 * m + 1);
        maskHeight = (int) Math.ceil(extentY / (double) UNIT + 2 * m + 1);
        if (maskWidth > MAX_SIDE + 1 || maskHeight > MAX_SIDE + 1) return false;
        key[n++] = evenOdd ? 1 : 0;
        key[n++] = sigma16;
        key[n++] = quarterX;
        key[n++] = quarterY;
        key[n++] = bandColumn;
        key[n++] = bandRow;
        keyLength = n;
        int h = 1;
        for (int k = 0; k < n; k++) h = 31 * h + key[k];
        hash = h;
        return true;
    }

    /** Rounds {@code v} half away from zero. */
    static int round(double v) {
        return (int) (v < 0 ? -Math.floor(-v + 0.5) : Math.floor(v + 0.5));
    }

    /**
     * A point's coordinate in the key with its band shortened: points past the
     * band are measured from the exact band end so their 1/64-pixel rounding
     * does not depend on the band's length.
     */
    static int shifted(int v, double real, int start, int end, double endReal, int far) {
        if (v >= end) return far + Math.max(0, round((real - endReal) * UNIT));
        if (v > start) return start;
        return v;
    }

    private double endReal(Shape shape, float scale, int axis, float lo, int end) {
        double best = Double.POSITIVE_INFINITY;
        for (int k = axis; k < shape.pointCount; k += 2) {
            if (units[k] == end) best = Math.min(best, (double) shape.points[k] * scale - lo);
        }
        return best;
    }

    private void segments(Shape shape) {
        int n = 0, at = 0, current = -1, start = -1;
        boolean open = false;
        for (int i = 0; i < shape.verbCount; i++) {
            int verb = shape.verbs[i];
            if (verb == MOVE) {
                if (open) n = segment(n, current, start, start, true);
                open = false;
                current = start = at++;
            } else if (verb == CLOSE) {
                if (current >= 0) n = segment(n, current, start, start, true);
                open = false;
                current = start;
            } else {
                int points = verb == LINE ? 1 : verb == QUAD ? 2 : 3;
                if (current >= 0) {
                    n = segment(n, current, at, at + points - 1, verb == LINE);
                    open = true;
                }
                current = at + points - 1;
                if (start < 0) start = at;
                at += points;
            }
        }
        if (open) n = segment(n, current, start, start, true);
        segmentCount = n;
    }

    private int segment(int n, int from, int first, int last, boolean line) {
        segmentFrom[n] = from;
        segmentFirst[n] = first;
        segmentLast[n] = last;
        segmentLine[n] = line;
        return n + 1;
    }

    private boolean straight(int s, int axis) {
        int other = 1 - axis;
        return segmentLine[s] && units[2 * segmentFrom[s] + other] == units[2 * segmentFirst[s] + other];
    }

    private int segmentLow(int s, int axis) {
        int lo = units[2 * segmentFrom[s] + axis];
        for (int k = segmentFirst[s]; k <= segmentLast[s]; k++) lo = Math.min(lo, units[2 * k + axis]);
        return lo;
    }

    private int segmentHigh(int s, int axis) {
        int hi = units[2 * segmentFrom[s] + axis];
        for (int k = segmentFirst[s]; k <= segmentLast[s]; k++) hi = Math.max(hi, units[2 * k + axis]);
        return hi;
    }

    /**
     * Finds the longest stretch, at least {@code minLength} long, along
     * {@code axis} (0: x) crossed only by straight lines across that axis,
     * joining neighboring gaps with identical crossings and no non-straight
     * segment touching the boundary coordinate.
     */
    boolean band(Shape shape, int axis, int points, int minLength) {
        int[] v = values;
        for (int k = 0; k < points; k++) v[k] = units[2 * k + axis];
        Arrays.sort(v, 0, points);
        int distinct = 0;
        for (int k = 0; k < points; k++) {
            if (distinct == 0 || v[k] != v[distinct - 1]) v[distinct++] = v[k];
        }
        boolean found = false, running = false;
        int from = 0;
        previousCount = 0;
        for (int k = 0; k + 1 < distinct; k++) {
            int start = v[k], end = v[k + 1];
            if (!crossings(axis, start, end)) {
                running = false;
                continue;
            }
            if (!(running && sameCrossings() && !touched(axis, start))) from = start;
            running = true;
            long[] t = crossing;
            crossing = previous;
            previous = t;
            previousCount = crossingCount;
            if (end - from >= minLength && (!found || end - from > bandEnd - bandStart)) {
                bandStart = from;
                bandEnd = end;
                found = true;
            }
        }
        return found;
    }

    private boolean crossings(int axis, int start, int end) {
        int other = 1 - axis;
        crossingCount = 0;
        for (int s = 0; s < segmentCount; s++) {
            if (segmentLow(s, axis) > start || segmentHigh(s, axis) < end) continue;
            if (!straight(s, axis)) return false;
            int across = units[2 * segmentFrom[s] + other];
            int direction = Integer.signum(units[2 * segmentFirst[s] + axis] - units[2 * segmentFrom[s] + axis]);
            crossing[crossingCount++] = ((long) across << 2) | (direction + 1);
        }
        Arrays.sort(crossing, 0, crossingCount);
        return true;
    }

    private boolean sameCrossings() {
        if (crossingCount != previousCount) return false;
        for (int k = 0; k < crossingCount; k++) {
            if (crossing[k] != previous[k]) return false;
        }
        return true;
    }

    private boolean touched(int axis, int at) {
        for (int s = 0; s < segmentCount; s++) {
            if (segmentLow(s, axis) <= at && segmentHigh(s, axis) >= at && !straight(s, axis)) return true;
        }
        return false;
    }

    /**
     * Shortens a band from {@code start} to {@code end} (1/64 pixels) to
     * {@code minLength} plus a whole number of phase steps (half-to-even) that
     * lands the far end within half a step of its place, counting the start
     * phase {@code error}. Returns false when fewer than 1 whole pixel is removed.
     */
    boolean shorten(int start, int end, int minLength, int error, int steps) {
        int excess = end - start - minLength;
        int target = excess + error;
        int removed = Math.floorDiv(target, UNIT);
        int scaled = (target - removed * UNIT) * steps;
        int kept = scaled / UNIT, rest = scaled % UNIT;
        if (rest * 2 > UNIT || (rest * 2 == UNIT && kept % 2 == 1)) kept++;
        if (kept >= steps) {
            removed++;
            kept = 0;
        }
        kept = kept * UNIT / steps;
        if (removed < 1) return false;
        bandLength = minLength + kept;
        bandShift = excess - kept;
        bandRemoved = removed;
        return true;
    }

    /** How far past a shape its shadow mask reaches for a deviation of {@code sigma}. */
    static int margin(float sigma) {
        return (int) Math.ceil(sigma * 3) + 2;
    }

    /**
     * Packs the whole pixel at or below {@code at} and its quarter-pixel phase
     * (0–3) in {@code steps} per pixel (4, or 1 for whole pixels) as
     * {@code pixel << 8 | quarter}.
     */
    static long phase(float at, int steps) {
        double floor = Math.floor(at);
        double step = Math.floor((at - floor) * steps + 0.5);
        long pixel = (long) floor;
        if (step >= steps) return (pixel + 1) << 8;
        return (pixel << 8) | (long) (step * 4 / steps);
    }

    /**
     * Computes source and target slices along one axis for a mask of
     * {@code size} pixels drawn at {@code at}, repeating pixel {@code line}
     * {@code extra} additional times (-1: no band). Writes 4 ints per slice
     * (srcStart, srcEnd, dstStart, dstEnd) into {@code out} and returns the count.
     */
    static int slices(int[] out, int size, int at, int line, int extra) {
        if (line < 0 || line >= size || extra <= 0) {
            out[0] = 0; out[1] = size; out[2] = at; out[3] = at + size;
            return 4;
        }
        out[0] = 0; out[1] = line + 1; out[2] = at; out[3] = at + line + 1;
        out[4] = line; out[5] = line + 1; out[6] = at + line + 1; out[7] = at + line + 1 + extra;
        int n = 8;
        if (line + 1 < size) {
            out[8] = line + 1; out[9] = size; out[10] = at + line + 1 + extra; out[11] = at + size + extra;
            n = 12;
        }
        return n;
    }

    /** Returns the cached mask for the last prepared key, marked drawn at {@code now}, or null. */
    Entry find(long now) {
        clock++;
        for (int k = 0, n = entries.size(); k < n; k++) {
            Entry e = entries.get(k);
            if (e.hash != hash || e.key.length != keyLength) continue;
            boolean same = true;
            for (int j = 0; j < keyLength && same; j++) same = e.key[j] == key[j];
            if (same) {
                e.used = clock;
                e.usedAt = now;
                return e;
            }
        }
        return null;
    }

    /**
     * Whether a mask of {@code pixels} may enter at {@code now} without
     * evicting any mask drawn within {@link #IN_USE_NANOS}.
     */
    boolean admits(int pixels, long now) {
        int count = entries.size() + 1;
        long total = this.pixels + pixels;
        if (count <= MAX_ENTRIES && total <= MAX_PIXELS) return true;
        for (int k = 0, n = entries.size(); k < n; k++) {
            Entry e = entries.get(k);
            if (now - e.usedAt >= IN_USE_NANOS) {
                count--;
                total -= e.pixels;
            }
        }
        return count <= MAX_ENTRIES && total <= MAX_PIXELS;
    }

    /** Inserts {@code mask} for the last prepared key at {@code now}, evicting LRU entries past limits. */
    Entry insert(Object mask, int pixels, long now) {
        Entry entry = new Entry(Arrays.copyOf(key, keyLength), hash, mask, margin, pixels);
        entry.used = ++clock;
        entry.usedAt = now;
        entries.add(entry);
        this.pixels += pixels;
        while (entries.size() > MAX_ENTRIES || this.pixels > MAX_PIXELS) {
            int oldest = 0;
            for (int k = 1, n = entries.size(); k < n; k++) {
                if (entries.get(k).used < entries.get(oldest).used) oldest = k;
            }
            Entry e = entries.get(oldest);
            int last = entries.size() - 1;
            entries.set(oldest, entries.get(last));
            entries.remove(last);
            this.pixels -= e.pixels;
        }
        return entry;
    }

    int size() {
        return entries.size();
    }

    long pixels() {
        return pixels;
    }

    void clear() {
        entries.clear();
        pixels = 0;
    }
}
