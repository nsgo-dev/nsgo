package android.text;

import android.graphics.Paint;

public final class TextPaint extends Paint {
    public int baselineShift;
    public TextPaint() { super(); }
    public TextPaint(int flags) { super(flags); }
    public TextPaint(Paint p) { super(p); }
}
