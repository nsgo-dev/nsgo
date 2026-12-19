package android.graphics;

public class Canvas {
    public void drawRoundRect(RectF rect, float rx, float ry, Paint paint) {}

    public int save() {
        return 1;
    }

    public void restoreToCount(int count) {}

    public boolean clipRect(int left, int top, int right, int bottom) {
        return true;
    }

    public void translate(float dx, float dy) {}

    public void scale(float sx, float sy) {}
}
