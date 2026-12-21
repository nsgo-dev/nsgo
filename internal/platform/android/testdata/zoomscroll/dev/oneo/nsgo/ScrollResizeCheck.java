package dev.oneo.nsgo;

import android.content.Context;
import android.view.MotionEvent;
import android.view.View;
import android.widget.FrameLayout;

public final class ScrollResizeCheck {
    private static final class Host implements Scrolling.Host {
        int height = 800;
        int applied;

        @Override public int scrollTargetHeight() { return height; }
        @Override public void scrollApplied(int count) { applied += count; }
        @Override public void scrollEvent(int kind, float x, float y, float zoom) {}
        @Override public void scrolled(float x, float y, float zoom) {}
        @Override public boolean dismissKeyboard() { return false; }
        @Override public boolean onInput(float rawX, float rawY) { return false; }
        @Override public boolean handlesTap(float rawX, float rawY) { return false; }
    }

    public static void main(String[] args) {
        Host host = new Host();
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        View content = new View(ctx);
        content.setSize(400, 2000);
        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, host, 1, content, frame);
        scroll.addView(content);
        frame.addView(scroll);
        resize(scroll, 800);
        scroll.scrollToPoints(0, 1200, false);

        host.height = 500;
        scroll.scrollToPoints(0, 1500, false);
        resize(scroll, 650);
        check(scroll.getScrollY() == 1350, "the offset must follow the shrinking viewport, got " + scroll.getScrollY());
        check(host.applied == 1, "the clamped offset must not acknowledge the second scroll");
        resize(scroll, 500);
        check(scroll.getScrollY() == 1500, "the final offset must reach the new bottom");
        check(host.applied == 2, "the final offset must acknowledge the second scroll");

        host.height = 300;
        scroll.scrollToPoints(0, 1700, false);
        scroll.dispatchTouchEvent(new MotionEvent(MotionEvent.ACTION_DOWN, 30, 30, 10));
        resize(scroll, 300);
        check(scroll.getScrollY() == 1500, "touch must cancel the pending scroll");
        check(host.applied == 3, "the cancelled command must not block user scroll events");

        host.height = 200;
        scroll.scrollToPoints(0, 1100, false);
        resize(scroll, 200);
        check(scroll.getScrollY() == 1100, "an in-range target must not snap to the bottom");

        host.height = 100;
        scroll.scrollToPoints(0, 1900, false);
        scroll.scrollByPoints(0, -25);
        check(host.applied == 4, "an anchor shift must not acknowledge the pending scroll early");
        resize(scroll, 100);
        check(scroll.getScrollY() == 1875, "the pending target must include the anchor shift");
        check(host.applied == 6, "both commands must be acknowledged after reaching the shifted target");
    }

    private static void resize(Scrolling.VScroll scroll, int height) {
        scroll.setSize(400, height);
        scroll.fireLayoutChange();
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }
}
