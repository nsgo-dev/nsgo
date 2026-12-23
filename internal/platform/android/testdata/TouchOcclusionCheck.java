package dev.oneo.nsgo;

/** Host JVM checks for TouchOcclusion rules used by NsgoView and ScrollEdges. */
public final class TouchOcclusionCheck {
    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }

    public static void main(String[] args) {
        // Plain visible Group with PointerEventsAuto/BoxOnly and no pressable ancestor consumes to occlude lower siblings.
        check(TouchOcclusion.shouldConsumeGroupTouch(true, false, false, false),
                "plain foreground Group must consume touch to occlude lower siblings");
        // Plain Group inside a pressable ancestor lets the touch bubble to that ancestor.
        check(!TouchOcclusion.shouldConsumeGroupTouch(true, false, false, true),
                "plain Group inside pressable ancestor must bubble to ancestor");
        // Clickable or gesture-following Group consumes even inside a pressable ancestor.
        check(TouchOcclusion.shouldConsumeGroupTouch(true, true, false, true),
                "handled Group must consume even inside pressable ancestor");
        check(TouchOcclusion.shouldConsumeGroupTouch(true, false, true, true),
                "gesture-following Group must consume even inside pressable ancestor");
        // PointerEventsBoxNone / childrenOnly probe never consumes on itself.
        check(!TouchOcclusion.shouldConsumeGroupTouch(false, true, true, false),
                "Group without ownTouch (box-none or childrenOnly) must not consume");

        // Opacity 0 passes through for regular views, while modal Layers keep their modal boundary.
        check(!TouchOcclusion.isOpaqueForHit(false, 0f), "zero-opacity regular view must pass through");
        check(!TouchOcclusion.isOpaqueForHit(false, -0.1f), "negative-opacity regular view must pass through");
        check(TouchOcclusion.isOpaqueForHit(false, 0.01f), "positive-opacity view must participate in hit-testing");
        check(TouchOcclusion.isOpaqueForHit(true, 0f), "modal Layer must keep modal boundary at alpha 0");

        // Dispatch gate enforces PointerEventsNone, zero opacity, down-path occlusion, and clip-path cutouts.
        check(TouchOcclusion.canDispatch(0, false, 1f, true, true, false),
                "visible Auto view on down-hit path must dispatch");
        check(TouchOcclusion.canDispatch(Protocol.POINTER_EVENTS_BOX_ONLY, false, 1f, true, true, false),
                "visible BoxOnly view on down-hit path must dispatch");
        check(TouchOcclusion.canDispatch(Protocol.POINTER_EVENTS_BOX_NONE, false, 1f, true, true, false),
                "visible BoxNone view on down-hit path must dispatch to children");
        check(!TouchOcclusion.canDispatch(Protocol.POINTER_EVENTS_NONE, false, 1f, true, true, false),
                "PointerEventsNone must decline dispatch");
        check(!TouchOcclusion.canDispatch(0, false, 0f, true, true, false),
                "zero-opacity view must decline dispatch");
        check(!TouchOcclusion.canDispatch(0, false, 1f, true, false, false),
                "sibling off the frontmost down-hit path must be occluded on DOWN");
        check(TouchOcclusion.canDispatch(0, false, 1f, false, false, false),
                "non-DOWN events (MOVE/UP/CANCEL) on active touch target must continue dispatching");
        check(!TouchOcclusion.canDispatch(0, false, 1f, true, true, true),
                "clip-path cutout must decline DOWN");
    }
}
