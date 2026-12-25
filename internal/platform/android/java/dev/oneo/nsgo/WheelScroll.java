package dev.oneo.nsgo;

/**
 * Tracks wheel turns and touchpad scrolls for View.OnWheel on Android.
 *
 * Mouse wheel turns report GestureChanged directly at three lines of 33 points
 * (99 points) a notch. A touchpad's gesture is framed as GESTURE_BEGAN ->
 * GESTURE_CHANGED -> GESTURE_ENDED, whose release velocity (points per
 * second) lets the view glide on via Decay, as on iOS and Linux. Android's
 * own touchpad driver sends a two-finger swipe as a touch (swipe, lift).
 * Touchpad scrolls sent as ACTION_SCROLL (SOURCE_TOUCHPAD) have no native
 * begin/end action, so scroll ends one after a pause and measures the
 * velocity over the last WINDOW_MS itself.
 */
final class WheelScroll {
    /** Milliseconds without touchpad scroll events before the fingers are taken as lifted. */
    static final long IDLE_MS = 80;
    /** Sliding window over which touchpad release velocity is measured, in milliseconds. */
    static final long WINDOW_MS = 100;
    /** Content distance moved by one discrete wheel notch, in points (3 lines of 33pt). */
    static final float NOTCH = 99f;
    /** Minimum speed (points per second) to glide after lifting; slower lifts settle at rest. */
    static final float MIN_VELOCITY = 10f;

    /** WheelSource values matching driver.WheelSource. */
    static final int SOURCE_ANY = 0;
    static final int SOURCE_NOTCHES = 1;
    static final int SOURCE_TOUCHPAD = 2;

    private static final int SAMPLES = 16;

    interface Sink {
        void emit(int nodeId, int phase, float x, float y, float pageX, float pageY,
                float dx, float dy, float vx, float vy, boolean touchpad, int mods);
    }

    private final Sink sink;
    private int activeNode;
    private int declinedNode;
    private long declinedTimeMs;
    private float lastX, lastY, lastPageX, lastPageY;
    private int lastMods;
    private float totalX, totalY;
    private final long[] times = new long[SAMPLES];
    private final float[] xs = new float[SAMPLES];
    private final float[] ys = new float[SAMPLES];
    private int count, head;

    WheelScroll(Sink sink) {
        this.sink = sink;
    }

    /** Returns the node currently latched to a touchpad gesture, or 0 if idle. */
    int activeNode() {
        return activeNode;
    }

    /**
     * Processes one ACTION_SCROLL event over nodeId at timeMs and reports whether
     * the node took it. A node whose WheelActivation does not match the scroll's
     * source or horizontal ratio leaves it to the views and scroll views around it.
     */
    boolean scroll(int nodeId, boolean touchpad, int wheelSource, float minHorizontalRatio,
            float hscroll, float vscroll, float x, float y, float pageX, float pageY, int mods, long timeMs) {
        if (touchpad ? wheelSource == SOURCE_NOTCHES : wheelSource == SOURCE_TOUCHPAD) {
            return false;
        }
        if (!touchpad) {
            float dx = -hscroll * NOTCH, dy = vscroll * NOTCH;
            if (!matchesRatio(minHorizontalRatio, dx, dy)) {
                return false;
            }
            if (activeNode != 0) end(false);
            declinedNode = 0;
            // Positive axes show what is above or right, as a wheel turned away or tilted right does.
            sink.emit(nodeId, Protocol.GESTURE_CHANGED, x, y, pageX, pageY, dx, dy, 0, 0, false, mods);
            return true;
        }
        float dx = -hscroll, dy = vscroll;
        if (activeNode != nodeId && declinedNode == nodeId) {
            if (timeMs >= declinedTimeMs && timeMs - declinedTimeMs <= IDLE_MS) {
                declinedTimeMs = timeMs;
                return false;
            }
            declinedNode = 0;
        }
        if (activeNode != 0 && activeNode != nodeId) {
            end(true);
        }
        if (activeNode == 0 && minHorizontalRatio > 0f) {
            if (dx == 0f && dy == 0f) {
                return false;
            }
            if (!matchesRatio(minHorizontalRatio, dx, dy)) {
                declinedNode = nodeId;
                declinedTimeMs = timeMs;
                return false;
            }
        }
        move(nodeId, dx, dy, x, y, pageX, pageY, mods);
        addSample(timeMs, totalX, totalY);
        return true;
    }

