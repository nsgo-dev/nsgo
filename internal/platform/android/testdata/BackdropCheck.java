package dev.oneo.nsgo;

import java.io.DataInputStream;
import java.io.FileInputStream;

/** Run by backdrop_test.go: decodes Go-written backdrop filters with BackdropMath and prints them, floats as their bits, with the padded blur bounds of each case that follows, for Go to compare against internal/driver. */
public final class BackdropCheck {
    public static void main(String[] args) throws Exception {
        try (DataInputStream in = new DataInputStream(new FileInputStream(args[0]))) {
            for (int i = 0, count = in.readInt(); i < count; i++) {
                float density = in.readFloat();
                BackdropMath.Spec spec = BackdropMath.read(in, density, 33);
                StringBuilder sb = new StringBuilder("spec ").append(spec.active()).append(' ')
                        .append(Integer.toHexString(Float.floatToIntBits(spec.blur))).append(' ').append(spec.colorMatrix != null);
                if (spec.colorMatrix != null) {
                    for (float v : BackdropMath.colorMatrix255(spec.colorMatrix)) sb.append(' ').append(Integer.toHexString(Float.floatToIntBits(v)));
                }
                System.out.println(sb);
            }
            for (int api = 32; api <= 33; api++) {
                BackdropMath.Spec regular = BackdropMath.read(in, 2, api);
                BackdropMath.Spec clear = BackdropMath.read(in, 2, api);
                BackdropMath.Spec none = BackdropMath.read(in, 2, api);
                if (api == 32) {
                    if (regular.blur != 16 || regular.colorMatrix == null || regular.interactive || regular.glass != 0 || clear.active()) throw new AssertionError("lost Android 12 fallback");
                } else {
                    if (regular.glass != 1 || !regular.interactive || regular.colorMatrix != null || regular.blur != 24) throw new AssertionError("regular glass");
                    if (clear.glass != 2 || clear.interactive || !clear.active() || clear.blur >= regular.blur || regular.sameAs(clear)) throw new AssertionError("clear glass");
                }
                if (none.active() || none.interactive || none.glass != 0) throw new AssertionError("removed glass");
            }
            for (int i = 0, count = in.readInt(); i < count; i++) {
                float[] f = new float[9];
                for (int k = 0; k < 9; k++) f[k] = in.readFloat();
                int[] r = BackdropMath.paddedBounds(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8]);
                System.out.println(r == null ? "pad null" : "pad " + r[0] + " " + r[1] + " " + r[2] + " " + r[3]);
            }
            for (int i = 0, count = in.readInt(); i < count; i++) {
                System.out.println("down " + BackdropMath.downsample(in.readFloat()));
            }
            if (in.available() != 0) throw new IllegalStateException(in.available() + " bytes left");
        }
    }
}
