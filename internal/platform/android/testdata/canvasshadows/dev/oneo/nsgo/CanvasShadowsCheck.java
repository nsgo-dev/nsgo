package dev.oneo.nsgo;

import java.util.Arrays;

/**
 * Host JVM test covering {@link CanvasShadows}: phase rounding, keys, stretchable
 * straight-side bands, shortening, slices, limits, and 250 ms in-use LRU eviction.
 */
public final class CanvasShadowsCheck {
    private static final long MS = 1_000_000L;

    public static void main(String[] args) {
        // phase: whole pixel and quarter-pixel step rounding.
        check("2.0 is pixel 2, quarter 0", CanvasShadows.phase(2.0f, 4) == (2L << 8));
        check("2.3 is pixel 2, quarter 1", CanvasShadows.phase(2.3f, 4) == (2L << 8 | 1));
        check("2.9 rounds up to pixel 3, quarter 0", CanvasShadows.phase(2.9f, 4) == (3L << 8));
        check("-0.25 is pixel -1, quarter 3", CanvasShadows.phase(-0.25f, 4) == (-1L << 8 | 3));
        check("whole pixels: 2.4 is pixel 2", CanvasShadows.phase(2.4f, 1) == (2L << 8));
        check("whole pixels: 2.6 is pixel 3", CanvasShadows.phase(2.6f, 1) == (3L << 8));

        CanvasShadows cache = new CanvasShadows();
        CanvasShadows.Shape shape = new CanvasShadows.Shape();
        float scale = 2.625f, sigma = 8f;

        rect(shape, 10, 20, 30, 8);
        check("rectangle keyed", cache.prepare(shape, scale, sigma, false, 0, 0));
        int[] first = Arrays.copyOf(cache.key, cache.keyLength);
        int originX = cache.originX, originY = cache.originY, quarterY = cache.quarterY;
        check("empty cache miss", cache.find(0) == null);
        check("admits first mask", cache.admits(cache.maskWidth * cache.maskHeight, 0));
        cache.insert("mask", cache.maskWidth * cache.maskHeight, 0);
        check("margin is ceil(3*sigma)+2", cache.margin == 26);
        check("shrunk band width", cache.maskWidth == (int) Math.ceil(51.75f + 2 * 26 + 1));
        check("27 px removed across", cache.extraX == 27);
        check("unbanded height", cache.maskHeight == (int) Math.ceil(8 * scale + 2 * 26 + 1));
        check("no vertical band", cache.extraY == 0 && cache.bandRow == -1);

        rect(shape, 10, 20 + 4 / scale, 30, 8);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("whole-pixel move same key", same(first, cache));
        check("whole-pixel move same quarter", cache.quarterY == quarterY);
        check("whole-pixel move shifts origin", cache.originY == originY + 4 && cache.originX == originX);
        check("whole-pixel move hits", cache.find(MS) != null);

        rect(shape, 10, 20 + 4.05f / scale, 30, 8);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("1/20 px move hits", cache.find(MS) != null);

        rect(shape, 10, 20 + 4.5f / scale, 30, 8);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("half-pixel move misses", cache.find(MS) == null);

        rect(shape, 10, 20, 30, 8);
        cache.prepare(shape, scale, sigma, false, 6, 6);
        check("offset by whole pixels hits", cache.find(MS) != null);
        check("offset shifts origin", cache.originX == originX + 6 && cache.originY == originY + 6);

        rect(shape, 10, 20, 31, 8);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("different width misses", cache.find(MS) == null);
        rect(shape, 10, 20, 30, 8);
        cache.prepare(shape, scale, sigma * 2, false, 0, 0);
        check("different blur misses", cache.find(MS) == null);
        cache.prepare(shape, scale, sigma, true, 0, 0);
        check("different fill rule misses", cache.find(MS) == null);

        // Wide blurs (sigma >= 12) use whole-pixel phase.
        rect(shape, 10, 20, 30, 8);
        cache.prepare(shape, scale, 16, false, 0, 0);
        int[] wide = Arrays.copyOf(cache.key, cache.keyLength);
        rect(shape, 10, 20 + 0.45f / scale, 30, 8);
        cache.prepare(shape, scale, 16, false, 0, 0);
        check("wide blur 0.45 px move same key", same(wide, cache));

        // Limits: element count, side length, NaN, Infinity.
        shape.reset();
        float[] pt = new float[2];
        for (int k = 0; k <= CanvasShadows.MAX_ELEMENTS; k++) {
            pt[0] = k;
            pt[1] = k % 2;
            shape.add(k == 0 ? CanvasShadows.MOVE : CanvasShadows.LINE, pt, 1);
        }
        check("overflows past MAX_ELEMENTS", shape.overflow);
        check("overflow shape not keyed", !cache.prepare(shape, scale, sigma, false, 0, 0));
        triangle(shape, 1000);
        check("oversized non-stretchable shape not keyed", !cache.prepare(shape, scale, sigma, false, 0, 0));
        rect(shape, 0, 0, 1000, 10);
        check("oversized stretchable rect is keyed", cache.prepare(shape, scale, sigma, false, 0, 0));
        rect(shape, Float.NaN, 0, 10, 10);
        check("NaN shape not keyed", !cache.prepare(shape, scale, sigma, false, 0, 0));
        rect(shape, 0, 0, 10, 10);
        check("infinite sigma not keyed", !cache.prepare(shape, scale, Float.POSITIVE_INFINITY, false, 0, 0));

        // Eviction + 250 ms in-use protection.
        cache = new CanvasShadows();
        for (int k = 0; k < CanvasShadows.MAX_ENTRIES; k++) {
            triangle(shape, 10 + k);
            cache.prepare(shape, 1, 2, false, 0, 0);
            check("admits mask " + k, cache.admits(100, 0));
            cache.insert(k, 100, 0);
        }
        check("full at MAX_ENTRIES", cache.size() == CanvasShadows.MAX_ENTRIES);
        triangle(shape, 10);
        cache.prepare(shape, 1, 2, false, 0, 0);
        check("mask 0 hits", cache.find(10 * MS) != null);
        triangle(shape, 500);
        cache.prepare(shape, 1, 2, false, 0, 0);
        check("refused while all in use", !cache.admits(100, 100 * MS));
        check("admitted once oldest out of use", cache.admits(100, 400 * MS));
        cache.insert("new", 100, 400 * MS);
        check("still at MAX_ENTRIES", cache.size() == CanvasShadows.MAX_ENTRIES);
        triangle(shape, 11);
        cache.prepare(shape, 1, 2, false, 0, 0);
        check("LRU mask 1 evicted", cache.find(400 * MS) == null);
        triangle(shape, 10);
        cache.prepare(shape, 1, 2, false, 0, 0);
        check("recently hit mask 0 kept", cache.find(400 * MS) != null);

        // Pixel limit + clear.
        cache = new CanvasShadows();
        rect(shape, 0, 0, 10, 10);
        cache.prepare(shape, 1, 2, false, 0, 0);
        cache.insert("old", (int) (CanvasShadows.MAX_PIXELS / 2), 0);
        rect(shape, 0, 0, 20, 10);
        cache.prepare(shape, 1, 2, false, 0, 0);
        cache.insert("recent", (int) (CanvasShadows.MAX_PIXELS / 2), 300 * MS);
        check("fills MAX_PIXELS", cache.pixels() == CanvasShadows.MAX_PIXELS);
        check("admits once old expires", cache.admits(10, 400 * MS));
        check("refused while old in use", !cache.admits(10, 100 * MS));
        check("refused if recent also needed", !cache.admits((int) (CanvasShadows.MAX_PIXELS / 2) + 1, 400 * MS));
        cache.clear();
        check("cleared", cache.size() == 0 && cache.pixels() == 0);

        bands();
        shortening();
        splitSides();
        slices();
        System.out.println("ok");
    }

