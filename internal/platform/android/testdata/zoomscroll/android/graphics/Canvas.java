package android.graphics;

public class Canvas {
    private float scaleX = 1, scaleY = 1, dx, dy;

    public void drawRect(float left, float top, float right, float bottom, Paint paint) {}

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

    public void translate(float x, float y) {
        dx += scaleX * x;
        dy += scaleY * y;
    }

    public void scale(float sx, float sy) {
        scaleX *= sx;
        scaleY *= sy;
    }

    /** Where the transform so far draws x, or y. */
    public float mapX(float x) {
        return scaleX * x + dx;
    }

    public float mapY(float y) {
        return scaleY * y + dy;
    }
}
