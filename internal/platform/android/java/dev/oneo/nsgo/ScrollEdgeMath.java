package dev.oneo.nsgo;

import java.util.Arrays;

/**
 * Pure geometry, blur-level, edge-strength, content-fade, and smoothstep tint
 * math for scroll edge effects, ported from internal/driver/scroll.go and kept
 * free of Android framework types so host JVM tests can verify every formula.
 */
final class ScrollEdgeMath {
    private ScrollEdgeMath() {}

    /** Drawn edge effect modes encoded in ItemScrollConfig. */
    static final int NONE = 0, SOFT = 1, HARD = 2;
    /** Box sides in driver.Side order. */
    static final int SIDE_TOP = 0, SIDE_RIGHT = 1, SIDE_BOTTOM = 2, SIDE_LEFT = 3;

    /** Shared edge constants from internal/driver/scroll.go, lengths in points. */
    static final float SOFT_BLUR = 10f;
    static final float SOFT_TAIL = 24f;
    static final float SOFT_FADE_TAIL = SOFT_TAIL / 3f;
    static final float HARD_BLUR = 6.4f;
    static final float EDGE_TINT = 0.8f;
    static final float UNBLURRED_SOFT_TINT = 0.85f;
    static final float UNBLURRED_HARD_TINT = 0.95f;
    static final float HAIRLINE_WIDTH = 0.5f;
    static final int SOFT_TINT_STEPS = 8;

    private static final float FINEST_LEVEL = 1.5f;

    /** One blur level of a soft scroll edge, matching driver.BlurLevel. */
    static final class Level {
        final float total, full, gone;

        Level(float total, float full, float gone) {
            this.total = total;
            this.full = full;
            this.gone = gone;
        }
    }

    /** Linear gradient alpha-mask stops (colors in ARGB, positions in [0, 1]). */
    static final class Stops {
        final int[] colors;
        final float[] positions;

        Stops(int[] colors, float[] positions) {
            this.colors = colors;
            this.positions = positions;
        }
    }

    private static final Level[] LEVELS = buildSoftLevels();

    private static Level[] buildSoftLevels() {
        int count = 1;
        for (float h = SOFT_BLUR; h > FINEST_LEVEL; h /= 2f) count++;
        float[] his = new float[count];
        his[0] = SOFT_BLUR;
        for (int i = 1; i < count; i++) his[i] = his[i - 1] / 2f;
        Level[] out = new Level[count];
        float lo = 0f;
        for (int i = count - 1, k = 0; i >= 0; i--, k++) {
            float hi = his[i];
            out[k] = new Level(hi, 1f - hi / SOFT_BLUR, 1f - lo / SOFT_BLUR);
            lo = hi;
        }
        return out;
    }

    /** Returns the progressive blur levels from finest to coarsest (driver.SoftEdgeLevels). */
    static Level[] softLevels() {
        return LEVELS;
    }

    /** Returns how far from its side the drawn effect reaches, in points (driver.ScrollEdge.Band). */
    static float band(int effect, float extent) {
        if (Float.isNaN(extent) || extent <= 0f) return 0f;
        if (effect == SOFT) return extent + SOFT_TAIL;
        if (effect == HARD) return extent;
        return 0f;
    }

    /**
     * Returns how much of an edge effect shows over content scrolled {@code underPts}
     * past where it rests at the effect's side (driver.EdgeStrength).
     */
    static float edgeStrength(float underPts) {
        if (Float.isNaN(underPts) || underPts <= 0f) return 0f;
        return Math.min(underPts / SOFT_TAIL, 1f);
    }

    /**
     * Reports whether the effect fades content into what shows behind the scroll
     * view rather than painting a tint overlay (driver.ScrollEdge.FadesContent).
     */
    static boolean fadesContent(int effect, float extent, int tintArgb) {
        return band(effect, extent) > 0f && ((tintArgb >>> 24) & 0xff) != 0xff;
    }

    /**
     * Returns how far content has scrolled under {@code side}'s bars past where
     * it rests, in points. Along the cross axis of a non-zooming scroll view,
     * which does not scroll, returns {@link #SOFT_TAIL} so the effect shows full.
     */
    static float edgeUnder(boolean configHorizontal, boolean zooms,
            float viewportW, float viewportH,
            float totalW, float totalH,
            float offsetX, float offsetY, int side) {
        boolean horizontal = side == SIDE_LEFT || side == SIDE_RIGHT;
        if (horizontal != configHorizontal && !zooms) {
            return SOFT_TAIL;
        }
        float viewport = horizontal ? viewportW : viewportH;
        float total = horizontal ? totalW : totalH;
        float offset = horizontal ? offsetX : offsetY;
        float limit = Math.max(total - viewport, 0f);
        if (side == SIDE_TOP || side == SIDE_LEFT) {
            return offset;
        }
        return limit - offset;
    }

