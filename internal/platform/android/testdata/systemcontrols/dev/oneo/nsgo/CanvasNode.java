package dev.oneo.nsgo;

import android.graphics.Canvas;

final class CanvasNode {
    static int played;

    static void play(Canvas canvas, float width, float height, byte[] ops) {
        if (ops != null && ops.length > 0) played++;
    }
}
