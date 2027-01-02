package android

import (
	"os"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestHiddenAnimationsTakeNoFrames runs NsgoView's frame scheduling on the JVM
// over a counting Choreographer and Handler: an animation whose views are
// hidden, or whose window is, posts one timer at its end instead of display
// frames, an endless one posts nothing, and both draw at once when shown again.
func TestHiddenAnimationsTakeNoFrames(t *testing.T) {
	testhost.RequireSource(t)
	source, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	const start, end = "    private boolean nodeVisible(int id) {", "    /** Whether this view's window shows, so its clock can tick. */"
	_, rest, ok := strings.Cut(string(source), start)
	body, _, found := strings.Cut(rest, end)
	if !ok || !found {
		t.Fatal("missing NsgoView's frame scheduling")
	}
	runJava(t, "HiddenFramesCheck", `package dev.oneo.nsgo;

interface ViewParent {}

class View implements ViewParent {
    static final int VISIBLE = 0, GONE = 8;
    View parent;
    int visibility;
    ViewParent getParent() { return parent; }
    int getVisibility() { return visibility; }
}

class Choreographer {
    interface FrameCallback { void doFrame(long now); }
    static final Choreographer one = new Choreographer();
    FrameCallback posted;
    int frames;
    static Choreographer getInstance() { return one; }
    void postFrameCallback(FrameCallback c) { posted = c; frames++; }
    void removeFrameCallback(FrameCallback c) { posted = null; }
}

class HiddenFramesCheck extends View {
    static class Handler {
        Runnable posted;
        long delay;
        int timers;
        void postDelayed(Runnable r, long ms) { posted = r; delay = ms; timers++; }
        void removeCallbacks(Runnable r) { if (posted == r) posted = null; }
    }
    static class Node { View view; }

    static final long MS = 1_000_000L;
    static final Choreographer display = Choreographer.one;
    final Handler ui = new Handler();
    final java.util.Map<Integer, Node> nodes = new java.util.HashMap<>();
    final java.util.List<String> reports = new java.util.ArrayList<>();
    final Animator animator = new Animator((id, value, finished) -> reports.add(id + " " + finished));
    final java.util.List<Object> moving = new java.util.ArrayList<>(), ghosts = new java.util.ArrayList<>();
    final Choreographer.FrameCallback tick = this::tick;
    final Runnable animatorDeadline = this::onAnimatorDeadline;
    final Runnable animatorPaced = this::onAnimatorPaced;
    boolean windowShows = true, ticking, frameWanted, measuring, animatorDeadlineOn, animatorPacedOn;
    long animatorDeadlineAt, animatorPacedAt;
    int drawn, handed;

    boolean isAttachedToWindow() { return true; }
    int getWindowVisibility() { return windowShows ? VISIBLE : GONE; }
    boolean isVisibleInWindow() { return windowShows; }
    double displayRefreshRate() { return 60.0; }
    void handFrame() { handed++; }
    void applyAnimated() { animator.changed((id, v) -> drawn++); }

    private void tick(long now) {
        ticking = false;
        animator.stepFrame(now);
        applyAnimated();
        updateClock();
    }

`+start+body+`
    static void check(String msg, boolean ok) {
        if (!ok) throw new AssertionError(msg);
    }

    void start(int id, long ms, boolean loop) {
        Animator.Spec s = new Animator.Spec();
        s.kind = Animator.TIMING;
        s.value = 1;
        s.to = id;
        s.duration = ms * MS;
        s.easing = new Animator.Easing();
        if (loop) {
            Animator.Spec l = new Animator.Spec();
            l.kind = Animator.LOOP;
            l.steps = new Animator.Spec[] {s};
            s = l;
        }
        Animator.Op o = new Animator.Op();
        o.kind = Animator.START;
        o.id = id;
        o.animation = s;
        animator.apply(o);
        visibilityChanged();
    }

    void frame() {
        Choreographer.FrameCallback c = display.posted;
        display.posted = null;
        c.doFrame(System.nanoTime());
    }

    /** Runs the timer once it is due. */
    void timer() throws InterruptedException {
        Thread.sleep(ui.delay);
        Runnable r = ui.posted;
        ui.posted = null;
        r.run();
    }

    public static void main(String[] args) throws InterruptedException {
        HiddenFramesCheck v = new HiddenFramesCheck();
        View page = new View(), box = new View();
        page.parent = v;
        box.parent = page;
        Node n = new Node();
        n.view = box;
        v.nodes.put(7, n);
        Animator.Op o = new Animator.Op();
        o.kind = Animator.CREATE_VALUE;
        o.node = 1;
        v.animator.apply(o);
        o = new Animator.Op();
        o.kind = Animator.BIND;
        o.node = 1;
        o.view = 7;
        o.prop = Animator.PROP_TRANSLATE_X;
        v.animator.apply(o);

        // Hidden with its page, a finite run takes a timer and no frame, and ends on time.
        page.visibility = GONE;
        long began = System.nanoTime();
        v.start(2, 120, false);
        check("a hidden run took a frame", display.frames == 0 && !v.ticking);
        while (v.animator.running()) v.timer();
        long took = (System.nanoTime() - began) / MS;
        check("ended after " + took + " ms", took >= 119 && v.reports.equals(java.util.List.of("2 true")));
        check(v.ui.timers + " timers", v.ui.timers == 2 && v.ui.posted == null && display.frames == 0);

        // An endless one waits for nothing at all.
        v.start(3, 100, true);
        check("a hidden loop is scheduled", display.posted == null && v.ui.posted == null);

        // Shown, it runs with the display; hidden and shown again, it draws at once where it is by now.
        page.visibility = VISIBLE;
        v.visibilityChanged();
        v.frame();
        page.visibility = GONE;
        v.visibilityChanged();
        check("a loop hidden again is scheduled", display.posted == null && v.ui.posted == null);
        Thread.sleep(30);
        int drawn = v.drawn;
        page.visibility = VISIBLE;
        v.visibilityChanged();
        check("not drawn as it shows", v.drawn == drawn + 1);
        check("no frame as it shows", display.posted != null);
        v.frame();
        v.frame();
        check("frames stopped while shown", display.posted != null && v.ui.posted == null);

        // Hidden again, or with its window, it gives up the frame it waits for.
        box.visibility = GONE;
        v.visibilityChanged();
        check("still ticking hidden", display.posted == null && !v.ticking);
        box.visibility = VISIBLE;
        v.visibilityChanged();
        v.windowShows = false;
        v.visibilityChanged();
        check("still ticking behind a hidden window", display.posted == null && !v.ticking);

        // A frame the app waits for is kept.
        v.windowShows = true;
        v.visibilityChanged();
        v.frameWanted = true;
        v.windowShows = false;
        v.visibilityChanged();
        check("dropped the app's frame", display.posted != null);
        v.frame();
        check("the app's frame was not handed on", v.handed == 1 && display.posted == null);

        // Stop the uncapped loop and verify capped-only animations pace on Handler instead of Choreographer.
        v.frameWanted = false;
        v.windowShows = true;
        Animator.Op stop = new Animator.Op();
        stop.kind = Animator.STOP;
        stop.id = 3;
        v.animator.apply(stop);
        v.updateClock();
        check("still scheduled when idle", display.posted == null && v.ui.posted == null && !v.ticking && !v.animatorPacedOn);

        int framesBefore = display.frames;
        Animator.Spec capSpec = new Animator.Spec();
        capSpec.kind = Animator.TIMING;
        capSpec.value = 1;
        capSpec.to = 100;
        capSpec.duration = 1000 * MS;
        capSpec.easing = new Animator.Easing();
        Animator.Spec capLoop = new Animator.Spec();
        capLoop.kind = Animator.LOOP;
        capLoop.steps = new Animator.Spec[] {capSpec};
        Animator.Op capStart = new Animator.Op();
        capStart.kind = Animator.START;
        capStart.id = 4;
        capStart.animation = capLoop;
        capStart.frameRate = 5.0; // 200 ms period
        v.animator.apply(capStart);
        v.updateClock();
        check("capped run used Choreographer", display.frames == framesBefore && display.posted == null && !v.ticking);
        check("capped run did not schedule immediate paced timer", v.animatorPacedOn && v.ui.posted == v.animatorPaced && v.ui.delay == 0);

        // First paced tick advances the animation and schedules the next step ~200 ms out without Choreographer.
        v.timer();
        check("first paced tick used Choreographer", display.frames == framesBefore && display.posted == null && !v.ticking);
        check("next paced delay = " + v.ui.delay, v.animatorPacedOn && v.ui.posted == v.animatorPaced && v.ui.delay >= 180 && v.ui.delay <= 205);

        // RequestAnimationFrame immediately cancels the paced timer and posts Choreographer.
        v.frameWanted = true;
        v.startTicking();
        check("frameWanted did not promote immediately", v.ticking && display.posted != null && !v.animatorPacedOn && v.ui.posted == null);

        // Once frameWanted is served, the view demotes back to the paced timer.
        v.frameWanted = false;
        v.frame();
        check("did not demote back to paced timer", !v.ticking && display.posted == null && v.animatorPacedOn && v.ui.posted == v.animatorPaced);

        // Starting an uncapped animation on another value also promotes immediately; stopping it demotes back.
        Animator.Op val2 = new Animator.Op();
        val2.kind = Animator.CREATE_VALUE;
        val2.node = 2;
        v.animator.apply(val2);
        Animator.Op bind2 = new Animator.Op();
        bind2.kind = Animator.BIND;
        bind2.node = 2;
        bind2.view = 7;
        bind2.prop = Animator.PROP_TRANSLATE_Y;
        v.animator.apply(bind2);
        Animator.Spec uncappedSpec = new Animator.Spec();
        uncappedSpec.kind = Animator.TIMING;
        uncappedSpec.value = 2;
        uncappedSpec.to = 50;
        uncappedSpec.duration = 500 * MS;
        uncappedSpec.easing = new Animator.Easing();
        Animator.Op startUncapped = new Animator.Op();
        startUncapped.kind = Animator.START;
        startUncapped.id = 5;
        startUncapped.animation = uncappedSpec;
        v.animator.apply(startUncapped);
        v.updateClock();
        check("uncapped run did not promote immediately", v.ticking && display.posted != null && !v.animatorPacedOn && v.ui.posted == null);
        Animator.Op stopUncapped = new Animator.Op();
        stopUncapped.kind = Animator.STOP;
        stopUncapped.id = 5;
        v.animator.apply(stopUncapped);
        v.updateClock();
        check("stopping uncapped run did not demote", !v.ticking && display.posted == null && v.animatorPacedOn && v.ui.posted == v.animatorPaced);

        // Stopping the capped animation parks both Choreographer and the paced timer.
        Animator.Op stopCap = new Animator.Op();
        stopCap.kind = Animator.STOP;
        stopCap.id = 4;
        v.animator.apply(stopCap);
        v.updateClock();
        check("stopping capped run left clock active", !v.ticking && display.posted == null && !v.animatorPacedOn && v.ui.posted == null);
        System.out.println("ok");
    }
}`, "Animator.java", "Protocol.java")
}
