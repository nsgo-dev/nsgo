package dev.oneo.nsgo;

import android.graphics.Canvas;
import android.view.View;

/**
 * Verifies Look.snapWidth CSS Values 4 device-pixel snapping and Box.begin/end
 * maskImage DST_IN offscreen layer compositing on the JVM.
 */
public final class BoxMaskCheck {
    private static void check(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    public static void main(String[] args) {
        // Look.snapWidth: <= 0 -> 0; (0, 1) -> 1; >= 1 -> floor(px + 1e-3f).
        check(Look.snapWidth(0f) == 0f, "0 -> 0");
        check(Look.snapWidth(-2f) == 0f, "negative -> 0");
        check(Look.snapWidth(Float.NaN) == 0f, "NaN -> 0");
        check(Look.snapWidth(0.25f) == 1f, "sub-pixel snaps up to 1px");
        check(Look.snapWidth(0.9995f) == 1f, "near-1 snaps to 1px");
        check(Look.snapWidth(1.5f) == 1f, "1.5px floors to 1px");
        check(Look.snapWidth(1.9995f) == 2f, "near-2 snaps to 2px");
        check(Look.snapWidth(2.625f) == 2f, "2.625px floors to 2px");
        check(Look.snapWidth(3.0f) == 3f, "exact 3px stays 3px");

        // Box with maskImage: not opaque cover, wraps draw in saveLayer and composites DST_IN paint.
        Box.Gradient mask = new Box.Gradient();
        mask.kind = 0; // linear
        mask.x0 = 0f; mask.y0 = 0f; mask.x1 = 0f; mask.y1 = 1f;
        mask.offsets = new float[] {0f, 1f};
        mask.colors = new int[] {0xffffffff, 0x00ffffff};

        Look look = new Look();
        look.background = 0xff224466;
        look.mask = mask;

        Box box = new Box();
        box.decorate(look);

        View view = new View();
        view.background = box;
        view.width = 200;
        view.height = 100;

        check(!Box.covers(view), "masked view must not report Box.covers == true");

        Canvas canvas = new Canvas();
        int save = Box.begin(canvas, view);
        check(save >= 0, "Box.begin must save layer for masked view");
        Box.end(canvas, view, save);

        boolean sawSaveLayer = false, sawMaskPaint = false;
        for (Canvas.Draw d : canvas.draws) {
            if ("saveLayer".equals(d.kind) && d.maxX == 200 && d.maxY == 100) sawSaveLayer = true;
            if ("paint".equals(d.kind) && d.hasShader) sawMaskPaint = true;
        }
        check(sawSaveLayer, "Box.begin did not allocate viewport saveLayer for mask");
        check(sawMaskPaint, "Box.end did not draw DST_IN shader mask paint");

        // Empty-bounds view skips offscreen saveLayer and mask draw cleanly.
        View empty = new View();
        empty.background = box;
        empty.width = 0;
        empty.height = 100;
        Canvas emptyCanvas = new Canvas();
        int emptySave = Box.begin(emptyCanvas, empty);
        Box.end(emptyCanvas, empty, emptySave);
        for (Canvas.Draw d : emptyCanvas.draws) {
            check(!"saveLayer".equals(d.kind) && !"paint".equals(d.kind),
                    "empty view should not allocate saveLayer or draw mask: " + d.kind);
        }

        System.out.println("ok");
    }
}
