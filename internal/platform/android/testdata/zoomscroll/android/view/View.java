package android.view;

import android.content.Context;
import android.graphics.Canvas;
import android.graphics.Matrix;
import android.graphics.Rect;
import java.util.ArrayList;
import java.util.List;

public class View {
    public static final int OVER_SCROLL_IF_CONTENT_SCROLLS = 1;
    public static final int OVER_SCROLL_NEVER = 2;
    public static final int SCROLL_AXIS_HORIZONTAL = 1;
    public static final int SCROLL_AXIS_VERTICAL = 2;
    public static final int VISIBLE = 0;
    public static final int GONE = 8;
    public static final int SCROLLBAR_POSITION_DEFAULT = 0;
    public static final int SCROLLBAR_POSITION_LEFT = 1;
    public static final int LAYOUT_DIRECTION_RTL = 1;

    public interface OnLayoutChangeListener {
        void onLayoutChange(View v, int left, int top, int right, int bottom, int oldLeft, int oldTop, int oldRight, int oldBottom);
    }

    private final List<OnLayoutChangeListener> layoutListeners = new ArrayList<>();
    private int visibility = VISIBLE;
    private int overScrollMode = OVER_SCROLL_IF_CONTENT_SCROLLS;
    private Runnable pendingAnimation;
    private boolean verticalBar, horizontalBar;

    private final Context context;
    private int left, top, width, height;
    private int scrollX, scrollY;
    private int padL, padT, padR, padB;
    private float translationX, translationY, scaleX = 1, scaleY = 1, rotation, pivotX, pivotY;
    ViewParent parent;
    ViewGroup.LayoutParams params;

    public View(Context context) {
        this.context = context;
    }

    public Context getContext() {
        return context;
    }

    public void setFrame(int left, int top, int width, int height) {
        this.left = left;
        this.top = top;
        this.width = width;
        this.height = height;
    }

    public void setSize(int width, int height) {
        this.width = width;
        this.height = height;
    }

    public int getLeft() {
        return left;
    }

    public int getTop() {
        return top;
    }

    public int getWidth() {
        return width;
    }

    public int getHeight() {
        return height;
    }

    public int getScrollX() {
        return scrollX;
    }

    public int getScrollY() {
        return scrollY;
    }

    public void scrollTo(int x, int y) {
        int oldX = scrollX, oldY = scrollY;
        if (x != oldX || y != oldY) {
            scrollX = x;
            scrollY = y;
            onScrollChanged(x, y, oldX, oldY);
        }
    }

    public interface OnScrollChangeListener {
        void onScrollChange(View v, int x, int y, int oldX, int oldY);
    }

    private OnScrollChangeListener scrollListener;

    public void setOnScrollChangeListener(OnScrollChangeListener listener) {
        scrollListener = listener;
    }

    protected void onScrollChanged(int l, int t, int oldl, int oldt) {
        if (scrollListener != null) scrollListener.onScrollChange(this, l, t, oldl, oldt);
    }

    public void setPadding(int l, int t, int r, int b) {
        padL = l;
        padT = t;
        padR = r;
        padB = b;
    }

    public int getPaddingLeft() {
        return padL;
    }

    public int getPaddingTop() {
        return padT;
    }

    public int getPaddingRight() {
        return padR;
    }

    public int getPaddingBottom() {
        return padB;
    }

    public void setTranslationX(float x) {
        translationX = x;
    }

    public void setClipBounds(Rect clip) {}

    public ArrayList<View> getFocusables(int direction) {
        return new ArrayList<>();
    }

    public boolean requestFocus(int direction, Rect previouslyFocusedRect) {
        return false;
    }

    public void setTranslationY(float y) {
        translationY = y;
    }

    public float getTranslationY() {
        return translationY;
    }

    public void setScaleX(float x) {
        scaleX = x;
    }

    public void setScaleY(float y) {
        scaleY = y;
    }

    public void setPivotX(float x) {
        pivotX = x;
    }

    public void setPivotY(float y) {
        pivotY = y;
    }

    public void setRotation(float degrees) {
        rotation = degrees;
    }

    public Matrix getMatrix() {
        Matrix matrix = new Matrix();
        if (scaleX != 1f || scaleY != 1f || rotation != 0f || translationX != 0f || translationY != 0f) {
            matrix.setTranslate(-pivotX, -pivotY);
            if (scaleX != 1f || scaleY != 1f) matrix.postScale(scaleX, scaleY);
            if (rotation != 0f) matrix.postRotate(rotation);
            matrix.postTranslate(pivotX + translationX, pivotY + translationY);
        }
        return matrix;
    }

    public void setVerticalScrollBarEnabled(boolean enabled) {
        verticalBar = enabled;
    }

    public boolean isVerticalScrollBarEnabled() {
        return verticalBar;
    }

    public void setHorizontalScrollBarEnabled(boolean enabled) {
        horizontalBar = enabled;
    }

    public boolean isHorizontalScrollBarEnabled() {
        return horizontalBar;
    }

    public void setOverScrollMode(int mode) {
        overScrollMode = mode;
    }

    public int getOverScrollMode() {
        return overScrollMode;
    }

    public void getLocationInWindow(int[] out) {
        out[0] = 0;
        out[1] = 0;
    }

    public boolean post(Runnable r) {
        r.run();
        return true;
    }

    public void postOnAnimation(Runnable r) {
        pendingAnimation = r;
    }

    public boolean removeCallbacks(Runnable r) {
        if (pendingAnimation == r) pendingAnimation = null;
        return true;
    }

    public boolean stepAnimation() {
        Runnable r = pendingAnimation;
        if (r == null) return false;
        pendingAnimation = null;
        r.run();
        return true;
    }

    public boolean hasPendingAnimation() {
        return pendingAnimation != null;
    }

    public void fireLayoutChange() {
        for (OnLayoutChangeListener l : new ArrayList<>(layoutListeners)) {
            l.onLayoutChange(this, left, top, left + width, top + height, left, top, left + width, top + height);
        }
    }

    public void postInvalidateOnAnimation() {}

    public boolean startNestedScroll(int axes) {
        return false;
    }

    public void stopNestedScroll() {}

    public boolean dispatchNestedScroll(int dxConsumed, int dyConsumed, int dxUnconsumed, int dyUnconsumed, int[] offsetInWindow) {
        return false;
    }

    public ViewParent getParent() {
        return parent;
    }

    public ViewPropertyAnimator animate() {
        return new ViewPropertyAnimator();
    }

    public boolean dispatchTouchEvent(MotionEvent e) {
        return onTouchEvent(e);
    }

    public boolean onTouchEvent(MotionEvent e) {
        return false;
    }

    public void computeScroll() {}

    public boolean canScrollHorizontally(int direction) {
        return false;
    }

    public boolean canScrollVertically(int direction) {
        return false;
    }

    public void addOnLayoutChangeListener(OnLayoutChangeListener l) {
        layoutListeners.add(l);
    }

    public void removeOnLayoutChangeListener(OnLayoutChangeListener l) {
        layoutListeners.remove(l);
    }

    public void setVisibility(int visibility) {
        this.visibility = visibility;
    }

    public int getVisibility() {
        return visibility;
    }

    public ViewGroup.LayoutParams getLayoutParams() {
        return params;
    }

    public void setLayoutParams(ViewGroup.LayoutParams params) {
        this.params = params;
    }

    public void onDrawForeground(Canvas canvas) {}

    public int getVerticalScrollbarPosition() {
        return SCROLLBAR_POSITION_DEFAULT;
    }

    public int getLayoutDirection() {
        return 0;
    }
}
