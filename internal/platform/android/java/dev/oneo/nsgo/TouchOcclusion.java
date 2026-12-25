package dev.oneo.nsgo;

/**
 * Pure touch-occlusion and pointer-visibility decisions shared by {@link NsgoView}
 * and {@link ScrollEdges}. Kept free of Android framework types so host JVM
 * tests can verify every branch directly.
 */
final class TouchOcclusion {
    private TouchOcclusion() {}

    /**
     * Whether a view participates in hit-testing given its opacity. Views with
     * effective alpha <= 0 pass through across NSGo backends; modal {@code Layer}
     * containers keep their modal boundary while shown (for example while fading in).
     */
    static boolean isOpaqueForHit(boolean isModalLayer, float alpha) {
        return isModalLayer || alpha > 0f;
    }

    /**
     * Whether a node with the given {@link Protocol} pointer-events mode can
     * dispatch a touch event, honoring {@code POINTER_EVENTS_NONE}, zero-opacity
     * pass-through, frontmost down-path occlusion, and clip-path cutouts.
     */
    static boolean canDispatch(int pointerEvents, boolean isModalLayer, float alpha,
            boolean isDownOrPointerDown, boolean onDownPath, boolean cutOut) {
        if (pointerEvents == Protocol.POINTER_EVENTS_NONE) return false;
        if (!isOpaqueForHit(isModalLayer, alpha)) return false;
        if (isDownOrPointerDown && (!onDownPath || cutOut)) return false;
        return true;
    }

    /**
     * Whether {@link NsgoView.Group#onTouchEvent} should consume an event that
     * reached it. A visible, reachable {@code Group} with {@code PointerEventsAuto}
     * or {@code PointerEventsBoxOnly} ({@code ownTouch == true}) occludes lower
     * siblings unless a pressable ancestor needs the touch to bubble up; ancestor
     * scroll views and gesture containers still intercept via
     * {@code onInterceptTouchEvent}.
     */
    static boolean shouldConsumeGroupTouch(boolean ownTouch, boolean handled,
            boolean followsGestures, boolean hasPressAncestor) {
        if (!ownTouch) return false;
        if (handled || followsGestures) return true;
        return !hasPressAncestor;
    }
}
