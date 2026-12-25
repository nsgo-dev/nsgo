package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestTouchpadSwipeInScrollingHostJava runs NsgoView.wheelSwipe inside a host's scroll view, which takes any touch that moves past its slop unless the surface asks it not to: a swipe OnWheel takes stays with it to the end, and one it leaves reaches the views below and then the host.
func TestTouchpadSwipeInScrollingHostJava(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	const start = "private boolean wheelSwipe(MotionEvent e) {"
	_, code, ok := strings.Cut(string(src), start)
	if !ok {
		t.Fatal("NsgoView.java missing wheelSwipe")
	}
	code, _, ok = strings.Cut(code, "/** The innermost view whose OnWheel takes")
	if !ok {
		t.Fatal("NsgoView.java missing swipeTarget after wheelSwipe")
	}
	runJava(t, "SwipeCheck", strings.Replace(swipeCheck, "WHEEL_SWIPE", start+code, 1), "Protocol.java", "WheelScroll.java")
}

// swipeCheck stands in for what wheelSwipe uses of Android and NsgoView, whose own code replaces WHEEL_SWIPE.
const swipeCheck = `package dev.oneo.nsgo;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

final class SwipeCheck {
    static final class Build {
        static final class VERSION {
            static int SDK_INT = 34;
        }
    }

    static final class MotionEvent {
        static final int ACTION_DOWN = 0, ACTION_UP = 1, ACTION_MOVE = 2, ACTION_CANCEL = 3;
        static final int CLASSIFICATION_TWO_FINGER_SWIPE = 3;
        final int action;
        final float x, y;
        boolean recycled;

        MotionEvent(int action, float x, float y) {
            this.action = action;
            this.x = x;
            this.y = y;
        }

        static MotionEvent obtain(MotionEvent e) {
            return new MotionEvent(e.getActionMasked(), e.x, e.y);
        }

        int getActionMasked() {
            if (recycled) throw new IllegalStateException("used after recycling");
            return action;
        }

        int getClassification() { return CLASSIFICATION_TWO_FINGER_SWIPE; }
        float getX() { return x; }
        float getY() { return y; }
        int getMetaState() { return 0; }

        void recycle() {
            if (recycled) throw new IllegalStateException("recycled twice");
            recycled = true;
        }
    }

    static final class VelocityTracker {
        static VelocityTracker obtain() { return new VelocityTracker(); }
        void addMovement(MotionEvent e) {}
        void computeCurrentVelocity(int units) {}
        float getXVelocity() { return 0; }
        float getYVelocity() { return -700; }
        void recycle() {}
    }

    interface ViewParent {
        void requestDisallowInterceptTouchEvent(boolean disallow);
    }

    static final class Node {
        final int id = 7;
        final Object view = this;
        float minHorizontalRatio;
    }

    static final class Pointer {
        void stay(float x, float y, int metaState) {}
    }

    static final class Handler {
        void removeCallbacks(Runnable r) {}
    }

    /** The host's scroll view: ViewGroup's dispatch with ScrollView's onInterceptTouchEvent. */
    final class Host implements ViewParent {
        boolean disallowed, taken;
        float downY;

        @Override
        public void requestDisallowInterceptTouchEvent(boolean disallow) {
            disallowed = disallow;
        }

        void send(int action, float y) {
            if (action == MotionEvent.ACTION_DOWN) {
                disallowed = taken = false;
                downY = y;
            }
            if (!taken && action == MotionEvent.ACTION_MOVE && !disallowed && Math.abs(y - downY) > 8) {
                taken = true;
                dispatchTouchEvent(new MotionEvent(MotionEvent.ACTION_CANCEL, 50, y));
            }
            if (taken) log.add("host " + action);
            else dispatchTouchEvent(new MotionEvent(action, 50, y));
        }
    }

    private final List<String> log = new ArrayList<>();
    private final Map<Integer, Node> nodes = new HashMap<>();
    private final Host host = new Host();
    private final Node node = new Node();
    private final Pointer mouse = new Pointer();
    private final Handler ui = new Handler();
    private final float density = 1;
    private final WheelScroll wheelScroll = new WheelScroll((id, phase, x, y, pageX, pageY, dx, dy, vx, vy, touchpad, mods) ->
            log.add("wheel " + phase + " " + Math.round(dy) + " " + Math.round(vy)));
    private final Runnable wheelEnd = wheelScroll::end;
    private Node swipe;
    private MotionEvent swipeDown;
    private float swipeX, swipeY, swipeFingerX, swipeFingerY;
    private VelocityTracker swipeSpeed;

    SwipeCheck() {
        nodes.put(node.id, node);
    }

    private ViewParent getParent() { return host; }

    private static int modifiers(int meta) { return meta; }

    private static float[] fromView(Object ancestor, Object view, float x, float y) { return new float[] {x, y}; }

    private Node swipeTarget(float x, float y, float dx, float dy) {
        return WheelScroll.takesSwipe(WheelScroll.SOURCE_ANY, node.minHorizontalRatio, dx, dy) ? node : null;
    }

    boolean dispatchTouchEvent(MotionEvent e) {
        if (wheelSwipe(e)) return true;
        log.add("touch " + e.getActionMasked());
        return true;
    }

    WHEEL_SWIPE

    private void expect(String what, String... want) {
        if (!log.equals(List.of(want))) throw new AssertionError(what + ": got " + log + ", want " + List.of(want));
        log.clear();
    }

    public static void main(String[] args) {
        int down = MotionEvent.ACTION_DOWN, up = MotionEvent.ACTION_UP, move = MotionEvent.ACTION_MOVE, cancel = MotionEvent.ACTION_CANCEL;
        String began = "wheel " + Protocol.GESTURE_BEGAN, changed = "wheel " + Protocol.GESTURE_CHANGED, ended = "wheel " + Protocol.GESTURE_ENDED;
        SwipeCheck c = new SwipeCheck();

        c.host.send(down, 100);
        c.host.send(move, 88);
        c.host.send(move, 70);
        c.host.send(up, 70);
        c.expect("a swipe OnWheel takes", began + " -12 0", changed + " -18 0", ended + " 0 -700");

        c.node.minHorizontalRatio = 1;
        c.host.send(down, 100);
        c.host.send(move, 96);
        c.host.send(move, 80);
        c.host.send(up, 80);
        c.expect("a swipe OnWheel leaves", "touch 0", "touch 2", "touch 3", "host 2", "host 1");
        c.node.minHorizontalRatio = 0;

        c.host.send(down, 100);
        c.host.send(cancel, 100);
        c.expect("a swipe cancelled before it moves", "touch 0", "touch 3");

        c.host.send(down, 100);
        c.host.send(up, 100);
        c.expect("a swipe lifted before it moves");

        c.host.send(down, 100);
        c.host.send(move, 88);
        c.host.send(down, 100);
        c.host.send(move, 88);
        c.host.send(cancel, 88);
        c.expect("a swipe cut short by another", began + " -12 0", ended + " 0 0", began + " -12 0", ended + " 0 0");

        c.host.send(down, 100);
        c.host.send(move, 88);
        c.nodes.clear();
        c.wheelScroll.cancel(c.node.id);
        c.host.send(move, 70);
        c.host.send(up, 70);
        c.expect("a swipe whose view goes", began + " -12 0");
        c.nodes.put(c.node.id, c.node);

        Build.VERSION.SDK_INT = 33;
        c.host.send(down, 100);
        c.host.send(move, 96);
        c.host.send(up, 96);
        c.expect("before Android 14", "touch 0", "touch 2", "touch 1");
        System.out.println("ok");
    }
}
`
