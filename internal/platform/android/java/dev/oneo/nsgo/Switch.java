package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.Configuration;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.RectF;
import android.view.Gravity;
import android.view.View;
import android.view.accessibility.AccessibilityNodeInfo;
import android.widget.CompoundButton;

/** Material 3 switch drawn with framework primitives, in the colors of the app's palette that core.SystemSwitch sends, else Material 3's baseline. */
public final class Switch extends CompoundButton implements SystemControl {
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final float density;
    private final RectF track = new RectF();
    private boolean updating, toggling;
    private boolean propDisabled, hostDisabled;
    private String size = "";
    /** The app's colors as ARGB, 0 for the baseline's. */
    private int trackColor, thumbColor, offTrackColor, offThumbColor;
    /** The listener the runtime sets, which hears the user's changes only. */
    private OnCheckedChangeListener listener;

    public Switch(Context context) {
        super(context);
        density = context.getResources().getDisplayMetrics().density;
        setGravity(Gravity.CENTER);
        setClickable(true);
        setFocusable(true);
        super.setOnCheckedChangeListener((button, checked) -> {
            invalidate();
            // The app's own setChecked is no choice of the user's: NSSwitch and UISwitch report none either.
            if (!updating && listener != null) listener.onCheckedChanged(button, checked);
        });
        setButtonDrawable(null);
        setBackground(null);
    }

    @Override
    public void setOnCheckedChangeListener(OnCheckedChangeListener l) {
        listener = l;
    }

    /** The app's state: CompoundButton's toggle, a tap's or TalkBack's, comes through here too, and stays the user's. */
    @Override
    public void setChecked(boolean checked) {
        boolean was = updating;
        updating = !toggling;
        super.setChecked(checked);
        updating = was;
        invalidate();
    }

    @Override
    public void toggle() {
        toggling = true;
        try {
            super.toggle();
        } finally {
            toggling = false;
        }
        invalidate();
    }

    public void setDisabled(boolean disabled) {
        propDisabled = disabled;
        setEnabled(!(propDisabled || hostDisabled));
    }

    @Override
    public void setHostDisabled(boolean disabled) {
        hostDisabled = disabled;
        setEnabled(!(propDisabled || hostDisabled));
    }

    public void setTrack(long argb) { trackColor = (int) argb; invalidate(); }
    public void setThumb(long argb) { thumbColor = (int) argb; invalidate(); }
    public void setOffTrack(long argb) { offTrackColor = (int) argb; invalidate(); }
    public void setOffThumb(long argb) { offThumbColor = (int) argb; invalidate(); }

    public void setSize(String value) {
        size = value == null ? "" : value;
        requestLayout();
        invalidate();
    }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int width = dp(size.equals("small") ? 44 : size.equals("large") ? 60 : 52);
        int height = dp(size.equals("small") ? 28 : size.equals("large") ? 36 : 32);
        setMeasuredDimension(resolveSize(width, widthSpec), resolveSize(height, heightSpec));
    }

    @Override
    public void onRtlPropertiesChanged(int layoutDirection) {
        super.onRtlPropertiesChanged(layoutDirection);
        invalidate();
    }

    /** Center x of the switch thumb: right when on in LTR, mirrored left when on in RTL. */
    static float thumbCenterX(float left, float trackW, float off, float thumb, boolean checked, boolean rtl) {
        float minX = left + off + thumb / 2f, maxX = left + trackW - off - thumb / 2f;
        return (checked != rtl) ? maxX : minX;
    }

    @Override
    protected void onDraw(Canvas canvas) {
        super.onDraw(canvas);
        float w = getWidth(), h = getHeight();
        float trackW = dp(size.equals("small") ? 44 : size.equals("large") ? 60 : 52);
        float trackH = dp(size.equals("small") ? 28 : size.equals("large") ? 36 : 32);
        float left = (w - trackW) / 2f, top = (h - trackH) / 2f;
        track.set(left, top, left + trackW, top + trackH);
        boolean dark = (getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK) == Configuration.UI_MODE_NIGHT_YES;
        boolean on = isChecked();
        int onTrack = trackColor != 0 ? trackColor : 0xff6750a4;
        int onThumb = thumbColor != 0 ? thumbColor : 0xffffffff;
        int outline = offThumbColor != 0 ? offThumbColor : dark ? 0xff938f99 : 0xff79747e;
        int fill = on ? onTrack : offTrackColor != 0 ? offTrackColor : dark ? 0xff36343b : 0xffe6e0e9;
        // Material 3 shows a disabled switch faded.
        int alpha = isEnabled() ? 255 : 97;
        paint.setStyle(Paint.Style.FILL);
        paint.setColor(fill);
        paint.setAlpha(paint.getAlpha() * alpha / 255);
        canvas.drawRoundRect(track, trackH / 2f, trackH / 2f, paint);
        if (!on) {
            paint.setStyle(Paint.Style.STROKE);
            paint.setStrokeWidth(dp(2));
            paint.setColor(outline);
            paint.setAlpha(paint.getAlpha() * alpha / 255);
            canvas.drawRoundRect(track, trackH / 2f, trackH / 2f, paint);
            paint.setStyle(Paint.Style.FILL);
        }
        float off = dp(8);
        float thumbSize = on ? dp(24) : dp(16);
        boolean rtl = getLayoutDirection() == View.LAYOUT_DIRECTION_RTL;
        float cx = thumbCenterX(left, trackW, off, thumbSize, on, rtl);
        paint.setColor(on ? onThumb : outline);
        paint.setAlpha(paint.getAlpha() * alpha / 255);
        canvas.drawCircle(cx, top + trackH / 2f, thumbSize / 2f, paint);
    }

    @Override
    public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
        super.onInitializeAccessibilityNodeInfo(info);
        info.setClassName("android.widget.Switch");
        info.setCheckable(true);
        info.setChecked(isChecked());
    }

    private int dp(float value) { return Math.round(value * density); }
}
