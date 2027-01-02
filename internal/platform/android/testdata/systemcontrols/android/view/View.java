package android.view;

import android.content.Context;
import android.content.res.Configuration;
import android.content.res.Resources;
import android.graphics.Canvas;
import android.graphics.drawable.Drawable;
import android.view.accessibility.AccessibilityNodeInfo;

public class View {
    public static final int VISIBLE = 0;
    public static final int INVISIBLE = 4;
    public static final int GONE = 8;
    public static final int LAYOUT_DIRECTION_LTR = 0;
    public static final int LAYOUT_DIRECTION_RTL = 1;
    public static final int IMPORTANT_FOR_ACCESSIBILITY_YES = 1;
    public static final int IMPORTANT_FOR_ACCESSIBILITY_NO = 2;

    public interface OnClickListener {
        void onClick(View v);
    }

    public static class AccessibilityDelegate {
        public void onInitializeAccessibilityNodeInfo(View host, AccessibilityNodeInfo info) {
            host.onInitializeAccessibilityNodeInfo(info);
        }
    }

    public static class MeasureSpec {
        public static final int UNSPECIFIED = 0;
        public static final int EXACTLY = 1 << 30;
        public static final int AT_MOST = 2 << 30;
        private static final int MODE_MASK = 0x3 << 30;
        public static int makeMeasureSpec(int size, int mode) { return (size & ~MODE_MASK) | (mode & MODE_MASK); }
        public static int getSize(int spec) { return spec & ~MODE_MASK; }
        public static int getMode(int spec) { return spec & MODE_MASK; }
    }

    private final Context context;
    ViewGroup parent;
    ViewGroup.LayoutParams layoutParams;
    private int visibility = VISIBLE;
    private int paddingStart, paddingTop, paddingEnd, paddingBottom;
    private int minWidth, minHeight;
    private int left, top, right, bottom;
    protected int measuredWidth, measuredHeight;
    private boolean enabled = true;
    private boolean clickable;
    private boolean focusable;
    private boolean selected;
    private int layoutDirection = LAYOUT_DIRECTION_LTR;
    private int importance;
    private int invalidations;
    private int layoutRequests;
    private Drawable background;
    private Object tag;
    private CharSequence contentDescription;
    private OnClickListener clickListener;
    private AccessibilityDelegate accessibilityDelegate;

    public View(Context context) { this.context = context; }

    public Context getContext() { return context; }
    public Resources getResources() { return context.getResources(); }
    public ViewGroup getParent() { return parent; }
    public ViewGroup.LayoutParams getLayoutParams() { return layoutParams; }
    public void setLayoutParams(ViewGroup.LayoutParams p) { layoutParams = p; requestLayout(); }
    public void setVisibility(int v) { visibility = v; requestLayout(); }
    public int getVisibility() { return visibility; }
    public void setMinimumWidth(int w) { minWidth = w; }
    public void setMinimumHeight(int h) { minHeight = h; }
    public int getMinimumWidth() { return minWidth; }
    public int getMinimumHeight() { return minHeight; }
    public void setPadding(int l, int t, int r, int b) { paddingStart = l; paddingTop = t; paddingEnd = r; paddingBottom = b; }
    public void setPaddingRelative(int s, int t, int e, int b) { paddingStart = s; paddingTop = t; paddingEnd = e; paddingBottom = b; }
    public int getPaddingStart() { return paddingStart; }
    public int getPaddingTop() { return paddingTop; }
    public int getPaddingEnd() { return paddingEnd; }
    public int getPaddingBottom() { return paddingBottom; }
    public int getPaddingLeft() { return paddingStart; }
    public int getPaddingRight() { return paddingEnd; }
    public void setEnabled(boolean e) { enabled = e; }
    public boolean isEnabled() { return enabled; }
    public void setClickable(boolean c) { clickable = c; }
    public boolean isClickable() { return clickable; }
    public void setFocusable(boolean f) { focusable = f; }
    public boolean isFocusable() { return focusable; }
    public void setSelected(boolean s) { selected = s; }
    public boolean isSelected() { return selected; }
    public void setBackground(Drawable d) { background = d; }
    public Drawable getBackground() { return background; }
    public void setTag(Object t) { tag = t; }
    public Object getTag() { return tag; }
    public void setContentDescription(CharSequence desc) { contentDescription = desc; }
    public CharSequence getContentDescription() { return contentDescription; }
    public void setImportantForAccessibility(int mode) { importance = mode; }
    public int getImportantForAccessibility() { return importance; }
    public void setOnClickListener(OnClickListener l) { clickListener = l; }
    public void setAccessibilityDelegate(AccessibilityDelegate d) { accessibilityDelegate = d; }
    public void setWillNotDraw(boolean willNotDraw) {}

