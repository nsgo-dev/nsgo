package android.graphics;

import java.util.ArrayList;
import java.util.List;

public class Canvas {
    public static final class DrawnRect {
        public final float left, top, right, bottom;
        public final int color;

        public DrawnRect(float left, float top, float right, float bottom, int color) {
            this.left = left; this.top = top; this.right = right; this.bottom = bottom; this.color = color;
        }
    }

    public final List<DrawnRect> roundRects = new ArrayList<>();
    public final List<float[]> circles = new ArrayList<>();
    public int linesDrawn;

    public Canvas() {}
    public Canvas(Bitmap bitmap) {}

    public int save() { return 1; }
    public void restoreToCount(int saveCount) {}
    public void scale(float sx, float sy) {}
    public boolean clipPath(Path path) { return true; }
    public void drawRoundRect(RectF rect, float rx, float ry, Paint paint) {
        roundRects.add(new DrawnRect(rect.left, rect.top, rect.right, rect.bottom, paint.getColor()));
    }
    public void drawCircle(float cx, float cy, float radius, Paint paint) {
        circles.add(new float[] {cx, cy, radius, paint.getColor()});
    }
    public void drawLine(float startX, float startY, float stopX, float stopY, Paint paint) {
        linesDrawn++;
    }
    public void drawPath(Path path, Paint paint) {}
}
