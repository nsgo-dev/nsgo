package dev.oneo.nsgo;

import android.graphics.Matrix;
import android.graphics.Rect;
import android.view.View;
import android.view.ViewGroup;
import android.view.ViewParent;
import java.util.ArrayList;

/**
 * Tracks whether what lies behind a backdrop-reading shader view
 * ({@link ShaderEffect}) may have changed since its last backdrop picture.
 *
 * <p>Every invalidation reported through {@link NsgoView#onDescendantInvalidated}
 * and every style/transform change in {@code NsgoView.paint} calls
 * {@link #changed}. A change inside a leaf view whose ink stays within its
 * bounds marks only watches whose recorded backdrop rectangle it intersects
 * (when nothing from the target up scales or rotates); any other change marks
 * all watches in the same window. Changes of the shader view itself or its
 * descendants are ignored; the view's own move, resize or transform is caught
 * in {@link #due} by comparing its window bounds and matrix with those of the
 * last picture.
 *
 * <p>Falls back to capturing every frame when the view is outside its observed
 * root (such as a separate dialog window), while a press ripple animates
 * ({@link Ripple#anyAnimating}), or while an animated image plays behind the
 * view ({@link ImageNode#playsAnimation}).
 */
final class BackdropWatch {
    private static final ArrayList<BackdropWatch> watching = new ArrayList<>();
    private static final int[] at = new int[2];
    private static final Rect changedRect = new Rect();

    private final View observer;
    private View view;
    private View window;
    private boolean stale = true;
    private final Rect recorded = new Rect();
    private final Matrix recordedMatrix = new Matrix();
    private boolean live;

    BackdropWatch(View view, View observer) {
        this.view = view;
        this.observer = observer;
    }

    /** Whether any shader view is currently watching its backdrop. */
    static boolean any() {
        return !watching.isEmpty();
    }

    /** Starts watching {@code target}; resets to stale if target or window changed. */
    void ensureStarted(View target) {
        View nextWindow = target != null ? target.getRootView() : null;
        if (watching.contains(this) && view == target && window == nextWindow) return;
        view = target;
        window = nextWindow;
        stale = true;
        if (!watching.contains(this)) watching.add(this);
    }

    /** Stops watching; a picture is due once it starts again. */
    void stop() {
        watching.remove(this);
        window = null;
        stale = true;
    }

    /** Marks the next backdrop picture due regardless of what changed. */
    void invalidate() {
        stale = true;
    }

    boolean isStale() {
        return stale;
    }

    /**
     * Whether a backdrop picture of {@code width} × {@code height} px
     * ({@code margin} px beyond each side of {@code view}) is due now.
     */
    boolean due(int width, int height, int margin) {
        if (view == null || stale || live || window == null || !observed()) return true;
        if (Ripple.anyAnimating()) return true;
        view.getLocationInWindow(at);
        return recorded.left != at[0] - margin || recorded.top != at[1] - margin
                || recorded.width() != width || recorded.height() != height
                || !recordedMatrix.equals(view.getMatrix());
    }

    /** Records that a backdrop picture of {@code width} × {@code height} px ({@code margin} px overflow) was taken. */
    void taken(int width, int height, int margin) {
        view.getLocationInWindow(at);
        recorded.set(at[0] - margin, at[1] - margin, at[0] - margin + width, at[1] - margin + height);
        recordedMatrix.set(view.getMatrix());
        live = liveBehind(view);
        stale = false;
    }

    /** Whether any view drawn before {@code view} currently plays an animated image. */
    private static boolean liveBehind(View view) {
        View next = view;
        for (ViewParent p = view.getParent(); p instanceof ViewGroup; p = p.getParent()) {
            ViewGroup group = (ViewGroup) p;
            for (int i = 0; i < group.getChildCount(); i++) {
                View child = group.getChildAt(i);
                if (child == next) break;
                if (child.getVisibility() == View.VISIBLE && plays(child)) return true;
            }
            next = group;
        }
        return false;
    }

    private static boolean plays(View v) {
        if (v instanceof ImageNode && ((ImageNode) v).playsAnimation()) return true;
        if (!(v instanceof ViewGroup)) return false;
        ViewGroup group = (ViewGroup) v;
        for (int i = 0; i < group.getChildCount(); i++) {
            View child = group.getChildAt(i);
            if (child.getVisibility() == View.VISIBLE && plays(child)) return true;
        }
        return false;
    }

    /** Whether invalidations behind {@code view} pass through {@link #observer}. */
    private boolean observed() {
        if (observer == null || view == null) return false;
        if (view == observer) return true;
        for (ViewParent p = view.getParent(); p instanceof View; p = p.getParent()) {
            if (p == observer) return true;
        }
        return false;
    }

    /**
     * Marks watches that {@code target} (under {@code outer}) may show in.
     * When {@code inside} is true and nothing from {@code target} up scales or
     * rotates, only watches whose recorded backdrop overlaps {@code target}'s
     * window bounds are marked stale.
     */
    static void changed(View outer, View target, boolean inside) {
        if (watching.isEmpty() || outer == null || target == null) return;
        boolean bounded = false;
        if (inside && target.getWidth() > 0 && target.getHeight() > 0 && movesOnly(target)) {
            target.getLocationInWindow(at);
            changedRect.set(at[0], at[1], at[0] + target.getWidth(), at[1] + target.getHeight());
            bounded = true;
        }
        View win = outer.getRootView();
        for (int i = 0; i < watching.size(); i++) {
            BackdropWatch watch = watching.get(i);
            if (watch.stale || watch.window != win) continue;
            if (target == watch.view || within(target, watch.view)) continue;
            if (!bounded || Rect.intersects(changedRect, watch.recorded)) watch.stale = true;
        }
    }

    /** Whether {@code view} is a descendant of {@code group}. */
    private static boolean within(View view, View group) {
        if (group == null) return false;
        for (ViewParent p = view.getParent(); p instanceof View; p = p.getParent()) {
            if (p == group) return true;
        }
        return false;
    }

    /** Whether nothing from {@code view} up scales, skews or applies perspective. */
    private static boolean movesOnly(View view) {
        float[] m = null;
        for (ViewParent p = view.getParent(); ; p = p.getParent()) {
            Matrix matrix = view.getMatrix();
            if (!matrix.isIdentity()) {
                if (m == null) m = new float[9];
                matrix.getValues(m);
                if (m[Matrix.MSCALE_X] != 1f || m[Matrix.MSCALE_Y] != 1f
                        || m[Matrix.MSKEW_X] != 0f || m[Matrix.MSKEW_Y] != 0f
                        || m[Matrix.MPERSP_0] != 0f || m[Matrix.MPERSP_1] != 0f
                        || m[Matrix.MPERSP_2] != 1f) {
                    return false;
                }
            }
            if (!(p instanceof View)) return true;
            view = (View) p;
        }
    }
}
