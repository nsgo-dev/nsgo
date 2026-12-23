package dev.oneo.nsgo;

/**
 * Shared math for {@code core.ScrollBehavior.FadingEdge}, matching
 * {@code driver.FadingEdges}: how far and how strongly a scroll view's content
 * fades at each end of its scroll axis. Plain arithmetic, apart from Android
 * views, so host JDK tests can verify parity directly.
 */
final class FadingEdges {
    static final int START_LENGTH = 0, START_STRENGTH = 1, END_LENGTH = 2, END_STRENGTH = 3;

    private FadingEdges() {}

    /** Strength in [0, 1] for an edge {@code length} long with {@code beyond} content past it. */
    static float strength(float length, float beyond) {
        if (!(length > 0f) || Float.isNaN(beyond)) return 0f;
        return Math.max(0f, Math.min(1f, beyond / length));
    }

    /**
     * Fills {@code out} (length >= 4) with start/end fade lengths and strengths
     * for a scroll axis {@code viewport} long over content {@code total} long
     * scrolled to {@code offset}. Lengths are held to half the viewport.
     */
    static void edges(float startLen, float endLen, float viewport, float total, float offset, float[] out) {
        if (!(viewport > 0f) || Float.isNaN(total) || Float.isNaN(offset)) {
            out[0] = out[1] = out[2] = out[3] = 0f;
            return;
        }
        float half = viewport * 0.5f;
        float limit = Math.max(total - viewport, 0f);
        float before = Math.max(0f, Math.min(offset, limit));
        float after = Math.max(0f, Math.min(limit - offset, limit));
        float sLen = startLen > 0f ? Math.min(startLen, half) : 0f;
        float eLen = endLen > 0f ? Math.min(endLen, half) : 0f;
        out[START_LENGTH] = sLen;
        out[START_STRENGTH] = strength(sLen, before);
        out[END_LENGTH] = eLen;
        out[END_STRENGTH] = strength(eLen, after);
    }

    /** Reports whether the edge at {@code at} (START_LENGTH or END_LENGTH) draws anything. */
    static boolean visible(float[] out, int at) {
        return out[at] > 0f && out[at + 1] > 0f;
    }
}