    /**
     * Returns the content's alpha-mask stops along a scroll view's primary axis
     * for non-opaque edge backgrounds (driver.FadeStops), or null when nothing fades.
     */
    static Stops fadeStops(int[] effects, float[] extents, int[] tints, float[] strengths,
            float lengthPts, boolean horizontal) {
        if (!(lengthPts > 0f)) return null;
        int lead = horizontal ? SIDE_LEFT : SIDE_TOP;
        int trail = horizontal ? SIDE_RIGHT : SIDE_BOTTOM;
        // Worst case: 1 + 10 (lead) + 10 + 1 (trail) + 2 boundary stops = 24.
        float[] alphas = new float[28];
        float[] offsets = new float[28];
        int count = 0;

        float[] singleA = new float[SOFT_TINT_STEPS + 1];
        float[] singleO = new float[SOFT_TINT_STEPS + 1];

        if (fadesContent(effects[lead], extents[lead], tints[lead]) && strengths[lead] > 0f) {
            float b = band(effects[lead], extents[lead]);
            float f = Math.min(b / lengthPts, 1f);
            int n = singleFade(effects[lead], extents[lead], b, EDGE_TINT * strengths[lead], singleA, singleO);
            alphas[count] = singleA[0];
            offsets[count] = 0f;
            count++;
            for (int i = 0; i < n; i++) {
                alphas[count] = singleA[i];
                offsets[count] = singleO[i] * f;
                count++;
            }
        }
        if (fadesContent(effects[trail], extents[trail], tints[trail]) && strengths[trail] > 0f) {
            float b = band(effects[trail], extents[trail]);
            float f = Math.min(b / lengthPts, 1f);
            int n = singleFade(effects[trail], extents[trail], b, EDGE_TINT * strengths[trail], singleA, singleO);
            float from = count > 0 ? offsets[count - 1] : 0f;
            for (int i = n - 1; i >= 0; i--) {
                alphas[count] = singleA[i];
                offsets[count] = Math.max(1f - singleO[i] * f, from);
                count++;
            }
            alphas[count] = singleA[0];
            offsets[count] = 1f;
            count++;
        }
        if (count == 0) return null;

        boolean addStart = offsets[0] > 0f;
        boolean addEnd = offsets[count - 1] < 1f;
        int total = count + (addStart ? 1 : 0) + (addEnd ? 1 : 0);
        int[] colors = new int[total];
        float[] positions = new float[total];
        int dst = 0;
        if (addStart) {
            colors[dst] = 0xffffffff;
            positions[dst] = 0f;
            dst++;
        }
        for (int i = 0; i < count; i++) {
            colors[dst] = whiteAlpha(alphas[i]);
            positions[dst] = offsets[i];
            dst++;
        }
        if (addEnd) {
            colors[dst] = 0xffffffff;
            positions[dst] = 1f;
        }
        return new Stops(colors, positions);
    }

    /** Populates one edge's Fade stops (driver.ScrollEdge.Fade) and returns their count. */
    private static int singleFade(int effect, float extent, float band, float most, float[] alphas, float[] offsets) {
        if (effect == SOFT) {
            float from = band > 0f ? Math.max(extent - SOFT_TAIL, 0f) / band : 0f;
            float to = band > 0f ? Math.min((extent + SOFT_FADE_TAIL) / band, 1f) : 1f;
            if (from > 1f) from = 1f;
            for (int i = 0; i <= SOFT_TINT_STEPS; i++) {
                float t = (float) i / SOFT_TINT_STEPS;
                float cover = most * (1f - t * t * (3f - 2f * t));
                alphas[i] = 1f - cover;
                offsets[i] = from + (to - from) * t;
            }
            return SOFT_TINT_STEPS + 1;
        }
        alphas[0] = 1f - most;
        offsets[0] = 0f;
        alphas[1] = 1f - most;
        offsets[1] = 1f;
        alphas[2] = 1f;
        offsets[2] = 1f;
        return 3;
    }

