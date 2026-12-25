package android.widget;

import android.content.Context;
import android.view.ViewGroup;

public class FrameLayout extends ViewGroup {
    public FrameLayout(Context context) { super("frame", 0, 0, 100, 100); }
    protected void onLayout(boolean changed, int left, int top, int right, int bottom) {
        width = right - left;
        height = bottom - top;
    }
}
