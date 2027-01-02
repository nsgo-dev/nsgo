package dev.oneo.nsgo;

import java.util.Arrays;

/**
 * Pure-Java ordered dithering for {@link CanvasNode} when {@code Drawing.SetDither(true)}
 * is set: a 16-bit three-pass box blur for soft shadows and per-pixel evaluation for
 * gradients that Skia leaves undithered, porting {@code internal/platform/canvasdither}.
 *
 * <p>The pattern is an 8×8 Bayer ordered matrix anchored at the canvas's own pixels
 * {@code (px, py)} rather than a shape's corner, so the same drawing produces identical
 * bytes every time and partial redraws ({@link CanvasDamage}) or split layers match a
 * full redraw seamlessly. Each channel rises by less than one level before truncating,
 * so exact levels stay exact, the average equals the exact color, and premultiplied RGB
 * channels never exceed alpha.
 *
 * <p>Outputs premultiplied RGBA bytes (Android {@code ARGB_8888} little-endian memory
 * layout) suitable for {@code Bitmap.copyPixelsFromBuffer}. Pure Java with no
 * {@code android.*} imports so host JVM tests verify parity directly.
 */
final class CanvasDither {
    /** Pattern period in pixels. */
    static final int SIDE = 8;
    /** Maximum pixels in one dithered shadow or gradient bitmap (matching Linux/Windows/Apple). */
    static final int MAX_PIXELS = 1 << 24;
    /** Maximum shadow sigma keeping 32-bit box sums exact (matching canvasdither.maxSigma). */
    static final double MAX_SIGMA = 2000.0;

    static final int SHADOW_LEVEL = 65535 * 255;
    private static final int MAX_POOLED_PIXELS = 4 << 20;

    private static final double[][] PATTERN = new double[SIDE][SIDE];
    private static final int[][] SHADOW_RISE = new int[SIDE][SIDE];

    static {
        for (int y = 0; y < SIDE; y++) {
            for (int x = 0; x < SIDE; x++) {
                double p = (rank(x, y) + 0.5) / (SIDE * SIDE);
                PATTERN[y][x] = p;
                SHADOW_RISE[y][x] = (int) (p * SHADOW_LEVEL);
            }
        }
    }

    private CanvasDither() {}

    /** Position of canvas pixel (x, y) in the 8×8 Bayer pattern, 0..63. */
    static int rank(int x, int y) {
        int v = x ^ y;
        return ((v & 1) << 5) | ((y & 1) << 4) | ((v & 2) << 2) | ((y & 2) << 1)
                | ((v & 4) >> 1) | ((y & 4) >> 2);
    }

    /** Reach of one of the three box blurs that approximate a Gaussian of deviation sigma. */
    static int radius(double sigma) {
        if (!(sigma >= 0.5)) return 0;
        return Math.max((int) Math.round((Math.sqrt(4.0 * sigma * sigma + 1.0) - 1.0) / 2.0), 1);
    }

    /** Total reach of the three-pass box blur in pixels. */
    static int reach(double sigma) {
        return 3 * radius(Math.min(sigma, MAX_SIGMA));
    }

    /** Reusable scratch buffers for UI-thread shadow blurs (avoids per-draw allocation). */
    static final class Scratch {
        int[] buf;
        int[] tmp;
        int[] sums;

        int[] buf(int wh) {
            if (buf == null || buf.length < wh) {
                buf = new int[wh];
            } else {
                Arrays.fill(buf, 0, wh, 0);
            }
            return buf;
        }

        int[] tmp(int wh) {
            if (tmp == null || tmp.length < wh) tmp = new int[wh];
            return tmp;
        }

        int[] sums(int w) {
            if (sums == null || sums.length < w) sums = new int[w];
            return sums;
        }

        void trim() {
            if (buf != null && buf.length > MAX_POOLED_PIXELS) buf = null;
            if (tmp != null && tmp.length > MAX_POOLED_PIXELS) tmp = null;
            if (sums != null && sums.length > (64 << 10)) sums = null;
        }
    }

    /** Premultiplied RGBA pixels of a dithered shadow and their position in canvas pixels. */
    static final class ShadowResult {
        final byte[] rgba;
        final int x, y, width, height;

        ShadowResult(byte[] rgba, int x, int y, int width, int height) {
            this.rgba = rgba;
            this.x = x;
            this.y = y;
            this.width = width;
            this.height = height;
        }
    }

