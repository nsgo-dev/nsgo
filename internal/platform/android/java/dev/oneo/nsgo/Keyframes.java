package dev.oneo.nsgo;

import android.view.animation.PathInterpolator;
import java.io.DataInputStream;
import java.io.IOException;
import java.util.Arrays;

/**
 * A keyframe animation's steps, as driver.KeyframeAnimation.Cycle gives
 * them: android.go sends each step's place in the cycle, the opacity,
 * scale, turn and shift (in widths and heights) it shows, and the easing
 * to the next.
 */
final class Keyframes {
    /** driver.KeyframeFill's values. */
    static final int FILL_NONE = 0, FILL_FORWARDS = 1, FILL_BACKWARDS = 2, FILL_BOTH = 3;

    long duration, delay;
    int iterations;
    /** Maximum update rate in Hz (KeyframeAnimation.FrameRate); 0 runs at the display's rate. */
    float frameRate;
    /** What the view shows during the delay and after the last iteration, as driver.KeyframeFill. */
    int fill;
    /** Each step: offset, opacity, scale, rotate, translateX, translateY, then its easing's x1, y1, x2, y2. */
    float[][] steps = new float[0][];
    private PathInterpolator[] easings = new PathInterpolator[0];

    static Keyframes read(DataInputStream in) throws IOException {
        return read(in, true, true);
    }

    static Keyframes read(DataInputStream in, boolean readFrameRate, boolean readFill) throws IOException {
        Keyframes k = new Keyframes();
        k.duration = in.readInt() & 0xffffffffL;
        k.delay = in.readInt() & 0xffffffffL;
        k.iterations = in.readInt();
        k.steps = new float[in.readUnsignedByte()][10];
        k.easings = new PathInterpolator[k.steps.length];
        for (int i = 0; i < k.steps.length; i++) {
            for (int j = 0; j < 10; j++) k.steps[i][j] = in.readFloat();
            float[] s = k.steps[i];
            boolean linear = s[6] == 0 && s[7] == 0 && s[8] == 0 && s[9] == 0;
            k.easings[i] = linear ? null : new PathInterpolator(s[6], s[7], s[8], s[9]);
        }
        k.frameRate = readFrameRate ? in.readFloat() : 0f;
        k.fill = readFill ? in.readUnsignedByte() : FILL_NONE;
        return k;
    }

    /**
     * Period index of animation clock time nowMs (milliseconds) at rate hz, counted from 0
     * in double precision so rates not dividing the display refresh keep their average cadence
     * and large uptime values do not lose precision in float multiplication.
     */
    static long period(long nowMs, float hz) {
        return (long) Math.floor(nowMs * (double) hz / 1000.0);
    }

    /**
     * Whether a ValueAnimator tick at nowMs and animated fraction should update the view.
     * Leaves the view untouched between periods so nothing invalidates and no frame draws;
     * the final frame (fraction >= 1) always shows.
     */
    boolean shouldUpdate(long nowMs, float fraction, long[] lastPeriod) {
        if (!(frameRate > 0f) || Float.isInfinite(frameRate)) return true;
        long p = period(nowMs, frameRate);
        if (p == lastPeriod[0] && fraction < 1f) return false;
        lastPeriod[0] = p;
        return true;
    }

    /** A translated or resized view can return under its own motion. Only suspend it when the containing viewport is also hidden. */
    boolean movesBounds() {
        for (float[] step : steps) {
            if (step[2] != 1f || step[3] != 0f || step[4] != 0f || step[5] != 0f) return true;
        }
        return false;
    }

    /** Whether the steps move the opacity. */
    boolean fades() {
        for (float[] step : steps) {
            if (step[1] != steps[0][1]) return true;
        }
        return false;
    }

    /** The fraction of a cycle the view shows while an animator with value, started and running runs the steps, or -1 for its own look: started but not running is the delay, where a backwards fill shows the first step, and neither is the end, where a forwards fill keeps the last. */
    float shown(boolean started, boolean running, float value) {
        if (running) return value;
        if (started) return fill == FILL_BACKWARDS || fill == FILL_BOTH ? 0 : -1;
        return fill == FILL_FORWARDS || fill == FILL_BOTH ? 1 : -1;
    }

    /** The look l shows at fraction x of a cycle on a view width by height pixels, over its own. */
    Look apply(Look l, float x, int width, int height) {
        for (int i = 1; i < steps.length; i++) {
            float[] a = steps[i - 1], b = steps[i];
            if (x > b[0] && i < steps.length - 1) continue;
            float f = b[0] > a[0] ? Math.max(0, Math.min(1, (x - a[0]) / (b[0] - a[0]))) : 1;
            if (easings[i - 1] != null) f = easings[i - 1].getInterpolation(f);
            Look out = l.copy();
            out.opacity *= a[1] + (b[1] - a[1]) * f;
            float scale = a[2] + (b[2] - a[2]) * f;
            out.scaleX *= scale;
            out.scaleY *= scale;
            out.rotation += a[3] + (b[3] - a[3]) * f;
            out.translateX += (a[4] + (b[4] - a[4]) * f) * width;
            out.translateY += (a[5] + (b[5] - a[5]) * f) * height;
            return out;
        }
        return l;
    }

    @Override
    public boolean equals(Object o) {
        if (!(o instanceof Keyframes)) return false;
        Keyframes k = (Keyframes) o;
        return duration == k.duration && delay == k.delay && iterations == k.iterations && fill == k.fill
                && Float.compare(frameRate, k.frameRate) == 0
                && Arrays.deepEquals(steps, k.steps);
    }

    @Override
    public int hashCode() {
        return 31 * Arrays.deepHashCode(steps) + Float.floatToIntBits(frameRate);
    }
}
