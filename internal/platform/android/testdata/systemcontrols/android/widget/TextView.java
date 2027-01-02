package android.widget;

import android.content.Context;
import android.graphics.Typeface;
import android.text.TextUtils;
import android.util.TypedValue;
import android.view.View;

public class TextView extends View {
    private CharSequence text = "";
    private float textSizePx = 14f;
    private int textColor;
    private Typeface typeface;

    public TextView(Context context) { super(context); }

    public void setText(CharSequence t) { text = t == null ? "" : t; requestLayout(); }
    public CharSequence getText() { return text; }
    public void setTextColor(int c) { textColor = c; }
    public int getTextColor() { return textColor; }
    public void setTypeface(Typeface tf) { typeface = tf; }
    public Typeface getTypeface() { return typeface; }
    public void setIncludeFontPadding(boolean include) {}
    public void setSingleLine(boolean single) {}
    public void setEllipsize(TextUtils.TruncateAt where) {}

    public void setTextSize(int unit, float size) {
        if (unit == TypedValue.COMPLEX_UNIT_SP) {
            textSizePx = size * getResources().getDisplayMetrics().scaledDensity;
        } else if (unit == TypedValue.COMPLEX_UNIT_DIP) {
            textSizePx = size * getResources().getDisplayMetrics().density;
        } else {
            textSizePx = size;
        }
        requestLayout();
    }

    public float getTextSize() { return textSizePx; }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int w = Math.round(text.length() * textSizePx * 0.55f);
        int h = Math.round(textSizePx * 1.2f);
        setMeasuredDimension(resolveSize(w, widthSpec), resolveSize(h, heightSpec));
    }
}
