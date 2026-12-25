package dev.oneo.nsgo;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;

/** Reads the Go runtime's wire format and samples its cycles through Keyframes. */
public final class KeyframesCheck {
    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(new BufferedInputStream(System.in));
        try (DataOutputStream out = new DataOutputStream(new BufferedOutputStream(System.out))) {
            int cases = in.readInt();
            for (int i = 0; i < cases; i++) {
                Keyframes frames = Keyframes.read(in);
                out.writeLong(frames.duration);
                out.writeLong(frames.delay);
                out.writeInt(frames.iterations);
                out.writeInt(frames.fill);
                out.writeInt(frames.steps.length);
                out.writeFloat(frames.frameRate);
                for (float[] step : frames.steps) {
                    for (float field : step) out.writeFloat(field);
                }
                int width = in.readInt();
                int height = in.readInt();
                Look base = new Look();
                base.opacity = in.readFloat();
                base.scaleX = in.readFloat();
                base.scaleY = in.readFloat();
                base.rotation = in.readFloat();
                base.translateX = in.readFloat();
                base.translateY = in.readFloat();
                int samples = in.readInt();
                for (int j = 0; j < samples; j++) {
                    write(out, frames.apply(base, frames.shown(true, true, in.readFloat()), width, height));
                }
                // The look during the delay, before the animator runs, and after it ended.
                write(out, sample(frames, base, true, width, height));
                write(out, sample(frames, base, false, width, height));
            }
            if (in.read() != -1) throw new IOException("unread keyframe fixture data");
            checkPacing();
        }
    }

    private static void checkPacing() {
        Keyframes uncapped = new Keyframes();
        long[] last = {Long.MIN_VALUE};
        if (!uncapped.shouldUpdate(100, 0.1f, last) || !uncapped.shouldUpdate(100, 0.2f, last)) {
            throw new AssertionError("uncapped keyframes must update every frame");
        }

        // 30 Hz on a 60 Hz display: 30 frames over 1 second, even at 10 days uptime (double precision).
        Keyframes hz30 = new Keyframes();
        hz30.frameRate = 30f;
        long baseMs = 864_000_000L; // 10 days in ms: float multiplication would lose ~4 periods of precision
        long[] last30 = {Long.MIN_VALUE};
        int count30 = 0;
        for (int f = 0; f < 60; f++) {
            long t = baseMs + Math.round(f * 1000.0 / 60.0);
            if (hz30.shouldUpdate(t, 0.5f, last30)) count30++;
        }
        if (count30 < 29 || count30 > 31) {
            throw new AssertionError("30 Hz over 1s at 60 Hz updated " + count30 + " times, want ~30");
        }

        // 45 Hz on a 60 Hz display keeps its average cadence (~45 frames/s).
        Keyframes hz45 = new Keyframes();
        hz45.frameRate = 45f;
        long[] last45 = {Long.MIN_VALUE};
        int count45 = 0;
        for (int f = 0; f < 60; f++) {
            long t = baseMs + Math.round(f * 1000.0 / 60.0);
            if (hz45.shouldUpdate(t, 0.5f, last45)) count45++;
        }
        if (count45 < 44 || count45 > 46) {
            throw new AssertionError("45 Hz over 1s at 60 Hz updated " + count45 + " times, want ~45");
        }

        // The final frame of a finite animation (fraction >= 1) always shows even within the same period.
        long[] lastEnd = {Long.MIN_VALUE};
        if (!hz30.shouldUpdate(1000L, 0.9f, lastEnd)) throw new AssertionError("first frame should show");
        if (hz30.shouldUpdate(1005L, 0.95f, lastEnd)) throw new AssertionError("mid-period frame should skip");
        if (!hz30.shouldUpdate(1005L, 1.0f, lastEnd)) throw new AssertionError("final frame at fraction 1 must show");
    }

    /** The look an animator that started, and has not ended, or has, shows as NsgoView.paint applies it. */
    private static Look sample(Keyframes frames, Look base, boolean started, int width, int height) {
        float x = frames.shown(started, false, 0.5f);
        return x >= 0 ? frames.apply(base, x, width, height) : base;
    }

    private static void write(DataOutputStream out, Look look) throws IOException {
        out.writeFloat(look.opacity);
        out.writeFloat(look.scaleX);
        out.writeFloat(look.scaleY);
        out.writeFloat(look.rotation);
        out.writeFloat(look.translateX);
        out.writeFloat(look.translateY);
    }

    public static float interpolate(float x1, float y1, float x2, float y2, float x) {
        return (float) Animator.bezier(x1, y1, x2, y2, x);
    }
}
