package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.RectF;
import android.view.View;
import android.widget.FrameLayout;
import java.util.HashSet;

/** HWUI clips every child to its own bounds or none of them. Only enable it when that preserves visible overflow and the group's own bounds contain the result. */
abstract class BoundedLayout extends FrameLayout {
    /** A touch going down where the clip path cuts the view away reaches neither it nor its children. */
    @Override
    public boolean dispatchTouchEvent(android.view.MotionEvent e) {
        if (e.getActionMasked() == android.view.MotionEvent.ACTION_DOWN && Box.cutsOut(this, e.getX(), e.getY())) return false;
        return super.dispatchTouchEvent(e);
    }

    private RectF frame;
    private HashSet<View> outside;

    BoundedLayout(Context context) {
        super(context);
    }

    boolean containsInk() {
        return getClipChildren() || Box.clips(this);
    }

    boolean boundsChildren() { return true; }

    private boolean contained(View child) {
        if (Box.bleeds(child) || child.getElevation() != 0 || child.getTranslationZ() != 0 || child.getLayerType() != View.LAYER_TYPE_NONE) return false;
        if (child instanceof BoundedLayout) {
            if (!((BoundedLayout) child).containsInk()) return false;
        } else if (!(child instanceof CanvasNode || child instanceof ImageNode)) {
            return false;
        }
        if (Box.clips(this)) return true;
        if (frame == null) frame = new RectF();
        frame.set(0, 0, child.getWidth(), child.getHeight());
        child.getMatrix().mapRect(frame);
        frame.offset(child.getLeft() - getScrollX(), child.getTop() - getScrollY());
        return frame.left >= 0 && frame.top >= 0 && frame.right <= getWidth() && frame.bottom <= getHeight();
    }

    private void count(View child) {
        if (!contained(child)) {
            if (outside == null) outside = new HashSet<>();
            outside.add(child);
        } else if (outside != null) {
            outside.remove(child);
        }
    }

    private void updateClip() {
        boolean clip = boundsChildren() && (outside == null || outside.isEmpty());
        if (clip == getClipChildren()) return;
        setClipChildren(clip);
        reportInk();
    }

    final void reportInk() {
        if (getParent() instanceof BoundedLayout) ((BoundedLayout) getParent()).changed(this);
    }

    private void changed(View child) {
        if (child.getParent() != this) return;
        count(child);
        updateClip();
    }

    @Override public void onViewAdded(View child) {
        super.onViewAdded(child);
        changed(child);
    }

    @Override public void onViewRemoved(View child) {
        super.onViewRemoved(child);
        if (outside != null) outside.remove(child);
        updateClip();
    }

    @Override public void onDescendantInvalidated(View child, View target) {
        changed(child);
        super.onDescendantInvalidated(child, target);
    }

    @Override protected void onLayout(boolean changed, int left, int top, int right, int bottom) {
        super.onLayout(changed, left, top, right, bottom);
        recheckChildren();
    }

    final void recheckChildren() {
        for (int i = 0; i < getChildCount(); i++) count(getChildAt(i));
        updateClip();
    }
}
