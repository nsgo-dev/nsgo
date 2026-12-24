package android.graphics.drawable;

public final class Drawable {
    public int getIntrinsicWidth() { return 10; }

    public int getIntrinsicHeight() { return 10; }

    public int tint;

    /** The theme's attribute it is, for checks. */
    public int attribute;

    public Drawable mutate() { return this; }

    public void setTint(int tint) { this.tint = tint; }

    public void setTintList(Object tint) { this.tint = 0; }
}
