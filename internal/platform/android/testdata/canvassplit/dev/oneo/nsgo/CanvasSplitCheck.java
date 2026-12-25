package dev.oneo.nsgo;

import java.io.BufferedInputStream;
import java.io.BufferedOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;

/**
 * Host JVM test covering {@link CanvasSplit} analysis over Go-encoded
 * {@code writeDrawing} payloads and {@link CanvasSplit.PathKey} equality.
 */
public final class CanvasSplitCheck {
    public static void main(String[] args) throws IOException {
        DataInputStream in = new DataInputStream(new BufferedInputStream(System.in));
        try (DataOutputStream out = new DataOutputStream(new BufferedOutputStream(System.out))) {
            int cases = in.readInt();
            for (int c = 0; c < cases; c++) {
                byte[] ops = new byte[in.readInt()];
                in.readFully(ops);
                int[] offsets = new int[in.readInt()];
                for (int i = 0; i < offsets.length; i++) offsets[i] = in.readInt();
                CanvasSplit.Analysis a = CanvasSplit.analyze(ops, offsets);
                out.writeBoolean(a.needsLayer);
                out.writeBoolean(a.prefixLayered);
                out.writeBoolean(a.hasShadow);
                out.writeBoolean(a.shadowsFromMasks);
                out.writeInt(a.split);
                out.writeBoolean(a.allowsSplit(200, 100));
                out.writeBoolean(a.allowsSplit(2048, 2048));
            }
            if (in.read() != -1) throw new IOException("unread canvas split input");
        }
        checkPathKey();
    }

    private static void checkPathKey() {
        CanvasSplit.PathKey a = new CanvasSplit.PathKey();
        CanvasSplit.PathKey b = new CanvasSplit.PathKey();
        a.add(CanvasShadows.MOVE);
        a.add(new float[] {10f, 20f}, 2);
        a.add(CanvasShadows.LINE);
        a.add(new float[] {30f, 40f}, 2);
        b.set(a);
        if (!a.sameAs(b)) throw new AssertionError("copied PathKey must match");
        b.values[1] = -0.0f;
        a.values[1] = 0.0f;
        if (a.sameAs(b)) throw new AssertionError("PathKey compares raw float bits");
        b.reset();
        if (a.sameAs(b)) throw new AssertionError("reset PathKey must differ");
    }
}
