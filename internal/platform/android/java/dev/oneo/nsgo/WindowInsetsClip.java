package dev.oneo.nsgo;

/**
 * Clips window-level safe-area and IME insets to a view's bounds within its
 * root window (in pixels). Plain arithmetic so it can be unit-tested on the
 * JDK without a device.
 *
 * <p>{@code View.getLocationInWindow} includes any window pan applied by the
 * system (for example under {@code SOFT_INPUT_ADJUST_PAN}): both the view's
 * location and the root view's location shift by the same pan offset, so
 * subtracting {@code rootAt} from {@code viewAt} cancels out the pan while
 * keeping the true distance from each edge of the root window.
 */
final class WindowInsetsClip {
    private WindowInsetsClip() {}

    /**
     * Distance from each edge of the view to the corresponding edge of its
     * root window (px: top, right, bottom, left). Returns zeros when either
     * the view or the root window has not been laid out yet.
     */
    static int[] gaps(int[] viewAt, int viewWidth, int viewHeight,
            int[] rootAt, int rootWidth, int rootHeight) {
        if ((viewWidth <= 0 && viewHeight <= 0) || (rootWidth <= 0 && rootHeight <= 0)) {
            return new int[4];
        }
        int left = viewAt[0] - rootAt[0];
        int top = viewAt[1] - rootAt[1];
        int right = rootWidth - left - viewWidth;
        int bottom = rootHeight - top - viewHeight;
        return new int[] {top, right, bottom, left};
    }

    /**
     * Clips raw window insets ({@code rawTop, rawRight, rawBottom, rawLeft}
     * and {@code rawKeyboard}, in px) against a view's bounds within its root
     * window. Returns {@code {safeTop, safeRight, safeBottom, safeLeft, keyboard}}
     * in px.
     */
    static int[] clip(int rawTop, int rawRight, int rawBottom, int rawLeft, int rawKeyboard,
            int[] viewAt, int viewWidth, int viewHeight,
            int[] rootAt, int rootWidth, int rootHeight) {
        int[] g = gaps(viewAt, viewWidth, viewHeight, rootAt, rootWidth, rootHeight);
        int top = clipEdge(rawTop, g[0]);
        int right = clipEdge(rawRight, g[1]);
        int bottom = clipEdge(rawBottom, g[2]);
        int left = clipEdge(rawLeft, g[3]);
        int keyboard = clipEdge(rawKeyboard, g[2]);
        if (viewHeight > 0) {
            keyboard = Math.min(viewHeight, keyboard);
        }
        return new int[] {top, right, bottom, left, keyboard};
    }

    private static int clipEdge(int raw, int gap) {
        if (raw <= 0) return 0;
        return Math.max(0, raw - Math.max(0, gap));
    }
}
