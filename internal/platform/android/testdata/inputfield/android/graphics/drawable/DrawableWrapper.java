package android.graphics.drawable;

import android.graphics.Canvas;

public class DrawableWrapper extends Drawable {
    private Drawable drawable;

    public DrawableWrapper(Drawable drawable) { this.drawable = drawable; }
    public void setDrawable(Drawable drawable) { this.drawable = drawable; }
    public Drawable getDrawable() { return drawable; }
    @Override
    public void draw(Canvas canvas) {
        if (drawable != null) drawable.draw(canvas);
    }
    @Override
    public int getIntrinsicWidth() { return drawable == null ? -1 : drawable.getIntrinsicWidth(); }
}
