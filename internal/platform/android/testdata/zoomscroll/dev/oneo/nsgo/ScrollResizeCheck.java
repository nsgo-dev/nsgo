package dev.oneo.nsgo;

import android.content.Context;
import android.os.SystemClock;
import android.view.MotionEvent;
import android.view.View;
import android.widget.FrameLayout;

public final class ScrollResizeCheck {
    private static final class Host implements Scrolling.Host {
        int height = 800;
        int applied;
        int reportedCount = -1;
        float reportedY;

        @Override public int scrollTargetHeight() { return height; }
        @Override public void scrollApplied(int count) { applied += count; }
        @Override public void scrollEvent(int kind, float x, float y, float zoom) {}
        @Override public void scrolled(float x, float y, float zoom) {
            check(reportedCount == -1, "unexpected extra scroll report at " + y);
            reportedCount = applied;
            reportedY = y;
        }

        void expectReport(int y, int count) {
            check(reportedY == y && reportedCount == count,
                    "expected offset " + y + " with count " + count + ", got " + reportedY + " with count " + reportedCount);
            reportedCount = -1;
        }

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
        scroll.setOnScrollChangeListener((v, x, y, oldX, oldY) -> host.scrolled(scroll.offsetX(), scroll.offsetY(), 1));
        scroll.addView(content);
        frame.addView(scroll);
        resize(scroll, 800);
        scroll.scrollToPoints(0, 1200, false);
        host.expectReport(1200, 1);

        host.height = 500;
        scroll.scrollToPoints(0, 1500, false);
        resize(scroll, 650);
        host.expectReport(1350, 1);
        resize(scroll, 500);
        host.expectReport(1500, 2);

        host.height = 300;
        scroll.scrollToPoints(0, 1700, false);
        scroll.dispatchTouchEvent(new MotionEvent(MotionEvent.ACTION_DOWN, 30, 30, 10));
        host.expectReport(1500, 3);
        scroll.dispatchTouchEvent(new MotionEvent(MotionEvent.ACTION_UP, 30, 30, 20));
        resize(scroll, 300);
        check(scroll.getScrollY() == 1500, "touch must cancel the pending scroll");

        host.height = 200;
        scroll.scrollToPoints(0, 1100, false);
        host.expectReport(1100, 4);
        resize(scroll, 200);
        check(scroll.getScrollY() == 1100, "an in-range target must not snap to the bottom");

        host.height = 100;
        scroll.scrollToPoints(0, 1900, false);
        host.expectReport(1800, 4);
        scroll.scrollByPoints(0, -25);
        check(host.applied == 4, "an anchor shift must not acknowledge the pending scroll early");
        resize(scroll, 100);
        host.expectReport(1875, 6);

        // The keyboard starts closing before the viewport reaches its target.
        host.height = 50;
        scroll.scrollToPoints(0, 1950, false);
        host.expectReport(1900, 6);
        resize(scroll, 75);
        host.expectReport(1925, 6);
        host.height = 100;
        resize(scroll, 75);
        host.expectReport(1925, 7);
        resize(scroll, 100);
        check(host.reportedCount == -1, "the completed scroll must not follow the growing viewport");

        scroll.scrollToPoints(0, 1200, false);
        host.expectReport(1200, 8);
        host.height = 50;
        scroll.scrollToPoints(0, 1950, true);
        check(host.applied == 9, "animated scrolls must be acknowledged immediately");
        resize(scroll, 50);
        SystemClock.now += 500;
        check(scroll.stepAnimation(), "expected an animated scroll");
        host.expectReport(1900, 9);
    }

    private static void resize(Scrolling.VScroll scroll, int height) {
        scroll.setSize(400, height);
        scroll.fireLayoutChange();
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }
}
