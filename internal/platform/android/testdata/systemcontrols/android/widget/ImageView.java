package android.widget;

import android.content.Context;
import android.content.res.ColorStateList;
import android.graphics.drawable.Drawable;
import android.view.View;

public class ImageView extends View {
    private Drawable drawable;
    private ColorStateList tintList;

    public ImageView(Context context) { super(context); }

    public void setImageDrawable(Drawable d) { drawable = d; }
    public Drawable getDrawable() { return drawable; }
    public void setImageTintList(ColorStateList list) { tintList = list; }
    public ColorStateList getImageTintList() { return tintList; }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int w = getLayoutParams() != null && getLayoutParams().width > 0 ? getLayoutParams().width : 0;
        int h = getLayoutParams() != null && getLayoutParams().height > 0 ? getLayoutParams().height : 0;
        setMeasuredDimension(resolveSize(w, widthSpec), resolveSize(h, heightSpec));
    }
}
