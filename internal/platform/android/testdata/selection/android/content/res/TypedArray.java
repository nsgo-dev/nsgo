package android.content.res;

import android.graphics.drawable.Drawable;

public final class TypedArray {
    private final int attribute;

    public TypedArray(int attribute) { this.attribute = attribute; }

    public Drawable getDrawable(int index) {
        Drawable d = new Drawable();
        d.attribute = attribute;
        return d;
    }

    public void recycle() {}
}