    /** Whether a view with this WheelActivation takes a two-finger swipe that begins by moving the content (dx, dy). */
    static boolean takesSwipe(int wheelSource, float minHorizontalRatio, float dx, float dy) {
        return wheelSource != SOURCE_NOTCHES && matchesRatio(minHorizontalRatio, dx, dy);
    }

    /** Moves nodeId's content by (dx, dy) points with a two-finger swipe, until lift. */
    void swipe(int nodeId, float dx, float dy, float x, float y, float pageX, float pageY, int mods) {
        if (dx == 0 && dy == 0) return;
        if (activeNode != 0 && activeNode != nodeId) end(true);
        move(nodeId, dx, dy, x, y, pageX, pageY, mods);
    }

    /** Ends a two-finger swipe whose fingers moved the content at (vx, vy) points per second as they lifted. */
    void lift(float vx, float vy) {
        if (activeNode == 0) return;
        if (Math.hypot(vx, vy) < MIN_VELOCITY) vx = vy = 0;
        ended(vx, vy);
    }

    private void move(int nodeId, float dx, float dy, float x, float y, float pageX, float pageY, int mods) {
        boolean began = activeNode == 0;
        if (began) {
            activeNode = nodeId;
            totalX = 0;
            totalY = 0;
            count = 0;
            head = 0;
        }
        totalX += dx;
        totalY += dy;
        lastX = x;
        lastY = y;
        lastPageX = pageX;
        lastPageY = pageY;
        lastMods = mods;
        sink.emit(nodeId, began ? Protocol.GESTURE_BEGAN : Protocol.GESTURE_CHANGED,
                x, y, pageX, pageY, dx, dy, 0, 0, true, mods);
    }

    private static boolean matchesRatio(float minHorizontalRatio, float dx, float dy) {
        if (!(minHorizontalRatio > 0f)) return true;
        float adx = Math.abs(dx), ady = Math.abs(dy);
        return adx > 0f && adx >= minHorizontalRatio * ady;
    }

    /** Ends an active touchpad gesture after the idle timeout, reporting its release velocity. */
    boolean end() {
        declinedNode = 0;
        return end(true);
    }

    private boolean end(boolean glide) {
        if (activeNode == 0) return false;
        float[] v = glide ? speed() : new float[] {0, 0};
        ended(v[0], v[1]);
        return true;
    }

    private void ended(float vx, float vy) {
        int node = activeNode;
        activeNode = 0;
        count = 0;
        head = 0;
        sink.emit(node, Protocol.GESTURE_ENDED, lastX, lastY, lastPageX, lastPageY,
                0, 0, vx, vy, true, lastMods);
    }

    /** Drops any active touchpad gesture for nodeId (or all if nodeId == 0) without emitting. */
    void cancel(int nodeId) {
        if (declinedNode != 0 && (nodeId == 0 || declinedNode == nodeId)) {
            declinedNode = 0;
        }
        if (activeNode != 0 && (nodeId == 0 || activeNode == nodeId)) {
            activeNode = 0;
            count = 0;
            head = 0;
        }
    }

    private void addSample(long timeMs, float x, float y) {
        times[head] = timeMs;
        xs[head] = x;
        ys[head] = y;
        head = (head + 1) % SAMPLES;
        if (count < SAMPLES) count++;
    }

    /** Release velocity in points per second over the last WINDOW_MS, or (0, 0) when paused/slow. */
    private float[] speed() {
        if (count < 2) return new float[] {0, 0};
        int newestIdx = (head + SAMPLES - 1) % SAMPLES;
        long newestTime = times[newestIdx];
        int oldestIdx = newestIdx;
        for (int i = 1; i < count; i++) {
            int idx = (head + SAMPLES - 1 - i) % SAMPLES;
            if (newestTime - times[idx] > WINDOW_MS) break;
            oldestIdx = idx;
        }
        long dt = newestTime - times[oldestIdx];
        if (dt < 1) return new float[] {0, 0};
        float vx = (xs[newestIdx] - xs[oldestIdx]) * 1000f / dt;
        float vy = (ys[newestIdx] - ys[oldestIdx]) * 1000f / dt;
        if (Math.hypot(vx, vy) < MIN_VELOCITY) return new float[] {0, 0};
        return new float[] {vx, vy};
    }
}
