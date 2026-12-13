package android.view;

import android.content.Context;
import android.content.res.Configuration;
import android.content.res.Resources;

public class View {
    public interface OnTouchListener {
        boolean onTouch(View v, MotionEvent event);
    }

    private final Context context;

    public View(Context context) {
        this.context = context;
    }

    public Context getContext() {
        return context;
    }

    ViewParent parent;
    private ViewGroup.LayoutParams params;

    public ViewParent getParent() {
        return parent;
    }

    public ViewGroup.LayoutParams getLayoutParams() {
        return params;
    }

    public void setLayoutParams(ViewGroup.LayoutParams params) {
        this.params = params;
    }

    public Resources getResources() {
        return new Resources();
    }

    public void dispatchConfigurationChanged(Configuration newConfig) {}

    public void setVerticalScrollBarEnabled(boolean enabled) {}

    public void setHorizontalScrollBarEnabled(boolean enabled) {}

    public void setOnTouchListener(OnTouchListener l) {}

    public int getWidth() {
        return 0;
    }

    public int getHeight() {
        return 0;
    }
}