    public boolean performClick() {
        if (!clickable || !enabled) return false;
        if (clickListener != null) {
            clickListener.onClick(this);
            return true;
        }
        return false;
    }

    public void setLayoutDirection(int dir) {
        if (layoutDirection != dir) {
            layoutDirection = dir;
            onRtlPropertiesChanged(dir);
        }
    }
    public int getLayoutDirection() { return layoutDirection; }
    public void onRtlPropertiesChanged(int layoutDirection) {}

    public void invalidate() { invalidations++; }
    public int getInvalidations() { return invalidations; }
    public void requestLayout() { layoutRequests++; }
    public int getLayoutRequests() { return layoutRequests; }

    public final void measure(int widthSpec, int heightSpec) {
        onMeasure(widthSpec, heightSpec);
    }

    protected void onMeasure(int widthSpec, int heightSpec) {
        setMeasuredDimension(resolveSize(minWidth, widthSpec), resolveSize(minHeight, heightSpec));
    }

    protected final void setMeasuredDimension(int w, int h) {
        measuredWidth = w;
        measuredHeight = h;
    }

    public static int resolveSize(int size, int measureSpec) {
        int mode = MeasureSpec.getMode(measureSpec);
        int specSize = MeasureSpec.getSize(measureSpec);
        if (mode == MeasureSpec.EXACTLY) return specSize;
        if (mode == MeasureSpec.AT_MOST) return Math.min(size, specSize);
        return size;
    }

    public int getMeasuredWidth() { return measuredWidth; }
    public int getMeasuredHeight() { return measuredHeight; }

    public void layout(int l, int t, int r, int b) {
        int oldW = right - left, oldH = bottom - top;
        left = l; top = t; right = r; bottom = b;
        int newW = r - l, newH = b - t;
        if (newW != oldW || newH != oldH) {
            onSizeChanged(newW, newH, oldW, oldH);
        }
    }

    protected void onSizeChanged(int w, int h, int oldw, int oldh) {}
    public int getLeft() { return left; }
    public int getTop() { return top; }
    public int getRight() { return right; }
    public int getBottom() { return bottom; }
    public int getWidth() { return right - left; }
    public int getHeight() { return bottom - top; }

    public void draw(Canvas canvas) {
        onDraw(canvas);
        dispatchDraw(canvas);
    }

    protected void onDraw(Canvas canvas) {}
    protected void dispatchDraw(Canvas canvas) {}

    public void dispatchConfigurationChanged(Configuration cfg) { onConfigurationChanged(cfg); }
    protected void onConfigurationChanged(Configuration newConfig) {}

    public AccessibilityNodeInfo createAccessibilityNodeInfoForTest() {
        AccessibilityNodeInfo info = new AccessibilityNodeInfo();
        if (accessibilityDelegate != null) {
            accessibilityDelegate.onInitializeAccessibilityNodeInfo(this, info);
        } else {
            onInitializeAccessibilityNodeInfo(info);
        }
        return info;
    }

    public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {}
}
