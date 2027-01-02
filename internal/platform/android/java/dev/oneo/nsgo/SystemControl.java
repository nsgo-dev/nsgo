package dev.oneo.nsgo;

/**
 * Marker for Material 3 system controls whose own view carries the node's
 * accessibility delegate, content description, test ID and enabled state
 * ({@link Switch}, {@link SystemButton}, {@link SegmentedButton} and
 * {@link ProgressIndicator}).
 */
interface SystemControl {
    /** Applies the host node's disabled state without overwriting the control's own disabled prop. */
    default void setHostDisabled(boolean disabled) {}
}
