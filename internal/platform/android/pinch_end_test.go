package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestPinchEndsAtLastReportedCenterJava runs NsgoView's pinch callbacks under a detector that calls them as Android's does: whichever finger lifts, joins or draws near the other, the pinch ends or is cancelled at the center its last change reported.
func TestPinchEndsAtLastReportedCenterJava(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	const start = "public boolean onScaleBegin(ScaleGestureDetector d) {"
	_, code, ok := strings.Cut(string(src), start)
	if !ok {
		t.Fatal("NsgoView.java missing onScaleBegin")
	}
	code, _, ok = strings.Cut(code, "/** Where a pinch is about")
	if !ok {
		t.Fatal("NsgoView.java missing focus after the pinch callbacks")
	}
	runJava(t, "PinchCheck", strings.Replace(pinchCheck, "PINCH_CALLBACKS", "@Override\n"+start+code, 1), "Protocol.java")
}

// pinchCheck stands in for what the pinch callbacks use of Android and NsgoView.Gestures, whose own code replaces PINCH_CALLBACKS.
const pinchCheck = `package dev.oneo.nsgo;

import java.util.ArrayList;
import java.util.List;

interface OnScaleGestureListener {
    boolean onScaleBegin(ScaleGestureDetector d);
    boolean onScale(ScaleGestureDetector d);
    void onScaleEnd(ScaleGestureDetector d);
}

/** Android's detector for fingers in a row, without its slop: it moves its focus before it ends a scale, leaving out a finger that lifts, and ends and restarts one as fingers join or leave or come too near. */
final class ScaleGestureDetector {
    static final int DOWN = 0, UP = 1, MOVE = 2, CANCEL = 3, POINTER_DOWN = 5, POINTER_UP = 6;
    private static final float MIN_SPAN = 40;

    private final OnScaleGestureListener listener;
    private boolean inProgress;
    private float focusX, span, previousSpan;

    ScaleGestureDetector(OnScaleGestureListener listener) {
        this.listener = listener;
    }

    void onTouchEvent(int action, int index, float... xs) {
        if (action == UP || action == CANCEL) {
            if (inProgress) listener.onScaleEnd(this);
            inProgress = false;
            return;
        }
        int skip = action == POINTER_UP ? index : -1;
        int count = skip < 0 ? xs.length : xs.length - 1;
        float sum = 0, deviation = 0;
        for (int i = 0; i < xs.length; i++) if (i != skip) sum += xs[i];
        focusX = sum / count;
        for (int i = 0; i < xs.length; i++) if (i != skip) deviation += Math.abs(xs[i] - focusX);
        span = 2 * deviation / count;
        boolean wasInProgress = inProgress;
        if (inProgress && (span < MIN_SPAN || action != MOVE)) {
            listener.onScaleEnd(this);
            inProgress = false;
        }
        if (!inProgress && span >= MIN_SPAN && (wasInProgress || action == MOVE)) {
            previousSpan = span;
            inProgress = listener.onScaleBegin(this);
        }
        if (action == MOVE && inProgress) listener.onScale(this);
        previousSpan = span;
    }

    float getFocusX() { return focusX; }
    float getScaleFactor() { return span / previousSpan; }
    long getTimeDelta() { return 16; }
}

final class PinchCheck implements OnScaleGestureListener {
    static final class Node {}

    private final ScaleGestureDetector scaler = new ScaleGestureDetector(this);
    private final List<String> log = new ArrayList<>();
    private final Node pinch = new Node();
    private boolean pinching, pinchTookPress, cancelling;
    private float scale = 1, scaleVelocity, pinchX, pinchY;

    private void claim(Node n) {}

    private float[] focus(Node n, ScaleGestureDetector d) { return new float[] {d.getFocusX(), 0}; }

    private void gesture(Node n, int kind, int phase, float x, float y, float vx, float vy, float value) {
        log.add(phase + " " + Math.round(x));
    }

    PINCH_CALLBACKS

    /** Follows the fingers as Gestures.track does. */
    private void send(int action, int index, float... xs) {
        cancelling = action == ScaleGestureDetector.CANCEL;
        scaler.onTouchEvent(action, index, xs);
        if (pinching && (action == ScaleGestureDetector.UP || action == ScaleGestureDetector.POINTER_UP || cancelling)) finishPinch(cancelling);
    }

    private void expect(String what, String... want) {
        if (!log.equals(List.of(want))) throw new AssertionError(what + ": got " + log + ", want " + List.of(want));
        log.clear();
    }

    /** Puts two fingers down at 100 and 300, which begins a pinch about 200. */
    private void begin() {
        send(ScaleGestureDetector.DOWN, 0, 100);
        send(ScaleGestureDetector.POINTER_DOWN, 1, 100, 300);
        send(ScaleGestureDetector.MOVE, 0, 100, 300);
    }

    public static void main(String[] args) {
        int up = ScaleGestureDetector.UP, move = ScaleGestureDetector.MOVE, cancel = ScaleGestureDetector.CANCEL;
        int join = ScaleGestureDetector.POINTER_DOWN, lift = ScaleGestureDetector.POINTER_UP;
        String began = Protocol.GESTURE_BEGAN + " ", changed = Protocol.GESTURE_CHANGED + " ";
        String ended = Protocol.GESTURE_ENDED + " ", cancelled = Protocol.GESTURE_CANCELLED + " ";
        PinchCheck c = new PinchCheck();

        for (int finger = 0; finger < 2; finger++) {
            c.begin();
            c.send(move, 0, 90, 330);
            c.send(lift, finger, 90, 330);
            c.send(up, 0, finger == 0 ? 330 : 90);
            c.expect("finger " + finger + " lifting first", began + 200, changed + 200, changed + 210, ended + 210);
        }

        c.begin();
        c.send(join, 2, 100, 300, 500);
        c.send(cancel, 0, 100, 300, 500);
        c.expect("a cancel as a third finger joins", began + 200, changed + 200, cancelled + 200);

        c.begin();
        c.send(join, 2, 100, 300, 500);
        c.send(move, 0, 100, 300, 500);
        c.send(lift, 2, 100, 300, 500);
        c.send(cancel, 0, 100, 300);
        c.expect("a third finger lifting", began + 200, changed + 200, changed + 300, ended + 300);

        c.begin();
        c.send(move, 0, 190, 220);
        c.send(move, 0, 100, 320);
        c.send(lift, 1, 100, 320);
        c.send(up, 0, 100);
        c.expect("fingers coming near and parting", began + 200, changed + 200, changed + 210, ended + 210);

        c.begin();
        c.send(move, 0, 190, 220);
        c.send(lift, 1, 190, 220);
        c.send(up, 0, 190);
        c.expect("fingers lifting near each other", began + 200, changed + 200, ended + 200);
        System.out.println("ok");
    }
}
`
