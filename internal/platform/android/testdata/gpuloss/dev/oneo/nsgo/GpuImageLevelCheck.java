package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.opengl.EGL14;
import android.opengl.GLES30;
import android.opengl.GLES31;
import android.os.Handler;
import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.util.ArrayList;
import java.util.List;

/** Verifies which OpenGL drivers GpuView takes to bind the mip level a storage binding names, and that a view on one that does not says so while still reading the bind group entries that carry one. */
public final class GpuImageLevelCheck {
    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }

    /** Checks bindsImageLevels on a driver of version, which has the fault or not, and whether it was asked to write. */
    private static void driver(String version, boolean fault, boolean want, boolean probed) {
        GLES31.keepsFirstLevel = fault;
        int before = GLES31.dispatchCount;
        boolean got = GpuView.bindsImageLevels(version);
        check(got == want, version + ", fault=" + fault + ": bindsImageLevels = " + got);
        check((GLES31.dispatchCount != before) == probed, version + ": dispatches = " + (GLES31.dispatchCount - before) + ", probed=" + probed);
    }

    /** The second feature byte of a ready event. */
    private static int readyFeatures(byte[] payload) throws Exception {
        DataInputStream in = new DataInputStream(new ByteArrayInputStream(payload));
        in.skipBytes(8);
        check(in.readUnsignedByte() == GpuView.EVENT_DEVICE_READY, "the first event is not a ready event");
        in.skipBytes(12 + 1 + 4 + 8 + 8 + 16 + 1 + 4);
        Protocol.readString(in); // vendor
        Protocol.readString(in); // renderer
        return in.readUnsignedByte();
    }

    public static void main(String[] args) throws Exception {
        String android14 = "OpenGL ES 3.1.0 (ANGLE 2.1.1 git hash: 35552d8fca88)";
        driver(android14, true, false, true);
        // Android's builds of a fixed ANGLE carry the same number.
        driver("OpenGL ES 3.2.0 (ANGLE 2.1.1 git hash: 57524dc99ea5)", false, true, true);
        driver("OpenGL ES 3.2.0 (ANGLE 2.1 git hash: unknown hash)", true, false, true);
        driver(null, true, false, true);
        for (String version : new String[] {
                "OpenGL ES 3.2 V@0676.42 (GIT@b7ef6a8f5f, I2f3d1b1a2c) (Date:03/15/23)",
                "OpenGL ES 3.2 v1.r38p1-01eac0.c1a71ccca2acf211eb87c5db5322f569",
                "OpenGL ES 3.2 Mesa 25.2.8"}) {
            driver(version, false, true, false);
        }

        // Two views on Android 14's ANGLE: one probe, storage textures without their other levels and layers.
        GLES31.keepsFirstLevel = true;
        GLES30.version = android14;
        int before = GLES31.dispatchCount;
        Context ctx = new Context();
        List<byte[]> events = new ArrayList<>();
        GpuView[] views = new GpuView[2];
        for (int i = 0; i < 2; i++) {
            views[i] = new GpuView(ctx, 1, 201 + i, events::add, done -> {});
            views[i].onSurfaceTextureAvailable(new SurfaceTexture(), 64, 64);
        }
        Handler.drain();
        check(GLES31.dispatchCount == before + 2, "two views made " + (GLES31.dispatchCount - before) + " dispatches, want one probe of 2");
        check(events.size() == 2, "events = " + events.size());
        for (byte[] e : events) check((readyFeatures(e) & 6) == 2, "ready features = " + readyFeatures(e) + ", want storage textures (2) without subresources (4)");

        // The peer negotiated the entries' level and layer all the same, so the batch carries them.
        int swaps = EGL14.swapSuccessCount;
        GpuView.dispatch(1, 201, GpuContextLossCheck.encodeBindGroupFrame(1, 201, 1, true), true);
        Handler.drain();
        check(events.size() == 2 && EGL14.swapSuccessCount == swaps + 1, "bind group frame: " + events.size() + " events, " + (EGL14.swapSuccessCount - swaps) + " swaps");
        for (GpuView v : views) v.destroy();
        Handler.drain();
    }
}
