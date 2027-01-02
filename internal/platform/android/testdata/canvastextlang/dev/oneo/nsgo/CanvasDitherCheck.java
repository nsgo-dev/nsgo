package dev.oneo.nsgo;

import android.graphics.Bitmap;
import android.graphics.BitmapShader;
import android.graphics.Canvas;
import android.graphics.LinearGradient;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.nio.ByteBuffer;

/**
 * Host JVM verifier for {@link CanvasDither}, {@link CanvasNode}, {@link CanvasSplit}
 * and {@link CanvasDamage} under {@code Drawing.SetDither(true)} (#5737).
 */
public final class CanvasDitherCheck {
    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        DataOutputStream out = new DataOutputStream(System.out);

        // 1. Verify Bayer 8x8 pattern ranks.
        boolean[] seen = new boolean[64];
        for (int y = 0; y < 8; y++) {
            for (int x = 0; x < 8; x++) {
                int r = CanvasDither.rank(x, y);
                if (r < 0 || r >= 64 || seen[r]) {
                    throw new AssertionError("duplicate or invalid rank at " + x + "," + y + ": " + r);
                }
                seen[r] = true;
                if (CanvasDither.rank(x + 8, y + 24) != r) {
                    throw new AssertionError("pattern does not repeat at " + x + "," + y);
                }
            }
        }

        // 2. Shadow parity cases: read mask + params, return RGBA bytes + rect.
        int shadowCount = in.readInt();
        CanvasDither.Scratch scratch = new CanvasDither.Scratch();
        for (int i = 0; i < shadowCount; i++) {
            int maskX = in.readInt(), maskY = in.readInt(), maskW = in.readInt(), maskH = in.readInt();
            byte[] mask = new byte[maskW * maskH];
            in.readFully(mask);
            double sigma = in.readDouble();
            int argb = in.readInt();
            int cL = in.readInt(), cT = in.readInt(), cR = in.readInt(), cB = in.readInt();
            CanvasDither.ShadowResult res = CanvasDither.shadow(
                    mask, maskW, maskH, maskX, maskY, sigma, argb, cL, cT, cR, cB, scratch);
            if (res == null) {
                out.writeInt(0);
            } else {
                out.writeInt(1);
                out.writeInt(res.x);
                out.writeInt(res.y);
                out.writeInt(res.width);
                out.writeInt(res.height);
                out.write(res.rgba);
            }
        }

        // 3. Gradient parity cases: read gradient params, return RGBA bytes.
        int gradCount = in.readInt();
        for (int i = 0; i < gradCount; i++) {
            int kind = in.readInt();
            float x1 = in.readFloat(), y1 = in.readFloat(), r1 = in.readFloat();
            float x2 = in.readFloat(), y2 = in.readFloat(), r2 = in.readFloat();
            float angle = in.readFloat();
            float[] own = new float[6];
            for (int k = 0; k < 6; k++) own[k] = in.readFloat();
            int spread = in.readInt();
            int stopCount = in.readInt();
            float[] offs = new float[stopCount];
            int[] cols = new int[stopCount];
            for (int k = 0; k < stopCount; k++) {
                offs[k] = in.readFloat();
                cols[k] = in.readInt();
            }
            double[] pxToUser = new double[6];
            for (int k = 0; k < 6; k++) pxToUser[k] = in.readDouble();
            double alpha = in.readDouble();
            int minX = in.readInt(), minY = in.readInt(), w = in.readInt(), h = in.readInt();
            CanvasDither.Gradient g = CanvasDither.Gradient.create(
                    kind, x1, y1, r1, x2, y2, r2, angle, own, spread, offs, cols, pxToUser, alpha);
            if (g == null) {
                out.writeInt(0);
            } else {
                byte[] rgba = new byte[w * h * 4];
                g.draw(rgba, minX, minY, w, h);
                out.writeInt(rgba.length);
                out.write(rgba);
            }
        }

        // 4. CanvasNode.Player playback checks: opaque gradient, translucent gradient,
        //    dithered fill shadow, dithered stroke shadow, Save/Restore of dither.
        int opsLen = in.readInt();
        byte[] ops = new byte[opsLen];
        in.readFully(ops);
        Bitmap target = Bitmap.createBitmap(200, 120, Bitmap.Config.ARGB_8888);
        Canvas canvas = new Canvas(target);
        CanvasNode.Player player = new CanvasNode.Player(new CanvasShadows());
        player.setHasShadow(true);
        player.play(canvas, 200f, 120f, 1f, 1f, null, null, ByteBuffer.wrap(ops));
        out.writeInt(canvas.draws.size());
        for (Canvas.RecordedDraw d : canvas.draws) {
            String shaderKind = d.shader == null ? "none"
                    : d.shader instanceof BitmapShader ? "bitmap"
                    : d.shader instanceof LinearGradient ? "linear"
                    : d.shader.getClass().getSimpleName();
            String summary = d.kind + ":" + (d.dithered ? "d1" : "d0") + ":"
                    + (d.shadowed ? "s1" : "s0") + ":" + shaderKind;
            byte[] sb = summary.getBytes("UTF-8");
            out.writeInt(sb.length);
            out.write(sb);
        }

        // 5. CanvasSplit + CanvasDamage with DRAW_DITHER ops.
        int splitOpsLen = in.readInt();
        byte[] splitOpsBefore = new byte[splitOpsLen];
        in.readFully(splitOpsBefore);
        byte[] splitOpsAfter = new byte[splitOpsLen];
        in.readFully(splitOpsAfter);
        int animOffset = in.readInt();
        CanvasSplit.Analysis analysis = CanvasSplit.analyze(splitOpsBefore, new int[] {animOffset});
        out.writeInt(analysis.split);
        CanvasDamage.Result dmg = CanvasDamage.scan(splitOpsBefore, splitOpsAfter);
        out.writeBoolean(dmg.bounded);
        out.writeBoolean(dmg.empty);
        out.writeDouble(dmg.x0);
        out.writeDouble(dmg.y0);
        out.writeDouble(dmg.x1);
        out.writeDouble(dmg.y1);

        // Verify playPrefix -> playSuffix preserves State.dither across split boundary.
        CanvasNode.Player splitPlayer = new CanvasNode.Player(new CanvasShadows());
        Canvas prefixCanvas = new Canvas(Bitmap.createBitmap(200, 120, Bitmap.Config.ARGB_8888));
        splitPlayer.playPrefix(prefixCanvas, 200f, 120f, 1f, 1f, null, null,
                ByteBuffer.wrap(splitOpsBefore, 0, analysis.split));
        Canvas suffixCanvas = new Canvas(Bitmap.createBitmap(200, 120, Bitmap.Config.ARGB_8888));
        ByteBuffer tail = ByteBuffer.wrap(splitOpsBefore);
        tail.position(analysis.split);
        splitPlayer.playSuffix(suffixCanvas, 200f, 120f, 1f, 1f, null, null, tail);
        boolean suffixDithered = !suffixCanvas.draws.isEmpty() && suffixCanvas.draws.get(0).dithered;
        out.writeBoolean(suffixDithered);

        out.flush();
    }
}