    private static void slices() {
        int[] out = new int[12];
        int n = CanvasShadows.slices(out, 20, 5, -1, 0);
        check("unbanded 1 slice", n == 4 && out[0] == 0 && out[1] == 20 && out[2] == 5 && out[3] == 25);
        n = CanvasShadows.slices(out, 20, 5, 10, 7);
        check("banded 3 slices", n == 12
                && out[0] == 0 && out[1] == 11 && out[2] == 5 && out[3] == 16
                && out[4] == 10 && out[5] == 11 && out[6] == 16 && out[7] == 23
                && out[8] == 11 && out[9] == 20 && out[10] == 23 && out[11] == 32);
    }

    private static void shortening() {
        CanvasShadows c = new CanvasShadows();
        int min = 21 * 64;
        check("3.3 px over", c.shorten(10, 10 + min + 3 * 64 + 19, min, 0, 4)
                && c.bandRemoved == 3 && c.bandLength == min + 16 && c.bandShift == 3 * 64 + 3);
        check("start error counted", c.shorten(10, 10 + min + 3 * 64 + 19, min, 10, 4)
                && c.bandRemoved == 3 && c.bandLength == min + 32 && c.bandShift == 179);
        check("2.9 px over", c.shorten(0, min + 2 * 64 + 58, min, 0, 4)
                && c.bandRemoved == 3 && c.bandLength == min && c.bandShift == 3 * 64 - 6);
        check("half-to-even from 0", c.shorten(0, min + 64 + 8, min, 0, 4) && c.bandLength == min);
        check("half-to-even from 1", c.shorten(0, min + 64 + 24, min, 0, 4) && c.bandLength == min + 32);
        check("whole pixels for wide blur", c.shorten(0, min + 5 * 64 + 40, min, 0, 1)
                && c.bandRemoved == 6 && c.bandLength == min && c.bandShift == 5 * 64 + 40);
        check("under 1 px over not shortened", !c.shorten(0, min + 30, min, 0, 4));
        check("shorter than minimum not shortened", !c.shorten(0, min - 1, min, 0, 4));
    }

