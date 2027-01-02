package android.graphics.drawable;

public class Drawable {
    public Drawable mutate() { return this; }
    protected boolean onStateChange(int[] state) { return false; }
}
