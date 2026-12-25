package dev.oneo.nsgo;

/**
 * The colors of a selection, as Go's driver.Color.SelectionHandle gives
 * them (TestSelectionHandlesMatchGo checks the two agree).
 */
final class SelectionColors {
    private SelectionColors() {}

    /**
     * The color a selection's handles are drawn in from its highlight (ARGB):
     * the color made opaque, a transparent one kept, as it hides the
     * selection.
     */
    static int handle(int argb) {
        return (argb >>> 24) == 0 ? argb : argb | 0xff000000;
    }
}
