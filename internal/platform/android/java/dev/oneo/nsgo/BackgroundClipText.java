package dev.oneo.nsgo;

import android.graphics.Canvas;

/** A background that draws its fill and gradients inside text glyphs for backgroundClip: text. */
interface BackgroundClipText {
    void drawClippedBackground(Canvas canvas);
}
