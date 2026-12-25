package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.opengl.GLES30;
import android.os.Handler;
import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.util.ArrayList;
import java.util.List;

/**
 * Verifies that GpuView answers a frame's done token only once the fence sync placed after the frame has signaled, in order, and at once for a frame that does not run, so Go's gpu.FrameFence waits for the GPU (#6017).
 */
public final class GpuFrameDoneCheck {
    private static byte[] encodeFrame(int surfaceId, int viewId, int gen, boolean present, long token) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(40);
        DataOutputStream out = new DataOutputStream(bytes);
        out.writeInt(surfaceId);
        out.writeInt(viewId);
        out.writeInt(gen);
        out.writeByte((present ? 1 : 0) | (token != 0 ? 2 : 0));
        if (token != 0) out.writeLong(token);
        out.writeInt(0); // opCount
        out.writeInt(0); // copyCount
        out.writeInt(0); // passCount
        return bytes.toByteArray();
    }

    private static void check(boolean cond, String msg) {
        if (!cond) {
            throw new AssertionError(msg);
        }
    }

    public static void main(String[] args) throws Exception {
        Context ctx = new Context();
        List<Long> done = new ArrayList<>();
        GpuView.Reporter frameDone = payload -> {
            check(payload.length == 8, "GPU_FRAME_DONE payload is " + payload.length + " bytes, want 8");
            done.add(ByteBuffer.wrap(payload).getLong());
        };
        GpuView view = new GpuView(ctx, 1, 201, payload -> {}, frameDone);
        SurfaceTexture st = new SurfaceTexture();
        view.onSurfaceTextureAvailable(st, 64, 64);
        Handler.drain();

        // The token rides after the flags; a frame without one has none.
        check(Protocol.gpuDoneToken(encodeFrame(1, 201, 1, true, 0x0102030405060708L)) == 0x0102030405060708L, "gpuDoneToken misread");
        check(Protocol.gpuDoneToken(encodeFrame(1, 201, 1, true, 0)) == 0, "gpuDoneToken of a frame without one");

        // A frame the GL thread ran is not done until the GPU passes its fence.
        check(GpuView.dispatch(1, 201, encodeFrame(1, 201, 1, true, 1), true), "dispatch frame 1");
        check(GpuView.dispatch(1, 201, encodeFrame(1, 201, 1, false, 2), true), "dispatch frame 2");
        Handler.drain();
        check(done.isEmpty(), "frames reported done before their fences signaled: " + done);
        check(GLES30.liveSyncs() == 2, "live fence syncs = " + GLES30.liveSyncs() + ", want 2");
        check(Handler.delayedCount() == 1, "fence polls posted = " + Handler.delayedCount() + ", want 1");

        // The GPU finishes the first frame: only it is done, and polling goes on for the second.
        GLES30.signalFences(1);
        Handler.runDelayed();
        check(done.equals(List.of(1L)), "done after one fence = " + done + ", want [1]");
        check(GLES30.liveSyncs() == 1, "live fence syncs after one = " + GLES30.liveSyncs() + ", want 1");
        check(Handler.delayedCount() == 1, "fence polling stopped with a frame in flight");

        GLES30.signalFences(1);
        Handler.runDelayed();
        check(done.equals(List.of(1L, 2L)), "done after both fences = " + done + ", want [1, 2]");
        check(GLES30.liveSyncs() == 0, "fence syncs leaked: " + GLES30.liveSyncs());
        check(Handler.delayedCount() == 0, "fence polling went on with no frame in flight");

        // A frame of another generation never runs, so it is done at once; one without a token reports nothing.
        done.clear();
        check(GpuView.dispatch(1, 201, encodeFrame(1, 201, 9, true, 3), true), "dispatch stale frame");
        check(GpuView.dispatch(1, 201, encodeFrame(1, 201, 1, true, 0), true), "dispatch untracked frame");
        Handler.drain();
        check(done.equals(List.of(3L)), "done for a stale and an untracked frame = " + done + ", want [3]");
        check(GLES30.liveSyncs() == 0, "a stale or untracked frame was fenced: " + GLES30.liveSyncs());

        // Frames in flight when the surface goes are done with it.
        done.clear();
        check(GpuView.dispatch(1, 201, encodeFrame(1, 201, 1, true, 4), true), "dispatch frame 4");
        Handler.drain();
        check(done.isEmpty(), "frame 4 done before its fence");
        view.onSurfaceTextureDestroyed(st);
        Handler.drain();
        check(done.equals(List.of(4L)), "done after the surface went = " + done + ", want [4]");
        Handler.runDelayed();
        check(done.equals(List.of(4L)), "frame reported twice: " + done);

        // A frame for an unmounted view, or one no view takes, is done at once.
        done.clear();
        view.destroy();
        Handler.drain();
        check(!GpuView.dispatch(1, 201, encodeFrame(1, 201, 1, true, 5), true), "dispatch reached a destroyed view");
        GpuView.dropped(encodeFrame(1, 201, 1, true, 5), frameDone);
        check(done.equals(List.of(5L)), "done for a dropped frame = " + done + ", want [5]");
        System.out.println("GpuFrameDoneCheck OK");
    }
}