    private static void splitSides() {
        CanvasShadows cache = new CanvasShadows();
        CanvasShadows.Shape shape = new CanvasShadows.Shape();
        midSideRoundRect(shape, 10, 20, 20, 100, 6);
        check("mid-side roundRect keyed", cache.prepare(shape, 1, 2, false, 0, 0));
        int[] key = Arrays.copyOf(cache.key, cache.keyLength);
        int row = cache.bandRow, extra = cache.extraY;
        check("whole side band", row >= 0 && cache.bandEnd - cache.bandStart == (100 - 12) * 64);
        midSideRoundRect(shape, 10, 20, 20, 357, 6);
        cache.prepare(shape, 1, 2, false, 0, 0);
        check("mid-side taller same key", same(key, cache));
        check("257 px more removed", cache.extraY == extra + 257 && cache.bandRow == row);
    }

    private static void bands() {
        CanvasShadows cache = new CanvasShadows();
        CanvasShadows.Shape shape = new CanvasShadows.Shape();
        float scale = 2, sigma = 8;
        roundRect(shape, 10, 20, 16, 40, 4);
        check("roundRect keyed", cache.prepare(shape, scale, sigma, false, 0, 0));
        int[] shortKey = Arrays.copyOf(cache.key, cache.keyLength);
        int extra = cache.extraY, row = cache.bandRow, height = cache.maskHeight;
        check("13 px shrunk", extra == 13);
        check("no horizontal band", cache.extraX == 0 && cache.bandColumn == -1);
        check("middle row", row == 26 + 8 + 51 / 2);
        check("shrunk mask height", height == (int) Math.ceil(80 - 13 + 2 * 26 + 1));

        roundRect(shape, 10, 20, 16, 300, 4);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("taller note shares key", same(shortKey, cache));
        check("520 px more removed", cache.extraY == extra + 520);
        check("same row and height", cache.bandRow == row && cache.maskHeight == height);

        roundRect(shape, 0, 0, 100, 100, 6);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("both bands active", cache.extraX > 0 && cache.extraY > 0);
        int[] sq = Arrays.copyOf(cache.key, cache.keyLength);
        roundRect(shape, 0, 0, 130, 170, 6);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("wider and taller shares key", same(sq, cache));

        triangle(shape, 200);
        cache.prepare(shape, scale, sigma, false, 0, 0);
        check("triangle has no band", cache.extraY == 0 && cache.bandRow == -1);
    }

