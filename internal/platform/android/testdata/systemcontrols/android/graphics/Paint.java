package android.graphics;

public class Paint {
    public static final int ANTI_ALIAS_FLAG = 1;
    public enum Style { FILL, STROKE, FILL_AND_STROKE }
    public enum Cap { BUTT, ROUND, SQUARE }
    public enum Join { MITER, ROUND, BEVEL }

    private int color;
    private float strokeWidth;

    public Paint() {}
    public Paint(int flags) {}
    public void setStyle(Style style) {}
    public void setStrokeCap(Cap cap) {}
    public void setStrokeJoin(Join join) {}
    public void setStrokeWidth(float w) { strokeWidth = w; }
    public float getStrokeWidth() { return strokeWidth; }
    public void setColor(int c) { color = c; }
    public int getColor() { return color; }
    public int getAlpha() { return (color >>> 24) & 0xff; }
    public void setAlpha(int a) { color = (color & 0x00ffffff) | ((a & 0xff) << 24); }
}
