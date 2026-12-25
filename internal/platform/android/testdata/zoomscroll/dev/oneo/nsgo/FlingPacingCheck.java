package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.Canvas;
import android.view.MotionEvent;
import android.view.View;
import android.widget.FrameLayout;
import java.util.ArrayList;
import java.util.List;

/**
 * Checks Android list fling pacing, variable-height scrollBy carry during an
 * active glide, mid-fling braking and immediate direction reversal, which of
 * the platform's scroll bars show, and the bar keeping within its inset.
 */
public final class FlingPacingCheck {
    public static void main(String[] args) {
        testFlingCarryAndReversal();
        testPlatformBars();
        testBarKeepsWithinItsInset();
    }

    private static void testFlingCarryAndReversal() {
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        frame.setSize(400, 800);
        View content = new View(ctx);
        content.setSize(400, 20000);

        List<Integer> events = new ArrayList<>();
        Scrolling.Host host = new Scrolling.Host() {
            @Override public void scrollEvent(int kind, float x, float y, float zoom) { events.add(kind); }
            @Override public void scrolled(float x, float y, float zoom) {}
            @Override public boolean dismissKeyboard() { return false; }
            @Override public boolean onInput(float rawX, float rawY) { return false; }
            @Override public boolean handlesTap(float rawX, float rawY) { return false; }
        };

        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, host, 2f, content, frame);
        scroll.setSize(400, 800);
        scroll.addView(content);
        frame.addView(scroll);
        scroll.configure(new Scrolling.Config());

        // Start a fast downward fling (velocityY = +3600 px/s -> +60 px/step in stub OverScroller).
        scroll.fling(3600);
        check(scroll.d.moving(), "fling must mark driver moving");
        check(events.contains(Protocol.EVENT_MOMENTUM_START), "fling must emit EVENT_MOMENTUM_START");

        // Advance 3 animation frames.
        for (int i = 0; i < 3; i++) {
            check(scroll.stepAnimation(), "expected pending animation frame " + i);
        }
        int posBeforeCarry = scroll.getScrollY();
        check(posBeforeCarry > 0, "downward fling must advance scrollY, got " + posBeforeCarry);

        // Simulate recycled variable-height row above viewport growing by +25 pt (+50 px at 2x).
        scroll.scrollByPoints(0, 25f);
        int posAfterCarry = scroll.getScrollY();
        check(posAfterCarry == posBeforeCarry + 50,
                "scrollByPoints during active fling must shift scrollY by +50 px: before=" + posBeforeCarry + " after=" + posAfterCarry);

        // Next animation frame must preserve the +50 px carry instead of jumping back.
        check(scroll.stepAnimation(), "expected animation frame after scrollByPoints");
        int posNextFrame = scroll.getScrollY();
        check(posNextFrame > posAfterCarry,
                "post-carry fling frame must continue forward from shifted position: afterCarry=" + posAfterCarry + " next=" + posNextFrame);

        // Brake active fling with ACTION_DOWN and immediately fling in reverse (upward).
        events.clear();
        MotionEvent down = new MotionEvent(MotionEvent.ACTION_DOWN, 200f, 300f, 100L);
        scroll.dispatchTouchEvent(down);
        check(!scroll.d.moving(), "ACTION_DOWN must stop active fling immediately");
        check(!scroll.hasPendingAnimation(), "cancelled fling must remove its pending animation callback");
        check(events.contains(Protocol.EVENT_MOMENTUM_END), "braking touch must emit EVENT_MOMENTUM_END");

        events.clear();
        int reversalStart = scroll.getScrollY();
        scroll.fling(-3600);
        check(scroll.d.moving(), "reverse fling must mark driver moving");
        check(events.contains(Protocol.EVENT_MOMENTUM_START), "reverse fling must emit EVENT_MOMENTUM_START");

