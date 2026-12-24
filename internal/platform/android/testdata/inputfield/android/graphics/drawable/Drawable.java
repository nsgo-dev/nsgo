package android.graphics.drawable;

public class Drawable {
    public int tint;

    public int getIntrinsicWidth() { return -1; }
    /** Only the theme's drawables, tinted 0, are made again. */
    public class ConstantState {
        public Drawable newDrawable(android.content.res.Resources resources) { return new Drawable(); }
    }

    public ConstantState getConstantState() { return new ConstantState(); }
    public Drawable mutate() { return this; }
    public void setTint(int tint) { this.tint = tint; }
}
