package android.graphics;

public class Canvas {
    public void drawRect(float left, float top, float right, float bottom, Paint paint) {}

    public void drawRoundRect(RectF rect, float rx, float ry, Paint paint) {}

    public int save() {
        return 1;
    }

    public int saveLayer(float left, float top, float right, float bottom, Paint paint) {
        return 1;
    }

    public void restoreToCount(int count) {}

    public boolean clipRect(int left, int top, int right, int bottom) {
        return true;
    }

    public void translate(float dx, float dy) {}

    public void scale(float sx, float sy) {}
}
