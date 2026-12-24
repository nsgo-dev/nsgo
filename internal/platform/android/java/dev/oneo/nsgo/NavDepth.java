package dev.oneo.nsgo;

/**
 * Pure depth-cue math for a sliding NavStack page on Android: while a page
 * slides over the page below it (push, pop or predictive back), the stack
 * dims the page below under a subtle scrim and casts a leading-edge shadow
 * beside the sliding page, both fading to zero as the page leaves or settles.
 * Plain Java so host JVM tests verify every edge without Android APIs.
 */
final class NavDepth {
    /** Darkest alpha of the scrim over the page below (at translation 0). */
    static final float SCRIM_ALPHA = 0.12f;
    /** Darkest alpha of the leading-edge shadow right at the sliding page's edge. */
    static final float EDGE_SHADOW_ALPHA = 0.2f;
    /** Width of the leading-edge shadow over the page below, in dp. */
    static final float EDGE_SHADOW_DP = 12f;
    /** Minimum pixel translation considered mid-slide (settled pages draw nothing). */
    static final float MIN_TRANSLATION_PX = 0.5f;

    private NavDepth() {}

    /**
     * Strength of the scrim and edge shadow in [0, 1] for a page of width
     * {@code widthPx} currently translated by {@code translationX} pixels.
     * Returns 0 when settled (at rest or past full width) or invalid width.
     */
    static float amount(float translationX, float widthPx) {
        if (!(widthPx > 0f) || Float.isNaN(translationX)) return 0f;
        float dist = Math.abs(translationX);
        if (dist <= MIN_TRANSLATION_PX || dist >= widthPx) return 0f;
        float t = dist / widthPx;
        return Math.max(0f, Math.min(1f, 1f - t));
    }

    /** Scrim alpha byte (0..255) for {@code amount}. */
    static int scrimAlphaByte(float amount) {
        return Math.round(255f * SCRIM_ALPHA * Math.max(0f, Math.min(1f, amount)));
    }

    /** Edge-shadow paint alpha byte (0..255) for {@code amount}. */
    static int edgeAlphaByte(float amount) {
        return Math.round(255f * Math.max(0f, Math.min(1f, amount)));
    }
}