        int prev = reversalStart;
        int steps = 0;
        while (scroll.stepAnimation()) {
            int cur = scroll.getScrollY();
            check(cur <= prev, "reverse fling must move monotonically upward: prev=" + prev + " cur=" + cur);
            prev = cur;
            steps++;
            if (steps > 30) throw new AssertionError("reverse fling did not terminate");
        }
        check(prev < reversalStart, "reverse fling must decrease scrollY: start=" + reversalStart + " end=" + prev);
        check(events.contains(Protocol.EVENT_MOMENTUM_END), "completed reverse fling must emit EVENT_MOMENTUM_END");
        check(events.contains(Protocol.EVENT_SCROLL_END), "completed reverse fling must emit EVENT_SCROLL_END");
    }

    /** The platform's own bar shows along the scroll axis only, and nothing is laid over the view. */
    private static void testPlatformBars() {
        Context ctx = new Context();
        FrameLayout frame = new FrameLayout(ctx);
        View content = new View(ctx);
        Scrolling.VScroll v = new Scrolling.VScroll(ctx, silentHost(), 2f, content, frame);
        v.addView(content);
        frame.addView(v);
        Scrolling.HScroll h = new Scrolling.HScroll(ctx, silentHost(), 2f, new View(ctx), new FrameLayout(ctx));
        v.setSize(400, 800);
        content.setSize(400, 4000);

        Scrolling.Config c = new Scrolling.Config();
        v.configure(c);
        h.configure(c);
        checkBars("default vertical", v, true, false);
        checkBars("default horizontal", h, false, true);
        check(frame.getChildCount() == 1, "nothing but the scroll view belongs in its frame, got " + frame.getChildCount());

        c = new Scrolling.Config();
        c.hideIndicator = true;
        v.configure(c);
        h.configure(c);
        checkBars("hidden vertical", v, false, false);
        checkBars("hidden horizontal", h, false, false);
        v.configure(new Scrolling.Config());
        checkBars("vertical shown again", v, true, false);
    }

    private static void checkBars(String what, View view, boolean vertical, boolean horizontal) {
        check(view.isVerticalScrollBarEnabled() == vertical, what + ": vertical bar must be " + vertical);
        check(view.isHorizontalScrollBarEnabled() == horizontal, what + ": horizontal bar must be " + horizontal);
    }

    /** ScrollbarInset maps the platform's track, which the paddings bound, onto the one the inset leaves. */
    private static void testBarKeepsWithinItsInset() {
        Context ctx = new Context();
        View content = new View(ctx);
        content.setSize(400, 4000);
        Scrolling.VScroll scroll = new Scrolling.VScroll(ctx, silentHost(), 2f, content, new FrameLayout(ctx));
        scroll.setSize(400, 800);
        scroll.addView(content);
        Scrolling.Config c = new Scrolling.Config();
        scroll.configure(c);
        check(scroll.d.insetBars(new Canvas()) < 0, "a bar with no inset must be drawn as the platform draws it");

        // 60, 10 and 80 points: 120, 20 and 160 pixels at 2x.
        c = new Scrolling.Config();
        c.barTop = 60;
        c.barRight = 10;
        c.barBottom = 80;
        scroll.configure(c);
        scroll.scrollTo(0, 300);
        checkTrack("inset", scroll, 0, 800);

        // The content's own inset already bounds the platform's track.
        c.insetTop = 20;
        c.insetBottom = 30;
        scroll.configure(c);
        checkTrack("inset over padded content", scroll, 40, 740);

        // The system header's part of that inset still covers the view: the bar starts below it.
        c.insetTop = 50;
        c.headerInset = 50;
        c.barTop = 10;
        scroll.configure(c);
        checkTrack("inset below a header", scroll, 100, 740);
    }

    /** Checks where insetBars maps the platform's track from..to, in viewport pixels. */
    private static void checkTrack(String what, Scrolling.VScroll scroll, float from, float to) {
        Canvas canvas = new Canvas();
        check(scroll.d.insetBars(canvas) >= 0, what + ": the bar must be mapped");
        int y = scroll.getScrollY();
        near(what + ": top of the track", canvas.mapY(y + from) - y, 120);
        near(what + ": bottom of the track", canvas.mapY(y + to) - y, 640);
        near(what + ": right edge of the bar", canvas.mapX(400), 380);
    }

    private static void near(String what, float got, float want) {
        check(Math.abs(got - want) < 0.01f, what + " = " + got + ", want " + want);
    }

    private static Scrolling.Host silentHost() {
        return new Scrolling.Host() {
            @Override public void scrollEvent(int kind, float x, float y, float zoom) {}
            @Override public void scrolled(float x, float y, float zoom) {}
            @Override public boolean dismissKeyboard() { return false; }
            @Override public boolean onInput(float rawX, float rawY) { return false; }
            @Override public boolean handlesTap(float rawX, float rawY) { return false; }
        };
    }

    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }
}
