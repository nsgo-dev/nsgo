package android.widget;

import android.content.Context;
import android.view.View;
import android.view.ViewGroup;

public class LinearLayout extends ViewGroup {
    public static final int HORIZONTAL = 0;
    public static final int VERTICAL = 1;

    public static class LayoutParams extends ViewGroup.MarginLayoutParams {
        public float weight;
        public LayoutParams(int w, int h) { super(w, h); }
        public LayoutParams(int w, int h, float weight) { super(w, h); this.weight = weight; }
    }

    private int orientation;
    private int gravity;

    public LinearLayout(Context context) { super(context); }
    public void setOrientation(int o) { orientation = o; }
    public int getOrientation() { return orientation; }
    public void setGravity(int g) { gravity = g; }
    public int getGravity() { return gravity; }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int totalW = getPaddingStart() + getPaddingEnd();
        int maxH = 0;
        int unspec = MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED);
        for (int i = 0; i < getChildCount(); i++) {
            View c = getChildAt(i);
            if (c.getVisibility() == GONE) continue;
            c.measure(unspec, unspec);
            int mStart = 0, mEnd = 0;
            if (c.getLayoutParams() instanceof MarginLayoutParams mlp) {
                mStart = mlp.startMargin;
                mEnd = mlp.endMargin;
            }
            totalW += c.getMeasuredWidth() + mStart + mEnd;
            maxH = Math.max(maxH, c.getMeasuredHeight());
        }
        int totalH = maxH + getPaddingTop() + getPaddingBottom();
        setMeasuredDimension(
                resolveSize(Math.max(totalW, getMinimumWidth()), widthSpec),
                resolveSize(Math.max(totalH, getMinimumHeight()), heightSpec));
    }

    @Override
    public void layout(int l, int t, int r, int b) {
        super.layout(l, t, r, b);
        int x = getPaddingStart();
        for (int i = 0; i < getChildCount(); i++) {
            View c = getChildAt(i);
            if (c.getVisibility() == GONE) continue;
            int cw = c.getMeasuredWidth();
            c.layout(x, 0, x + cw, b - t);
            x += cw;
        }
    }
}
