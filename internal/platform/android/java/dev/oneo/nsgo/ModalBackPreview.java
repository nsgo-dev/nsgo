package dev.oneo.nsgo;

/**
 * Predictive-back preview math for a modal sheet or dialog: as the system
 * reports gesture {@code progress} in [0, 1], the panel slides down
 * {@link #TRAVEL_DP} dp × √progress, shrinks by {@link #SHRINK} about its
 * bottom edge, and dims by {@link #DIM}. A fade presentation (a centered card,
 * {@link Protocol#MODAL_FADE}) travels {@link #FADE_TRAVEL} as far and does
 * not shrink. The full-bounds backdrop behind the panel stays fixed
 * ({@link #panels}).
 *
 * <p>Plain Java without Android types so host JVM tests verify every case.
 */
final class ModalBackPreview {
    /** How far the content follows the finger down, in dp, at full progress. */
    static final float TRAVEL_DP = 58f;
    /** A fade presentation's share of the travel (a card moves less). */
    static final float FADE_TRAVEL = 0.4f;
    /** How far the content shrinks at full progress (about its bottom edge). */
    static final float SHRINK = 0.05f;
    /** How far the content dims at full progress. */
    static final float DIM = 0.10f;

    private float eased;

    /** The gesture started or moved: follow it at {@code progress} (clamped to 0..1). */
    void follow(float progress) {
        float p = Float.isNaN(progress) || progress <= 0f ? 0f : progress >= 1f ? 1f : progress;
        eased = (float) Math.sqrt(p);
    }

    /** The eased follow: 0 at rest, 1 at full progress. */
    float eased() {
        return eased;
    }

    /** A settle frame's eased follow, on its way from the gesture's end to 0. */
    void setEased(float value) {
        eased = Float.isNaN(value) || value <= 0f ? 0f : Math.min(value, 1f);
    }

    /** Whether nothing follows: at rest, nothing to settle. */
    boolean atRest() {
        return eased == 0f;
    }

    /** Back to rest at once. */
    void reset() {
        eased = 0f;
    }

    /** How far down the content sits, in px at {@code density}, for this follow. */
    float translationY(float density, boolean fade) {
        return TRAVEL_DP * (fade ? FADE_TRAVEL : 1f) * eased * density;
    }

    /** How far the content shrinks: a fade presentation does not shrink. */
    float scale(boolean fade) {
        return fade ? 1f : 1f - SHRINK * eased;
    }

    /** The panel's alpha multiplier under this follow. */
    float alpha() {
        return 1f - DIM * eased;
    }

    /**
     * Which of the modal or sheet root's children the preview transforms,
     * given whether each child covers the whole root ({@code fullBounds[i]}).
     * Presented layers put a full-bounds backdrop first ({@code [backdrop, panel]}),
     * which stays fixed while every later child follows; with no such first
     * child all children follow; a lone full-bounds child is ambiguous
     * (backdrop alone or full-screen content) so nothing follows.
     */
    static boolean[] panels(boolean[] fullBounds) {
        boolean[] panels = new boolean[fullBounds.length];
        if (fullBounds.length == 1 && fullBounds[0]) return panels;
        int first = fullBounds.length > 0 && fullBounds[0] ? 1 : 0;
        for (int i = first; i < panels.length; i++) panels[i] = true;
        return panels;
    }
}
