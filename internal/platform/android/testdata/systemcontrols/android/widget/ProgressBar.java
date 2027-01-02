package android.widget;

import android.content.Context;
import android.content.res.ColorStateList;
import android.view.View;

public class ProgressBar extends View {
    private boolean indeterminate;
    private ColorStateList tintList;

    public ProgressBar(Context context, Object attrs, int defStyleAttr) {
        super(context);
    }

    public void setIndeterminate(boolean ind) { indeterminate = ind; }
    public boolean isIndeterminate() { return indeterminate; }
    public void setIndeterminateTintList(ColorStateList list) { tintList = list; }
    public ColorStateList getIndeterminateTintList() { return tintList; }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int w = getLayoutParams() != null && getLayoutParams().width > 0 ? getLayoutParams().width : 0;
        int h = getLayoutParams() != null && getLayoutParams().height > 0 ? getLayoutParams().height : 0;
        setMeasuredDimension(resolveSize(w, widthSpec), resolveSize(h, heightSpec));
    }
}
