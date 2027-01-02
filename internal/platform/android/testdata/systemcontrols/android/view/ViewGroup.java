package android.view;

import android.content.Context;
import android.graphics.Canvas;
import java.util.ArrayList;
import java.util.List;

public class ViewGroup extends View {
    public static class LayoutParams {
        public static final int MATCH_PARENT = -1;
        public static final int WRAP_CONTENT = -2;
        public int width, height;

        public LayoutParams(int width, int height) { this.width = width; this.height = height; }
    }

    public static class MarginLayoutParams extends LayoutParams {
        public int startMargin, endMargin, topMargin, bottomMargin;

        public MarginLayoutParams(int width, int height) { super(width, height); }
        public void setMarginStart(int s) { startMargin = s; }
        public void setMarginEnd(int e) { endMargin = e; }
    }

    private final List<View> children = new ArrayList<>();

    public ViewGroup(Context context) { super(context); }

    public void addView(View child) {
        addView(child, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));
    }

    public void addView(View child, LayoutParams lp) {
        child.parent = this;
        child.layoutParams = lp;
        children.add(child);
    }

    public void removeAllViews() {
        for (View c : children) c.parent = null;
        children.clear();
    }

    public int getChildCount() { return children.size(); }
    public View getChildAt(int i) { return children.get(i); }

    @Override
    protected void dispatchDraw(Canvas canvas) {
        for (View c : children) {
            if (c.getVisibility() != GONE) c.draw(canvas);
        }
    }
}
