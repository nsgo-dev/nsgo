package dev.oneo.nsgo;

import android.content.Context;
import android.view.View;
import android.widget.FrameLayout;
import android.widget.ProgressBar;

/** Checks that a refresh spinner on screen follows the top inset. */
public final class RefreshSpinnerCheck {
    public static void main(String[] args) {
        Scrolling.Host host = new Scrolling.Host() {
            @Override public void scrollEvent(int kind, float x, float y, float zoom) {}
            @Override public void scrolled(float x, float y, float zoom) {}
            @Override public boolean dismissKeyboard() { return false; }
            @Override public boolean onInput(float rawX, float rawY) { return false; }
            @Override public boolean handlesTap(float rawX, float rawY) { return false; }
        };
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        View content = new View(ctx);
        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, host, 2f, content, frame);
        scroll.setSize(400, 800);
        scroll.addView(content);
        frame.addView(scroll);
        scroll.configure(refreshing(0));
        int from = top(frame);
        scroll.configure(refreshing(50));
        int to = top(frame);
        if (to != from + 100) throw new AssertionError("the spinner moves from " + from + " to " + to + " as the inset grows by 100 pixels");
    }

    private static Scrolling.Config refreshing(float inset) {
        Scrolling.Config c = new Scrolling.Config();
        c.refreshing = true;
        c.insetTop = inset;
        return c;
    }

    private static int top(FrameLayout frame) {
        return ((FrameLayout.LayoutParams) child(frame, ProgressBar.class).getLayoutParams()).topMargin;
    }

    private static View child(FrameLayout frame, Class<?> kind) {
        for (int i = 0; i < frame.getChildCount(); i++) {
            if (kind.isInstance(frame.getChildAt(i))) return frame.getChildAt(i);
        }
        throw new AssertionError("no " + kind.getSimpleName());
    }
}
