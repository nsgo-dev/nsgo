package dev.oneo.nsgo;

import android.content.Context;
import android.widget.FrameLayout;

/** The isolated text fixtures have no inline child views. FrameCostCheck exercises the full container. */
abstract class BoundedLayout extends FrameLayout {
    int inkChanges;
    BoundedLayout(Context context) { super(context); }
    boolean containsInk() { return true; }
    final void reportInk() { inkChanges++; }
}
