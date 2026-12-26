package dev.oneo.nsgo;

import android.graphics.Canvas;
import android.graphics.Path;
import android.graphics.Rect;
import android.view.View;
import java.util.HashSet;
import java.util.Set;

final class Box {
    /** The views whose background the test makes opaque, bleeding or clipping. */
    static final Set<View> covering = new HashSet<>();
    static final Set<View> bleeding = new HashSet<>();
    static final Set<View> clipping = new HashSet<>();

    static void reset() {
        covering.clear();
        bleeding.clear();
        clipping.clear();
    }

    static boolean covers(View view) { return covering.contains(view); }

    static boolean bleeds(View view) { return bleeding.contains(view); }

    static boolean clips(View view) { return clipping.contains(view); }

    static boolean cutsOut(View view, float x, float y) { return false; }

    float[] glassCorners(int width, int height) { return new float[4]; }

    interface Painter {
        void draw(Canvas canvas);
    }

    static void cut(Canvas canvas, View view, Painter painter) { painter.draw(canvas); }

    static int begin(Canvas canvas, View view) {
        if (!clips(view)) return -1;
        int save = canvas.save();
        canvas.clipRect(0, 0, view.getWidth(), view.getHeight());
        return save;
    }

    static int children(Canvas canvas, View view) {
        if (!clips(view)) return -1;
        int save = canvas.save();
        canvas.clipRect(1, 1, view.getWidth() - 1, view.getHeight() - 1);
        return save;
    }

    static void end(Canvas canvas, View view, int save) {
        if (save >= 0) canvas.restoreToCount(save);
    }

    Path shape(Rect b, Path path) { return path; }
}
