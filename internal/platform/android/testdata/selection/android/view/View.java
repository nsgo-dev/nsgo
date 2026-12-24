package android.view;

import android.content.Context;

public class View {
    public static final int VISIBLE = 0;
    private final Context context;
    private int x, y;
    private boolean attached = true;
    ViewGroup parent;

    protected View(Context context, int x, int y) {
        this.context = context;
        this.x = x;
        this.y = y;
    }

    public void setLocation(int x, int y) {
        this.x = x;
        this.y = y;
    }

    public void setAttached(boolean attached) {
        this.attached = attached;
    }

    public Context getContext() { return context; }

    public int getVisibility() { return VISIBLE; }

    public boolean isAttachedToWindow() { return attached; }

    public ViewGroup getParent() { return parent; }

    public int getLeft() { return x; }

    public int getRight() { return x; }

    public int getTop() { return y; }

    public int getBottom() { return y; }

    public void getLocationInWindow(int[] at) {
        at[0] = x;
        at[1] = y;
    }

    public void getLocationOnScreen(int[] at) { getLocationInWindow(at); }

    /** The layout set last, for checks. */
    public Object layout;

    public void setLayoutParams(Object params) { layout = params; }

    public void bringToFront() {}

    /** The touch listener set, for checks. */
    public OnTouchListener touchListener;

    public void setOnTouchListener(OnTouchListener listener) { touchListener = listener; }

    public interface OnTouchListener {
        boolean onTouch(View view, MotionEvent event);
    }
}