    private static void rect(CanvasShadows.Shape shape, float x, float y, float w, float h) {
        shape.reset();
        float[] pt = new float[2];
        float[] corners = {x, y, x + w, y, x + w, y + h, x, y + h};
        for (int k = 0; k < 4; k++) {
            pt[0] = corners[2 * k];
            pt[1] = corners[2 * k + 1];
            shape.add(k == 0 ? CanvasShadows.MOVE : CanvasShadows.LINE, pt, 1);
        }
        shape.add(CanvasShadows.CLOSE, pt, 0);
    }

    private static void triangle(CanvasShadows.Shape shape, float w) {
        shape.reset();
        add(shape, CanvasShadows.MOVE, 0, 0);
        add(shape, CanvasShadows.LINE, w, 10);
        add(shape, CanvasShadows.LINE, 0, 20 + w / 10);
        shape.add(CanvasShadows.CLOSE, new float[2], 0);
    }

    private static void roundRect(CanvasShadows.Shape shape, float x, float y, float w, float h, float r) {
        float k = 0.5523f * r;
        shape.reset();
        add(shape, CanvasShadows.MOVE, x + r, y);
        add(shape, CanvasShadows.LINE, x + w - r, y);
        cubic(shape, x + w - r + k, y, x + w, y + r - k, x + w, y + r);
        add(shape, CanvasShadows.LINE, x + w, y + h - r);
        cubic(shape, x + w, y + h - r + k, x + w - r + k, y + h, x + w - r, y + h);
        add(shape, CanvasShadows.LINE, x + r, y + h);
        cubic(shape, x + r - k, y + h, x, y + h - r + k, x, y + h - r);
        add(shape, CanvasShadows.LINE, x, y + r);
        cubic(shape, x, y + r - k, x + r - k, y, x + r, y);
        shape.add(CanvasShadows.CLOSE, new float[2], 0);
        add(shape, CanvasShadows.MOVE, x, y);
    }

    private static void midSideRoundRect(CanvasShadows.Shape shape, float x, float y, float w, float h, float r) {
        float k = 0.5523f * r;
        shape.reset();
        add(shape, CanvasShadows.MOVE, x + w, y + h / 2);
        add(shape, CanvasShadows.LINE, x + w, y + h - r);
        cubic(shape, x + w, y + h - r + k, x + w - r + k, y + h, x + w - r, y + h);
        add(shape, CanvasShadows.LINE, x + r, y + h);
        cubic(shape, x + r - k, y + h, x, y + h - r + k, x, y + h - r);
        add(shape, CanvasShadows.LINE, x, y + r);
        cubic(shape, x, y + r - k, x + r - k, y, x + r, y);
        add(shape, CanvasShadows.LINE, x + w - r, y);
        cubic(shape, x + w - r + k, y, x + w, y + r - k, x + w, y + r);
        shape.add(CanvasShadows.CLOSE, new float[2], 0);
    }

    private static void add(CanvasShadows.Shape shape, int verb, float x, float y) {
        shape.add(verb, new float[] {x, y}, 1);
    }

    private static void cubic(CanvasShadows.Shape shape, float a, float b, float c, float d, float e, float f) {
        shape.add(CanvasShadows.CUBIC, new float[] {a, b, c, d, e, f}, 3);
    }

    private static boolean same(int[] key, CanvasShadows cache) {
        return Arrays.equals(key, Arrays.copyOf(cache.key, cache.keyLength));
    }

    private static void check(String what, boolean ok) {
        if (!ok) throw new AssertionError(what);
    }
}
