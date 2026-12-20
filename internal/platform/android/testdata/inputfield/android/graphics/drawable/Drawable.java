package android.graphics.drawable;

public class Drawable {
    public int tint;

    public int getIntrinsicWidth() { return -1; }
    public Drawable mutate() { return this; }
    public void setTint(int tint) { this.tint = tint; }
}
