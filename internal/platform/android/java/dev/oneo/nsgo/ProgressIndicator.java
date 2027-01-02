package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.Configuration;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.RectF;
import android.os.Build;
import android.view.View;
import android.view.accessibility.AccessibilityNodeInfo;

/**
 * core.SystemProgress's view on Android: a Material 3 Linear Progress
 * Indicator drawn with framework primitives, following the app's theme,
 * dynamic colors and light/dark appearance. Reports height alone (4 dp) when
 * measured without a width constraint so layout controls the bar's width.
 */
public final class ProgressIndicator extends View implements SystemControl {
    private static final float HEIGHT_DP = 4f;
    private static final float GAP_DP = 4f;

    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final RectF activeRect = new RectF();
    private final RectF trackRect = new RectF();

    private float density;
    private float value;
    private int tint;
    private int trackColor;
    private boolean hasDark;
    private boolean dark;
    private int lastActiveColor;
    private int lastTrackColor;

    public ProgressIndicator(Context context) {
        super(context);
        density = context.getResources().getDisplayMetrics().density;
        paint.setStyle(Paint.Style.FILL);
        setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_YES);
    }

    public void setValue(double v) {
        float clamped = (float) Math.max(0.0, Math.min(1.0, Double.isNaN(v) ? 0.0 : v));
        if (clamped == value) return;
        value = clamped;
        invalidate();
    }

    public void setTint(long argb) {
        tint = (int) argb;
        invalidate();
    }

    public void setTrack(long argb) {
        trackColor = (int) argb;
        invalidate();
    }

    public void setDark(boolean value) {
        hasDark = true;
        dark = value;
        invalidate();
    }

    float progressValue() {
        return value;
    }

    int resolvedActiveColor() {
        return lastActiveColor;
    }

    int resolvedTrackColor() {
        return lastTrackColor;
    }

    /** Start and end x of the filled active span: left-to-right in LTR, right-to-left in RTL. */
    static float[] activeSpan(float width, float progress, boolean rtl) {
        float clamped = Math.max(0f, Math.min(1f, progress));
        float len = width * clamped;
        if (rtl) {
            return new float[] {width - len, width};
        }
        return new float[] {0f, len};
    }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int height = MeasureSpec.getMode(heightSpec) == MeasureSpec.EXACTLY
                ? MeasureSpec.getSize(heightSpec)
                : resolveSize(dp(HEIGHT_DP), heightSpec);
        int width = MeasureSpec.getMode(widthSpec) == MeasureSpec.UNSPECIFIED
                ? 0
                : MeasureSpec.getSize(widthSpec);
        setMeasuredDimension(width, height);
    }

    @Override
    public void onRtlPropertiesChanged(int layoutDirection) {
        super.onRtlPropertiesChanged(layoutDirection);
        invalidate();
    }

    @Override
    protected void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        density = getContext().getResources().getDisplayMetrics().density;
        requestLayout();
        invalidate();
    }

    @Override
    protected void onDraw(Canvas canvas) {
        super.onDraw(canvas);
        float w = getWidth(), h = getHeight();
        if (w <= 0 || h <= 0) return;
        float barH = Math.min(h, Math.max(1f, dp(HEIGHT_DP)));
        float top = (h - barH) / 2f;
        float radius = barH / 2f;

        boolean isDark = isDark();
        int active = tint != 0 ? tint : (isDark ? 0xffd0bcff : 0xff6750a4);
        int track = trackColor != 0
                ? trackColor
                : (tint != 0 ? withAlpha(tint, 0x3d) : (isDark ? 0xff4a4458 : 0xffe8def8));
        lastActiveColor = active;
        lastTrackColor = track;

        boolean rtl = getLayoutDirection() == LAYOUT_DIRECTION_RTL;
        float[] span = activeSpan(w, value, rtl);
        float gap = dp(GAP_DP);

        if (value <= 0f) {
            paint.setColor(track);
            trackRect.set(0f, top, w, top + barH);
            canvas.drawRoundRect(trackRect, radius, radius, paint);
            drawStopIndicator(canvas, w, top, barH, rtl, active);
            return;
        }
        if (value >= 1f) {
            paint.setColor(active);
            activeRect.set(0f, top, w, top + barH);
            canvas.drawRoundRect(activeRect, radius, radius, paint);
            return;
        }

        // Remaining track with Material 3's 4 dp gap after the active indicator.
        float trackLeft = rtl ? 0f : span[1] + gap;
        float trackRight = rtl ? span[0] - gap : w;
        if (trackRight - trackLeft > 0f) {
            paint.setColor(track);
            trackRect.set(trackLeft, top, trackRight, top + barH);
            canvas.drawRoundRect(trackRect, radius, radius, paint);
            drawStopIndicator(canvas, w, top, barH, rtl, active);
        }

        paint.setColor(active);
        activeRect.set(span[0], top, span[1], top + barH);
        canvas.drawRoundRect(activeRect, radius, radius, paint);
    }

    private void drawStopIndicator(Canvas canvas, float width, float top, float barH, boolean rtl, int activeColor) {
        if (width < barH * 2f) return;
        float radius = barH / 2f;
        float cx = rtl ? radius : width - radius;
        paint.setColor(activeColor);
        canvas.drawCircle(cx, top + radius, radius, paint);
    }

    @Override
    public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
        super.onInitializeAccessibilityNodeInfo(info);
        info.setClassName("android.widget.ProgressBar");
        info.setRangeInfo(AccessibilityNodeInfo.RangeInfo.obtain(
                AccessibilityNodeInfo.RangeInfo.RANGE_TYPE_FLOAT, 0f, 1f, value));
        if (Build.VERSION.SDK_INT >= 30 && info.getStateDescription() == null) {
            info.setStateDescription(Math.round(value * 100f) + "%");
        }
    }

    private boolean isDark() {
        if (hasDark) return dark;
        return (getContext().getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK)
                == Configuration.UI_MODE_NIGHT_YES;
    }

    private static int withAlpha(int argb, int alpha) {
        return (argb & 0x00ffffff) | ((alpha & 0xff) << 24);
    }

    private int dp(float v) {
        return Math.round(v * density);
    }
}
