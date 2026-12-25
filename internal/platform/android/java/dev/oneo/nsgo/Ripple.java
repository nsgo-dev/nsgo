package dev.oneo.nsgo;

import android.content.res.ColorStateList;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.RippleDrawable;
import android.os.SystemClock;

/**
 * A {@link RippleDrawable} that tracks when any ripple is pressed or still
 * settling so {@link BackdropWatch} knows when a RenderThread-driven press
 * ripple may animate behind a shader without UI-thread invalidations.
 */
final class Ripple extends RippleDrawable {
    /** How long a released ripple may keep animating on the RenderThread. */
    private static final long SETTLE_MS = 600L;

    private boolean pressed;
    private static int pressedCount;
    private static long lastChangedAt = -SETTLE_MS;

    Ripple(ColorStateList color, Drawable content, Drawable mask) {
        super(color, content, mask);
    }

    @Override
    protected boolean onStateChange(int[] state) {
        boolean now = false;
        if (state != null) {
            for (int s : state) {
                if (s == android.R.attr.state_pressed) {
                    now = true;
                    break;
                }
            }
        }
        if (now != pressed) {
            pressed = now;
            long at = SystemClock.uptimeMillis();
            pressedCount = Math.max(0, pressedCount + (now ? 1 : -1));
            lastChangedAt = at;
        }
        return super.onStateChange(state);
    }

    /** Whether any ripple is pressed or still settling ({@link BackdropWatch}). */
    static boolean anyAnimating() {
        return pressedCount > 0 || SystemClock.uptimeMillis() - lastChangedAt < SETTLE_MS;
    }
}
