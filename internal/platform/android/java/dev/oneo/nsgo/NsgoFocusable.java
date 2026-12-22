package dev.oneo.nsgo;

/**
 * A native component's view, built from its class name, whose own
 * controls take the keyboard focus. Its element is a Tab stop when it is
 * Focusable (core.Native.Focusable); when the focus lands on the
 * element's view, focus runs with the direction it came from, and the
 * element keeps NSGo's focus while the views in the component have it.
 * The view hands the focus on from its last or first control with
 * NsgoView.focusNext and NsgoView.focusPrevious. Its methods run on the
 * UI thread.
 */
public interface NsgoFocusable {
    /**
     * The keyboard focus landed on the element's view: Tab reached it
     * (android.view.View.FOCUS_FORWARD), Shift+Tab (FOCUS_BACKWARD), or
     * Ref.Focus or a touch (0). Returns whether it moved the focus into a
     * view of its own.
     */
    boolean focus(int direction);

    /** The keyboard focus left the component's views, or its element went. */
    default void blur() {}
}
