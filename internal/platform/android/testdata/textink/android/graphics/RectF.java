package android.graphics;

public class RectF {
    public static int created;
    public float left, top, right, bottom;

    public RectF() { created++; }

    public RectF(float left, float top, float right, float bottom) {
        created++;
        set(left, top, right, bottom);
    }

    public void set(float left, float top, float right, float bottom) {
        this.left = left;
        this.top = top;
        this.right = right;
        this.bottom = bottom;
    }
}
