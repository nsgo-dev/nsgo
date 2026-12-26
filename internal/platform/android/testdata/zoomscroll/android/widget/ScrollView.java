package android.widget;

import android.content.Context;

public class ScrollView extends FrameLayout {
    public boolean disallowOnTouch;

    public ScrollView(Context context) {
        super(context);
    }

    public void fling(int velocityY) {}

    protected void onOverScrolled(int x, int y, boolean clampedX, boolean clampedY) {}

    @Override
    public boolean onInterceptTouchEvent(android.view.MotionEvent e) {
        if (disallowOnTouch && getParent() != null) {
            getParent().requestDisallowInterceptTouchEvent(true);
        }
        return false;
    }

    @Override
    public boolean onTouchEvent(android.view.MotionEvent e) {
        if (disallowOnTouch && getParent() != null) {
            getParent().requestDisallowInterceptTouchEvent(true);
        }
        return super.onTouchEvent(e);
    }

    @Override
    public boolean canScrollVertically(int direction) {
        if (direction == 0 || getChildCount() == 0) return false;
        int extent = Math.max(0, getHeight() - getPaddingTop() - getPaddingBottom());
        int range = getChildAt(0).getHeight() - extent;
        if (range <= 0) return false;
        return direction < 0 ? getScrollY() > 0 : getScrollY() < range;
    }
}