    /**
     * Blurs the 8-bit coverage mask {@code maskAlpha} (covering canvas pixels
     * {@code [maskX, maskX + maskW) × [maskY, maskY + maskH)}) in 16 bits by three box
     * passes of deviation {@code sigma}, then colors and dithers it with {@code argb}
     * within {@code [clipLeft, clipRight) × [clipTop, clipBottom)}.
     *
     * <p>Returns null when nothing inked reaches the clip. The pixels produced for any
     * canvas coordinate do not depend on the clip rectangle.
     */
    static ShadowResult shadow(byte[] maskAlpha, int maskW, int maskH, int maskX, int maskY,
            double sigma, int argb, int clipLeft, int clipTop, int clipRight, int clipBottom,
            Scratch scratch) {
        if (maskAlpha == null || maskW <= 0 || maskH <= 0 || clipLeft >= clipRight || clipTop >= clipBottom) {
            return null;
        }
        int r = radius(Math.min(Math.max(sigma, 0.0), MAX_SIGMA));

        // Find tight inked bounds within the mask.
        int inkMinX = maskW, inkMinY = maskH, inkMaxX = 0, inkMaxY = 0;
        for (int y = 0; y < maskH; y++) {
            int rowOff = y * maskW;
            int x0 = 0;
            while (x0 < maskW && maskAlpha[rowOff + x0] == 0) x0++;
            if (x0 == maskW) continue;
            int x1 = maskW;
            while (x1 > x0 && maskAlpha[rowOff + x1 - 1] == 0) x1--;
            if (x0 < inkMinX) inkMinX = x0;
            if (x1 > inkMaxX) inkMaxX = x1;
            if (y < inkMinY) inkMinY = y;
            inkMaxY = y + 1;
        }
        if (inkMinX >= inkMaxX || inkMinY >= inkMaxY) return null;

        int absInkMinX = maskX + inkMinX;
        int absInkMinY = maskY + inkMinY;
        int absInkMaxX = maskX + inkMaxX;
        int absInkMaxY = maskY + inkMaxY;

        int reach = 3 * r;
        int atMinX = Math.max(absInkMinX - reach, clipLeft);
        int atMinY = Math.max(absInkMinY - reach, clipTop);
        int atMaxX = Math.min(absInkMaxX + reach, clipRight);
        int atMaxY = Math.min(absInkMaxY + reach, clipBottom);
        if (atMinX >= atMaxX || atMinY >= atMaxY) return null;

        // Blur within at depends on mask coverage 3r around at, clipped to ink ± 3r.
        int areaMinX = Math.max(atMinX - reach, absInkMinX - reach);
        int areaMinY = Math.max(atMinY - reach, absInkMinY - reach);
        int areaMaxX = Math.min(atMaxX + reach, absInkMaxX + reach);
        int areaMaxY = Math.min(atMaxY + reach, absInkMaxY + reach);
        int w = areaMaxX - areaMinX;
        int h = areaMaxY - areaMinY;
        if (w <= 0 || h <= 0 || (long) w * h > MAX_PIXELS) return null;

        Scratch sc = scratch != null ? scratch : new Scratch();
        int[] buf = sc.buf(w * h);

        int inMinX = Math.max(absInkMinX, areaMinX);
        int inMinY = Math.max(absInkMinY, areaMinY);
        int inMaxX = Math.min(absInkMaxX, areaMaxX);
        int inMaxY = Math.min(absInkMaxY, areaMaxY);
        for (int y = inMinY; y < inMaxY; y++) {
            int srcOff = (y - maskY) * maskW + (inMinX - maskX);
            int dstOff = (y - areaMinY) * w + (inMinX - areaMinX);
            int count = inMaxX - inMinX;
            for (int i = 0; i < count; i++) {
                buf[dstOff + i] = (maskAlpha[srcOff + i] & 0xff) * 257;
            }
        }

        long alphaCh = (argb >>> 24) & 0xffL;
        long red = ((argb >> 16) & 0xffL) * alphaCh;
        long green = ((argb >> 8) & 0xffL) * alphaCh;
        long blue = (argb & 0xffL) * alphaCh;
        long alpha = 255L * alphaCh;

        int atW = atMaxX - atMinX;
        int atH = atMaxY - atMinY;
        int dxOff = atMinX - areaMinX;
        int dyOff = atMinY - areaMinY;
        byte[] pix = new byte[4 * atW * atH];

        if (r > 0) {
            int[] tmp = sc.tmp(w * h);
            int[] sums = sc.sums(w);
            blurAndDither(buf, tmp, sums, w, h, r, pix, atW, atH, dxOff, dyOff, atMinX, atMinY,
                    red, green, blue, alpha);
        } else {
            ditherShadowRows(buf, w, pix, atW, atH, dxOff, dyOff, atMinX, atMinY,
                    red, green, blue, alpha);
        }
        if (scratch != null) sc.trim();
        return new ShadowResult(pix, atMinX, atMinY, atW, atH);
    }

