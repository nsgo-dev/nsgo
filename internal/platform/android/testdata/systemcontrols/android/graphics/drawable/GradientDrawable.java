package android.graphics.drawable;

public class GradientDrawable extends Drawable {
    public static final int RECTANGLE = 0;
    private int color;
    private float radius;

    public void setShape(int shape) {}
    public void setColor(int argb) { color = argb; }
    public int getColorValue() { return color; }
    public void setCornerRadius(float r) { radius = r; }
    public float getCornerRadius() { return radius; }
}
