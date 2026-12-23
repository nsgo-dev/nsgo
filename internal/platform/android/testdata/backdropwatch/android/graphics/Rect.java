package android.graphics;

public class Rect {
    public int left, top, right, bottom;

    public void set(int l, int t, int r, int b) {
        left = l;
        top = t;
        right = r;
        bottom = b;
    }

    public int width() {
        return right - left;
    }

    public int height() {
        return bottom - top;
    }

    public static boolean intersects(Rect a, Rect b) {
        return a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
    }
}