    private static void ditherShadowRows(int[] buf, int w, byte[] pix, int atW, int atH,
            int dxOff, int dyOff, int minX, int minY, long red, long green, long blue, long alpha) {
        boolean isBlack = red == 0 && green == 0 && blue == 0;
        boolean isGray = !isBlack && red == green && green == blue;
        for (int y = 0; y < atH; y++) {
            int rowOff = (y + dyOff) * w + dxOff;
            int outOff = 4 * atW * y;
            int[] rises = SHADOW_RISE[(y + minY) & (SIDE - 1)];
            if (isBlack) {
                for (int x = 0; x < atW; x++) {
                    int v = buf[rowOff + x];
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        pix[outOff + 4 * x + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                }
            } else if (isGray) {
                for (int x = 0; x < atW; x++) {
                    int v = buf[rowOff + x];
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        byte g = (byte) ((v * red + up) / SHADOW_LEVEL);
                        int o = outOff + 4 * x;
                        pix[o] = g;
                        pix[o + 1] = g;
                        pix[o + 2] = g;
                        pix[o + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                }
            } else {
                for (int x = 0; x < atW; x++) {
                    int v = buf[rowOff + x];
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        int o = outOff + 4 * x;
                        pix[o] = (byte) ((v * red + up) / SHADOW_LEVEL);
                        pix[o + 1] = (byte) ((v * green + up) / SHADOW_LEVEL);
                        pix[o + 2] = (byte) ((v * blue + up) / SHADOW_LEVEL);
                        pix[o + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                }
            }
        }
    }

    private static void blurHorizontalPass(int[] buf, int[] tmp, int w, int yStart, int yEnd,
            int r, long mul, int half) {
        if (2 * r < w) {
            int midEnd = w - r;
            for (int y = yStart; y < yEnd; y++) {
                int row = y * w;
                int sum = half;
                for (int x = 0; x < r; x++) sum += buf[row + x];
                for (int x = 0; x < r; x++) {
                    sum += buf[row + x + r];
                    tmp[row + x] = (int) (((long) sum * mul) >>> 40);
                }
                for (int x = r; x < midEnd; x++) {
                    sum += buf[row + x + r];
                    tmp[row + x] = (int) (((long) sum * mul) >>> 40);
                    sum -= buf[row + x - r];
                }
                for (int x = midEnd; x < w; x++) {
                    tmp[row + x] = (int) (((long) sum * mul) >>> 40);
                    sum -= buf[row + x - r];
                }
            }
            return;
        }
        int initEnd = Math.min(r, w);
        for (int y = yStart; y < yEnd; y++) {
            int row = y * w;
            int sum = half;
            for (int x = 0; x < initEnd; x++) sum += buf[row + x];
            for (int x = 0; x < w; x++) {
                if (x + r < w) sum += buf[row + x + r];
                tmp[row + x] = (int) (((long) sum * mul) >>> 40);
                if (x >= r) sum -= buf[row + x - r];
            }
        }
    }

    private static void blurVerticalPass(int[] tmp, int[] buf, int[] sums, int w, int h,
            int r, long mul, int half) {
        Arrays.fill(sums, 0, w, half);
        int initEnd = Math.min(r, h);
        for (int y = 0; y < initEnd; y++) {
            int row = y * w;
            for (int x = 0; x < w; x++) sums[x] += tmp[row + x];
        }
        if (2 * r < h) {
            int midEnd = h - r;
            for (int y = 0; y < r; y++) {
                int outRow = y * w;
                int enterRow = (y + r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x] + tmp[enterRow + x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum;
                }
            }
            for (int y = r; y < midEnd; y++) {
                int outRow = y * w;
                int enterRow = (y + r) * w;
                int leaveRow = (y - r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x] + tmp[enterRow + x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum - tmp[leaveRow + x];
                }
            }
            for (int y = midEnd; y < h; y++) {
                int outRow = y * w;
                int leaveRow = (y - r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum - tmp[leaveRow + x];
                }
            }
            return;
        }
        for (int y = 0; y < h; y++) {
            int outRow = y * w;
            boolean hasEnter = y + r < h;
            boolean hasLeave = y - r >= 0;
            if (hasEnter && hasLeave) {
                int enterRow = (y + r) * w;
                int leaveRow = (y - r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x] + tmp[enterRow + x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum - tmp[leaveRow + x];
                }
            } else if (hasEnter) {
                int enterRow = (y + r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x] + tmp[enterRow + x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum;
                }
            } else if (hasLeave) {
                int leaveRow = (y - r) * w;
                for (int x = 0; x < w; x++) {
                    int sum = sums[x];
                    buf[outRow + x] = (int) (((long) sum * mul) >>> 40);
                    sums[x] = sum - tmp[leaveRow + x];
                }
            } else {
                for (int x = 0; x < w; x++) {
                    buf[outRow + x] = (int) (((long) sums[x] * mul) >>> 40);
                }
            }
        }
    }

    private static void blurAndDither(int[] buf, int[] tmp, int[] sums, int w, int h, int r,
            byte[] pix, int atW, int atH, int dxOff, int dyOff, int minX, int minY,
            long red, long green, long blue, long alpha) {
        int n = 2 * r + 1;
        long mul = (1L << 40) / n + 1L;
        int half = n / 2;
        for (int pass = 0; pass < 2; pass++) {
            blurHorizontalPass(buf, tmp, w, 0, h, r, mul, half);
            blurVerticalPass(tmp, buf, sums, w, h, r, mul, half);
        }
        blurHorizontalPass(buf, tmp, w, Math.max(0, dyOff - r), Math.min(h, dyOff + atH + r), r, mul, half);

        boolean isBlack = red == 0 && green == 0 && blue == 0;
        boolean isGray = !isBlack && red == green && green == blue;
        int initStart = Math.max(0, dyOff - r);
        int initEnd = Math.min(h, dyOff + r);
        Arrays.fill(sums, dxOff, dxOff + atW, half);
        for (int y = initStart; y < initEnd; y++) {
            int row = y * w + dxOff;
            for (int x = 0; x < atW; x++) sums[dxOff + x] += tmp[row + x];
        }
        for (int ay = 0; ay < atH; ay++) {
            int y = dyOff + ay;
            boolean hasEnter = y + r < h;
            boolean hasLeave = y - r >= 0;
            int enterRow = hasEnter ? (y + r) * w + dxOff : 0;
            int leaveRow = hasLeave ? (y - r) * w + dxOff : 0;
            int outRow = 4 * atW * ay;
            int[] rises = SHADOW_RISE[(ay + minY) & (SIDE - 1)];
            if (isBlack) {
                for (int x = 0; x < atW; x++) {
                    int sum = sums[dxOff + x];
                    if (hasEnter) sum += tmp[enterRow + x];
                    int v = (int) (((long) sum * mul) >>> 40);
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        pix[outRow + 4 * x + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                    sums[dxOff + x] = hasLeave ? sum - tmp[leaveRow + x] : sum;
                }
            } else if (isGray) {
                for (int x = 0; x < atW; x++) {
                    int sum = sums[dxOff + x];
                    if (hasEnter) sum += tmp[enterRow + x];
                    int v = (int) (((long) sum * mul) >>> 40);
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        byte g = (byte) ((v * red + up) / SHADOW_LEVEL);
                        int o = outRow + 4 * x;
                        pix[o] = g;
                        pix[o + 1] = g;
                        pix[o + 2] = g;
                        pix[o + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                    sums[dxOff + x] = hasLeave ? sum - tmp[leaveRow + x] : sum;
                }
            } else {
                for (int x = 0; x < atW; x++) {
                    int sum = sums[dxOff + x];
                    if (hasEnter) sum += tmp[enterRow + x];
                    int v = (int) (((long) sum * mul) >>> 40);
                    if (v != 0) {
                        int up = rises[(x + minX) & (SIDE - 1)];
                        int o = outRow + 4 * x;
                        pix[o] = (byte) ((v * red + up) / SHADOW_LEVEL);
                        pix[o + 1] = (byte) ((v * green + up) / SHADOW_LEVEL);
                        pix[o + 2] = (byte) ((v * blue + up) / SHADOW_LEVEL);
                        pix[o + 3] = (byte) ((v * alpha + up) / SHADOW_LEVEL);
                    }
                    sums[dxOff + x] = hasLeave ? sum - tmp[leaveRow + x] : sum;
                }
            }
        }
    }

    /** Per-pixel dithered gradient evaluator, porting {@code canvasdither.Gradient}. */
    static final class Gradient {
        static final int KIND_LINEAR = 0, KIND_RADIAL = 1, KIND_CONIC = 2;

        private static final class Span {
            final double end;
            final double kR, kG, kB, kA;
            final double bR, bG, bB, bA;
            final double pkR, pkG, pkB, pbR, pbG, pbB;
            final boolean opaque;

            Span(double end, double kR, double kG, double kB, double kA,
                    double bR, double bG, double bB, double bA, double alpha255) {
                this.end = end;
                this.kR = kR;
                this.kG = kG;
                this.kB = kB;
                this.kA = kA * alpha255;
                this.bR = bR;
                this.bG = bG;
                this.bB = bB;
                this.bA = bA * alpha255;
                boolean constAlpha = this.kA == 0.0;
                this.opaque = constAlpha && this.bA == 255.0;
                if (constAlpha) {
                    this.pkR = this.bA * kR;
                    this.pkG = this.bA * kG;
                    this.pkB = this.bA * kB;
                    this.pbR = this.bA * bR;
                    this.pbG = this.bA * bG;
                    this.pbB = this.bA * bB;
                } else {
                    this.pkR = this.pkG = this.pkB = this.pbR = this.pbG = this.pbB = 0.0;
                }
            }
        }

        private final double[] m;
        private final int spread;
        private final int kind;
        private final boolean allOpaque;
        private final Span[] spans;

        // Linear coefficients in target pixel coordinates: t = tx*px + ty*py + t0.
        private double tx, ty, t0;

        // Radial parameters in gradient space.
        private double x0, y0, r0, dx, dy, dr, aCoeff, invA, r0r0, r0dr, invDr;
        private boolean concentric;

        // Conic parameters in gradient space.
        private double cx, cy, fromTurn;

        private Gradient(double[] m, int spread, int kind, boolean allOpaque, Span[] spans) {
            this.m = m;
            this.spread = spread;
            this.kind = kind;
            this.allOpaque = allOpaque;
            this.spans = spans;
        }

        /**
         * Builds a dithered gradient evaluator for a gradient under {@code alpha}, where
         * {@code pxToUser} maps canvas pixel {@code (x, y)} to user space
         * {@code (m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5])}.
         * Returns null when the gradient is flat or degenerate and has no steps to dither.
         */
        static Gradient create(int kind, float x1, float y1, float r1, float x2, float y2, float r2,
                float angle, float[] own, int spread, float[] stopOffsets, int[] argbColors,
                double[] pxToUser, double alpha) {
            if (stopOffsets == null || argbColors == null || stopOffsets.length == 0
                    || stopOffsets.length != argbColors.length || !(alpha > 0.0)) {
                return null;
            }
            int n = stopOffsets.length;
            double[] offs = new double[n];
            int[] cols = new int[n];
            boolean flat = true;
            for (int i = 0; i < n; i++) {
                double o = stopOffsets[i];
                offs[i] = o < 0.0 ? 0.0 : (o > 1.0 ? 1.0 : o);
                cols[i] = argbColors[i];
                if (cols[i] != cols[0]) flat = false;
            }
            if (flat) return null;

            // Stable insertion sort by stop offset (n is typically 2..16).
            for (int i = 1; i < n; i++) {
                double o = offs[i];
                int c = cols[i];
                int j = i - 1;
                while (j >= 0 && offs[j] > o) {
                    offs[j + 1] = offs[j];
                    cols[j + 1] = cols[j];
                    j--;
                }
                offs[j + 1] = o;
                cols[j + 1] = c;
            }

            double[] m = new double[] {pxToUser[0], pxToUser[1], pxToUser[2], pxToUser[3], pxToUser[4], pxToUser[5]};
            if (own != null && own.length == 6) {
                boolean allZero = true;
                for (float v : own) allZero &= v == 0f;
                boolean isIdentity = allZero || (own[0] == 1f && own[1] == 0f && own[2] == 0f
                        && own[3] == 1f && own[4] == 0f && own[5] == 0f);
                if (!isIdentity) {
                    double a = own[0], b = own[1], c = own[2], d = own[3], e = own[4], f = own[5];
                    double det = a * d - b * c;
                    if (det == 0.0 || Double.isNaN(det) || Double.isInfinite(det)) return null;
                    double[] invOwn = {d / det, -b / det, -c / det, a / det, (c * f - d * e) / det, (b * e - a * f) / det};
                    m = compose(invOwn, m);
                }
            }

            double clampedAlpha = Math.min(alpha, 1.0);
            Span[] spans = buildSpans(offs, cols, clampedAlpha);
            boolean allOpaque = true;
            for (Span s : spans) {
                if (!s.opaque) {
                    allOpaque = false;
                    break;
                }
            }

            int effSpread = kind == KIND_CONIC ? 0 : spread;
            Gradient g = new Gradient(m, effSpread, kind, allOpaque, spans);
            if (kind == KIND_CONIC) {
                g.cx = x1;
                g.cy = y1;
                g.fromTurn = angle / (2.0 * Math.PI);
            } else if (kind == KIND_RADIAL) {
                double rx0 = x1, ry0 = y1, rr0 = Math.max((double) r1, 0.0);
                double rx1 = x2, ry1 = y2, rr1 = Math.max((double) r2, 0.0);
                double dx = rx1 - rx0, dy = ry1 - ry0, dr = rr1 - rr0;
                if (dr == 0.0 && (rr0 == 0.0 || (dx == 0.0 && dy == 0.0))) return null;
                double a = dx * dx + dy * dy - dr * dr;
                g.x0 = rx0;
                g.y0 = ry0;
                g.r0 = rr0;
                g.dx = dx;
                g.dy = dy;
                g.dr = dr;
                g.aCoeff = a;
                g.invA = a != 0.0 ? 1.0 / a : 0.0;
                g.r0r0 = rr0 * rr0;
                g.r0dr = rr0 * dr;
                if (dx == 0.0 && dy == 0.0 && dr != 0.0) {
                    g.concentric = true;
                    g.invDr = 1.0 / dr;
                }
            } else {
                double dx = (double) x2 - x1, dy = (double) y2 - y1;
                double l = dx * dx + dy * dy;
                if (!(l > 0.0)) return null;
                double kx = dx / l, ky = dy / l, k0 = -((double) x1 * dx + (double) y1 * dy) / l;
                g.tx = kx * m[0] + ky * m[1];
                g.ty = kx * m[2] + ky * m[3];
                g.t0 = kx * m[4] + ky * m[5] + k0;
            }
            return g;
        }

        private static double[] compose(double[] m, double[] n) {
            return new double[] {
                m[0] * n[0] + m[2] * n[1], m[1] * n[0] + m[3] * n[1],
                m[0] * n[2] + m[2] * n[3], m[1] * n[2] + m[3] * n[3],
                m[0] * n[4] + m[2] * n[5] + m[4], m[1] * n[4] + m[3] * n[5] + m[5]
            };
        }

        private static Span[] buildSpans(double[] offs, int[] cols, double alpha) {
            double alpha255 = alpha * 255.0;
            int n = offs.length;
            Span[] out = new Span[n + 1];
            int count = 0;
            double fR = ((cols[0] >> 16) & 0xff) / 255.0;
            double fG = ((cols[0] >> 8) & 0xff) / 255.0;
            double fB = (cols[0] & 0xff) / 255.0;
            double fA = ((cols[0] >>> 24) & 0xff) / 255.0;
            out[count++] = new Span(offs[0], 0, 0, 0, 0, fR, fG, fB, fA, alpha255);
            for (int i = 1; i < n; i++) {
                double t0 = offs[i - 1], t1 = offs[i];
                if (t1 <= t0) continue;
                double inv = 1.0 / (t1 - t0);
                double r0 = ((cols[i - 1] >> 16) & 0xff) / 255.0;
                double g0 = ((cols[i - 1] >> 8) & 0xff) / 255.0;
                double b0 = (cols[i - 1] & 0xff) / 255.0;
                double a0 = ((cols[i - 1] >>> 24) & 0xff) / 255.0;
                double r1 = ((cols[i] >> 16) & 0xff) / 255.0;
                double g1 = ((cols[i] >> 8) & 0xff) / 255.0;
                double b1 = (cols[i] & 0xff) / 255.0;
                double a1 = ((cols[i] >>> 24) & 0xff) / 255.0;
                double kR = (r1 - r0) * inv, kG = (g1 - g0) * inv, kB = (b1 - b0) * inv, kA = (a1 - a0) * inv;
                out[count++] = new Span(t1, kR, kG, kB, kA,
                        r0 - kR * t0, g0 - kG * t0, b0 - kB * t0, a0 - kA * t0, alpha255);
            }
            double lR = ((cols[n - 1] >> 16) & 0xff) / 255.0;
            double lG = ((cols[n - 1] >> 8) & 0xff) / 255.0;
            double lB = (cols[n - 1] & 0xff) / 255.0;
            double lA = ((cols[n - 1] >>> 24) & 0xff) / 255.0;
            out[count++] = new Span(Double.POSITIVE_INFINITY, 0, 0, 0, 0, lR, lG, lB, lA, alpha255);
            return count == out.length ? out : Arrays.copyOf(out, count);
        }

        private int findSpanIndex(double t) {
            for (int i = 0; i < spans.length; i++) {
                if (t < spans[i].end) return i;
            }
            return spans.length - 1;
        }

        private double spanStart(int idx) {
            return idx == 0 ? Double.NEGATIVE_INFINITY : spans[idx - 1].end;
        }

        private static double foldSpread(double t, int spread) {
            if (spread == Protocol.SPREAD_REPEAT) {
                return t - Math.floor(t);
            }
            double u = Math.abs(t) % 2.0;
            return u > 1.0 ? 2.0 - u : u;
        }

        /** Fast atan2(y, x) / (2*pi) matching canvasdither.fastAtan2Turn (< 9e-7 turns error). */
        private static double fastAtan2Turn(double y, double x) {
            double ax = Math.abs(x), ay = Math.abs(y);
            if (ax == 0.0 && ay == 0.0) return 0.0;
            double lo, hi;
            boolean swapped;
            if (ay > ax) {
                lo = ax;
                hi = ay;
                swapped = true;
            } else {
                lo = ay;
                hi = ax;
                swapped = false;
            }
            double z = lo / hi;
            double u = z * z;
            double u2 = u * u;
            double turn = z * ((0.15915494309189535 + 0.2040447988357633 * u)
                    + u2 * (0.06299419425875018 + 0.00271353083127041 * u))
                    / ((1.0 + 1.6153846153846154 * u) + u2 * (0.7342657342657343 + 0.08158508158508158 * u));
            if (swapped) turn = 0.25 - turn;
            if (x < 0.0) turn = 0.5 - turn;
            if (y < 0.0) turn = -turn;
            return turn;
        }

        private static byte clampByte(double v) {
            if (v <= 0.0) return 0;
            if (v >= 255.0) return (byte) 255;
            return (byte) (int) v;
        }

        /**
         * Evaluates the dithered gradient over canvas pixel rectangle
         * {@code [minX, minX + w) × [minY, minY + h)} into {@code rgba} (premultiplied RGBA,
         * tightly packed 4*w bytes per row). The pixels depend only on canvas coordinates.
         */
        void draw(byte[] rgba, int minX, int minY, int w, int h) {
            if (w <= 0 || h <= 0) return;
            if (kind == KIND_LINEAR) {
                drawLinear(rgba, minX, minY, w, h);
            } else if (kind == KIND_RADIAL) {
                drawRadial(rgba, minX, minY, w, h);
            } else {
                drawConic(rgba, minX, minY, w, h);
            }
        }

        private void drawLinear(byte[] rgba, int minX, int minY, int w, int h) {
            Span s = null;
            double start = Double.POSITIVE_INFINITY, end = Double.NEGATIVE_INFINITY;
            int stride = 4 * w;
            if (spread == 0 && allOpaque) {
                for (int y = 0; y < h; y++) {
                    double tRow = ty * (minY + y + 0.5) + t0;
                    double[] rises = PATTERN[(minY + y) & (SIDE - 1)];
                    int outOff = y * stride;
                    for (int x = 0; x < w; x++) {
                        double t = tx * (minX + x + 0.5) + tRow;
                        if (t < start || t >= end) {
                            int idx = findSpanIndex(t);
                            s = spans[idx];
                            start = spanStart(idx);
                            end = s.end;
                        }
                        double up = rises[(minX + x) & (SIDE - 1)];
                        int o = outOff + 4 * x;
                        rgba[o] = clampByte(Math.min(s.pkR * t + s.pbR, 255.0) + up);
                        rgba[o + 1] = clampByte(Math.min(s.pkG * t + s.pbG, 255.0) + up);
                        rgba[o + 2] = clampByte(Math.min(s.pkB * t + s.pbB, 255.0) + up);
                        rgba[o + 3] = (byte) 255;
                    }
                }
                return;
            }
            for (int y = 0; y < h; y++) {
                double tRow = ty * (minY + y + 0.5) + t0;
                double[] rises = PATTERN[(minY + y) & (SIDE - 1)];
                int outOff = y * stride;
                for (int x = 0; x < w; x++) {
                    double t = tx * (minX + x + 0.5) + tRow;
                    if (spread != 0) t = foldSpread(t, spread);
                    if (t < start || t >= end) {
                        int idx = findSpanIndex(t);
                        s = spans[idx];
                        start = spanStart(idx);
                        end = s.end;
                    }
                    double up = rises[(minX + x) & (SIDE - 1)];
                    double a = Math.max(0.0, Math.min(s.kA * t + s.bA, 255.0));
                    int o = outOff + 4 * x;
                    rgba[o] = clampByte(a * Math.max(0.0, Math.min(s.kR * t + s.bR, 1.0)) + up);
                    rgba[o + 1] = clampByte(a * Math.max(0.0, Math.min(s.kG * t + s.bG, 1.0)) + up);
                    rgba[o + 2] = clampByte(a * Math.max(0.0, Math.min(s.kB * t + s.bB, 1.0)) + up);
                    rgba[o + 3] = clampByte(a + up);
                }
            }
        }

        private void drawRadial(byte[] rgba, int minX, int minY, int w, int h) {
            Span s = null;
            double start = Double.POSITIVE_INFINITY, end = Double.NEGATIVE_INFINITY;
            int stride = 4 * w;
            if (concentric && spread == 0 && allOpaque) {
                for (int y = 0; y < h; y++) {
                    double py = minY + y + 0.5;
                    double ex = m[2] * py + m[4] - x0;
                    double ey = m[3] * py + m[5] - y0;
                    double[] rises = PATTERN[(minY + y) & (SIDE - 1)];
                    int outOff = y * stride;
                    for (int x = 0; x < w; x++) {
                        double px = minX + x + 0.5;
                        double gx = m[0] * px + ex;
                        double gy = m[1] * px + ey;
                        double t = (Math.sqrt(gx * gx + gy * gy) - r0) * invDr;
                        if (t < start || t >= end) {
                            int idx = findSpanIndex(t);
                            s = spans[idx];
                            start = spanStart(idx);
                            end = s.end;
                        }
                        double up = rises[(minX + x) & (SIDE - 1)];
                        int o = outOff + 4 * x;
                        rgba[o] = clampByte(Math.min(s.pkR * t + s.pbR, 255.0) + up);
                        rgba[o + 1] = clampByte(Math.min(s.pkG * t + s.pbG, 255.0) + up);
                        rgba[o + 2] = clampByte(Math.min(s.pkB * t + s.pbB, 255.0) + up);
                        rgba[o + 3] = (byte) 255;
                    }
                }
                return;
            }
            for (int y = 0; y < h; y++) {
                double py = minY + y + 0.5;
                double ex = m[2] * py + m[4] - x0;
                double ey = m[3] * py + m[5] - y0;
                double[] rises = PATTERN[(minY + y) & (SIDE - 1)];
                int outOff = y * stride;
                for (int x = 0; x < w; x++) {
                    double px = minX + x + 0.5;
                    double gx = m[0] * px + ex;
                    double gy = m[1] * px + ey;
                    double t;
                    if (concentric) {
                        t = (Math.sqrt(gx * gx + gy * gy) - r0) * invDr;
                    } else {
                        double b = gx * dx + gy * dy + r0dr;
                        double c = gx * gx + gy * gy - r0r0;
                        if (aCoeff == 0.0) {
                            if (b == 0.0) continue;
                            t = c / (2.0 * b);
                            if (r0 + t * dr < 0.0 || Double.isNaN(t)) continue;
                        } else {
                            double disc = b * b - aCoeff * c;
                            if (disc < 0.0) continue;
                            double root = Math.sqrt(disc);
                            double t1 = (b + root) * invA;
                            double t2 = (b - root) * invA;
                            if (t1 < t2) {
                                double tmp = t1;
                                t1 = t2;
                                t2 = tmp;
                            }
                            if (r0 + t1 * dr >= 0.0) {
                                t = t1;
                            } else if (r0 + t2 * dr >= 0.0) {
                                t = t2;
                            } else {
                                continue;
                            }
                            if (Double.isNaN(t)) continue;
                        }
                    }
                    if (spread != 0) t = foldSpread(t, spread);
                    if (t < start || t >= end) {
                        int idx = findSpanIndex(t);
                        s = spans[idx];
                        start = spanStart(idx);
                        end = s.end;
                    }
                    double up = rises[(minX + x) & (SIDE - 1)];
                    double a = Math.max(0.0, Math.min(s.kA * t + s.bA, 255.0));
                    int o = outOff + 4 * x;
                    rgba[o] = clampByte(a * Math.max(0.0, Math.min(s.kR * t + s.bR, 1.0)) + up);
                    rgba[o + 1] = clampByte(a * Math.max(0.0, Math.min(s.kG * t + s.bG, 1.0)) + up);
                    rgba[o + 2] = clampByte(a * Math.max(0.0, Math.min(s.kB * t + s.bB, 1.0)) + up);
                    rgba[o + 3] = clampByte(a + up);
                }
            }
        }

        private void drawConic(byte[] rgba, int minX, int minY, int w, int h) {
            Span s = null;
            double start = Double.POSITIVE_INFINITY, end = Double.NEGATIVE_INFINITY;
            int stride = 4 * w;
            for (int y = 0; y < h; y++) {
                double py = minY + y + 0.5;
                double ex = m[2] * py + m[4] - cx;
                double ey = m[3] * py + m[5] - cy;
                double[] rises = PATTERN[(minY + y) & (SIDE - 1)];
                int outOff = y * stride;
                for (int x = 0; x < w; x++) {
                    double px = minX + x + 0.5;
                    double t = fastAtan2Turn(m[1] * px + ey, m[0] * px + ex) - fromTurn;
                    t -= Math.floor(t);
                    if (Double.isNaN(t)) continue;
                    if (t < start || t >= end) {
                        int idx = findSpanIndex(t);
                        s = spans[idx];
                        start = spanStart(idx);
                        end = s.end;
                    }
                    double up = rises[(minX + x) & (SIDE - 1)];
                    int o = outOff + 4 * x;
                    if (allOpaque) {
                        rgba[o] = clampByte(Math.min(s.pkR * t + s.pbR, 255.0) + up);
                        rgba[o + 1] = clampByte(Math.min(s.pkG * t + s.pbG, 255.0) + up);
                        rgba[o + 2] = clampByte(Math.min(s.pkB * t + s.pbB, 255.0) + up);
                        rgba[o + 3] = (byte) 255;
                    } else {
                        double a = Math.max(0.0, Math.min(s.kA * t + s.bA, 255.0));
                        rgba[o] = clampByte(a * Math.max(0.0, Math.min(s.kR * t + s.bR, 1.0)) + up);
                        rgba[o + 1] = clampByte(a * Math.max(0.0, Math.min(s.kG * t + s.bG, 1.0)) + up);
                        rgba[o + 2] = clampByte(a * Math.max(0.0, Math.min(s.kB * t + s.bB, 1.0)) + up);
                        rgba[o + 3] = clampByte(a + up);
                    }
                }
            }
        }
    }
}