    /** Returns linear gradient mask stops for Behavior.FadingEdge (driver.FadingEdgeStops). */
    static Stops fadingEdgeStops(float startLen, float startStrength, float endLen, float endStrength, float viewport) {
        boolean hasStart = startLen > 0f && startStrength > 0f;
        boolean hasEnd = endLen > 0f && endStrength > 0f;
        if (!(viewport > 0f) || (!hasStart && !hasEnd)) return null;
        int n = (hasStart ? 2 : 1) + (hasEnd ? 2 : 1);
        int[] colors = new int[n];
        float[] positions = new float[n];
        int dst = 0;
        if (hasStart) {
            colors[dst] = whiteAlpha(1f - startStrength);
            positions[dst++] = 0f;
            colors[dst] = 0xffffffff;
            positions[dst++] = Math.min(startLen / viewport, 1f);
        } else {
            colors[dst] = 0xffffffff;
            positions[dst++] = 0f;
        }
        if (hasEnd) {
            colors[dst] = 0xffffffff;
            positions[dst++] = Math.max(1f - endLen / viewport, 0f);
            colors[dst] = whiteAlpha(1f - endStrength);
            positions[dst] = 1f;
        } else {
            colors[dst] = 0xffffffff;
            positions[dst] = 1f;
        }
        return new Stops(colors, positions);
    }

    /** Multiplies the alpha channels of two alpha-mask stop lists (driver.CombineFadeStops). */
    static Stops combineFadeStops(Stops a, Stops b) {
        if (a == null || a.colors.length == 0) return b;
        if (b == null || b.colors.length == 0) return a;
        float[] raw = new float[a.positions.length + b.positions.length];
        System.arraycopy(a.positions, 0, raw, 0, a.positions.length);
        System.arraycopy(b.positions, 0, raw, a.positions.length, b.positions.length);
        Arrays.sort(raw);
        int unique = 0;
        for (int i = 0; i < raw.length; i++) {
            if (unique == 0 || raw[i] != raw[unique - 1]) {
                raw[unique++] = raw[i];
            }
        }
        int[] colors = new int[unique];
        float[] positions = new float[unique];
        for (int i = 0; i < unique; i++) {
            float at = raw[i];
            positions[i] = at;
            colors[i] = whiteAlpha(sampleAlpha(a, at) * sampleAlpha(b, at));
        }
        return new Stops(colors, positions);
    }

    private static float sampleAlpha(Stops s, float at) {
        int n = s.positions.length;
        if (at <= s.positions[0]) return ((s.colors[0] >>> 24) & 0xff) / 255f;
        if (at >= s.positions[n - 1]) return ((s.colors[n - 1] >>> 24) & 0xff) / 255f;
        for (int i = 1; i < n; i++) {
            if (at <= s.positions[i]) {
                float p0 = s.positions[i - 1], p1 = s.positions[i];
                float a0 = ((s.colors[i - 1] >>> 24) & 0xff) / 255f;
                float a1 = ((s.colors[i] >>> 24) & 0xff) / 255f;
                float span = p1 - p0;
                if (span <= 0f) return a1;
                return a0 + (a1 - a0) * (at - p0) / span;
            }
        }
        return ((s.colors[n - 1] >>> 24) & 0xff) / 255f;
    }

    private static int whiteAlpha(float alpha) {
        float clamped = Float.isNaN(alpha) || alpha <= 0f ? 0f : Math.min(alpha, 1f);
        return (Math.round(clamped * 255f) << 24) | 0x00ffffff;
    }

    /** Writes [left, top, right, bottom] of the side's band in view pixels (driver.BandRect). */
    static void bandRect(int side, int w, int h, int bandPx, int[] out) {
        if (w <= 0 || h <= 0 || bandPx <= 0) {
            out[0] = out[1] = out[2] = out[3] = 0;
            return;
        }
        switch (side) {
            case SIDE_RIGHT: {
                int b = Math.min(bandPx, w);
                out[0] = w - b;
                out[1] = 0;
                out[2] = w;
                out[3] = h;
                return;
            }
            case SIDE_BOTTOM: {
                int b = Math.min(bandPx, h);
                out[0] = 0;
                out[1] = h - b;
                out[2] = w;
                out[3] = h;
                return;
            }
            case SIDE_LEFT: {
                int b = Math.min(bandPx, w);
                out[0] = 0;
                out[1] = 0;
                out[2] = b;
                out[3] = h;
                return;
            }
            default: {
                int b = Math.min(bandPx, h);
                out[0] = 0;
                out[1] = 0;
                out[2] = w;
                out[3] = b;
            }
        }
    }

    /**
     * Writes [left, top, right, bottom] of the region recorded for a blur pass:
     * flush with the outer edge (for CLAMP edge treatment) and padded inward by
     * marginPx so the blur kernel near the band's inner edge samples real
     * content rather than clipping at the band boundary.
     */
    static void captureRect(int side, int w, int h, int bandPx, int marginPx, int[] out) {
        if (w <= 0 || h <= 0 || bandPx <= 0) {
            out[0] = out[1] = out[2] = out[3] = 0;
            return;
        }
        int span = bandPx + Math.max(0, marginPx);
        switch (side) {
            case SIDE_RIGHT:
                out[0] = Math.max(0, w - span);
                out[1] = 0;
                out[2] = w;
                out[3] = h;
                return;
            case SIDE_BOTTOM:
                out[0] = 0;
                out[1] = Math.max(0, h - span);
                out[2] = w;
                out[3] = h;
                return;
            case SIDE_LEFT:
                out[0] = 0;
                out[1] = 0;
                out[2] = Math.min(span, w);
                out[3] = h;
                return;
            default:
                out[0] = 0;
                out[1] = 0;
                out[2] = w;
                out[3] = Math.min(span, h);
        }
    }

