package android.graphics.drawable;

import android.content.res.ColorStateList;

public class RippleDrawable extends Drawable {
    public final ColorStateList rippleColor;
    public final Drawable content;
    public final Drawable mask;

    public RippleDrawable(ColorStateList color, Drawable content, Drawable mask) {
        this.rippleColor = color;
        this.content = content;
        this.mask = mask;
    }
}