    /** Writes [left, top, right, bottom] of a hard edge's hairline in view pixels (driver.HairlineRect). */
    static void hairlineRect(int side, int bL, int bT, int bR, int bB, float linePx, float[] out) {
        switch (side) {
            case SIDE_RIGHT:
                out[0] = bL - linePx;
                out[1] = bT;
                out[2] = bL;
                out[3] = bB;
                return;
            case SIDE_BOTTOM:
                out[0] = bL;
                out[1] = bT - linePx;
                out[2] = bR;
                out[3] = bT;
                return;
            case SIDE_LEFT:
                out[0] = bR;
                out[1] = bT;
                out[2] = bR + linePx;
                out[3] = bB;
                return;
            default:
                out[0] = bL;
                out[1] = bB;
                out[2] = bR;
                out[3] = bB + linePx;
        }
    }

    /** Writes [x0, y0, x1, y1] of the gradient axis across a band from its outer edge (driver.EdgeLine). */
    static void edgeLine(int side, float l, float t, float r, float b, float[] out) {
        switch (side) {
            case SIDE_RIGHT:
                out[0] = r;
                out[1] = (t + b) * 0.5f;
                out[2] = l;
                out[3] = out[1];
                return;
            case SIDE_BOTTOM:
                out[0] = (l + r) * 0.5f;
                out[1] = b;
                out[2] = out[0];
                out[3] = t;
                return;
            case SIDE_LEFT:
                out[0] = l;
                out[1] = (t + b) * 0.5f;
                out[2] = r;
                out[3] = out[1];
                return;
            default:
                out[0] = (l + r) * 0.5f;
                out[1] = t;
                out[2] = out[0];
                out[3] = b;
        }
    }

    /**
     * Writes [x0, y0, x1, y1] for a blur level's LinearGradient alpha mask in
     * the capture RenderNode's local [0, capW] x [0, capH] coordinates, running
     * from full (opaque) to gone (transparent) across bandPx from the outer side.
     */
    static void levelMaskLine(int side, int capW, int capH, int bandPx, float full, float gone, float[] out) {
        switch (side) {
            case SIDE_RIGHT:
                out[0] = capW - full * bandPx;
                out[1] = 0f;
                out[2] = capW - gone * bandPx;
                out[3] = 0f;
                return;
            case SIDE_BOTTOM:
                out[0] = 0f;
                out[1] = capH - full * bandPx;
                out[2] = 0f;
                out[3] = capH - gone * bandPx;
                return;
            case SIDE_LEFT:
                out[0] = full * bandPx;
                out[1] = 0f;
                out[2] = gone * bandPx;
                out[3] = 0f;
                return;
            default:
                out[0] = 0f;
                out[1] = full * bandPx;
                out[2] = 0f;
                out[3] = gone * bandPx;
        }
    }

    /**
     * Populates SOFT_TINT_STEPS + 1 smoothstep tint gradient stops (driver.ScrollEdge.SoftTint):
     * most opacity up to SOFT_TAIL short of the bars' end, easing to 0 at the band's end.
     */
    static void softTintStops(float extent, float band, int tintArgb, float most, int[] colors, float[] positions) {
        float from = band > 0f ? Math.max(extent - SOFT_TAIL, 0f) / band : 0f;
        if (from > 1f) from = 1f;
        for (int i = 0; i <= SOFT_TINT_STEPS; i++) {
            float t = (float) i / SOFT_TINT_STEPS;
            float fade = most * (1f - t * t * (3f - 2f * t));
            positions[i] = from + (1f - from) * t;
            colors[i] = withAlpha(tintArgb, fade);
        }
    }

    /** Scales the alpha channel of an ARGB color by factor in [0, 1] (driver.Color.Faded). */
    static int withAlpha(int argb, float factor) {
        float clamped = Float.isNaN(factor) || factor <= 0f ? 0f : Math.min(factor, 1f);
        int a = Math.round(((argb >>> 24) & 0xff) * clamped);
        return (a << 24) | (argb & 0x00ffffff);
    }

    /** Inward capture margin in pixels for a blur pass of radiusPx pixels. */
    static int blurMarginPx(float radiusPx) {
        return Math.max(1, (int) Math.ceil(Math.max(0f, radiusPx) * 2.5f));
    }
}
