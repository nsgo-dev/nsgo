package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.ColorStateList;
import android.content.res.Configuration;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.Path;
import android.graphics.RectF;
import android.graphics.Typeface;
import android.graphics.drawable.BitmapDrawable;
import android.graphics.drawable.Drawable;
import android.graphics.drawable.GradientDrawable;
import android.text.TextUtils;
import android.util.Base64;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.View;
import android.view.accessibility.AccessibilityNodeInfo;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * core.SystemSegmented's view on Android: a Material 3 Single-Select Segmented
 * Button drawn with framework views inside a pill-shaped outlined container,
 * following the app's theme, dynamic colors and light/dark appearance.
 */
public final class SegmentedButton extends LinearLayout implements SystemControl {
    /** Hears the segment index the user chose. */
    public interface OnChangeListener {
        void onChange(int index);
    }

    private static final float MIN_HEIGHT_DP = 40f;
    private static final float MIN_SEGMENT_WIDTH_DP = 48f;
    private static final float STROKE_DP = 1f;
    private static final float ICON_DP = 18f;
    private static final float CHECK_DP = 16f;
    private static final float LABEL_SP = 14f;

    private final Paint borderPaint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final Path clipPath = new Path();
    private final RectF bounds = new RectF();

    private OnChangeListener changeListener;
    private float density;
    private JSONArray items = new JSONArray();
    private int selectedIndex = -1;
    private boolean propDisabled;
    private boolean hostDisabled;
    private boolean hasDark;
    private boolean dark;
    private int accent;
    private int selectedContainer;
    private int selectedContent;
    private int content;
    private int outline;
    private int lastSelectedFill;
    private int lastOutlineColor;

    public SegmentedButton(Context context) {
        super(context);
        density = context.getResources().getDisplayMetrics().density;
        setOrientation(HORIZONTAL);
        setWillNotDraw(false);
        borderPaint.setStyle(Paint.Style.STROKE);
    }

    public void setOnChangeListener(OnChangeListener l) {
        changeListener = l;
    }

    public void setItems(String json) {
        JSONArray next;
        try {
            next = json == null || json.isEmpty() ? new JSONArray() : new JSONArray(json);
        } catch (JSONException e) {
            next = new JSONArray();
        }
        items = next;
        rebuildSegments();
    }

    public void setSelectedIndex(int index) {
        selectedIndex = index;
        restyle();
    }

    public void setDisabled(boolean disabled) {
        propDisabled = disabled;
        updateEnabled();
    }

    @Override
    public void setHostDisabled(boolean disabled) {
        hostDisabled = disabled;
        updateEnabled();
    }

    private void updateEnabled() {
        setEnabled(!(propDisabled || hostDisabled));
        restyle();
    }

    public void setFontScale(float ignored) {
        for (int i = 0; i < getChildCount(); i++) {
            LinearLayout seg = (LinearLayout) getChildAt(i);
            TextView label = (TextView) seg.getChildAt(2);
            label.setTextSize(TypedValue.COMPLEX_UNIT_SP, LABEL_SP);
        }
        requestLayout();
    }

    public void setDark(boolean value) {
        hasDark = true;
        dark = value;
        restyle();
    }

    public void setAccent(long argb) {
        accent = (int) argb;
        restyle();
    }

    public void setSelectedContainer(long argb) {
        selectedContainer = (int) argb;
        restyle();
    }

    public void setSelectedContent(long argb) {
        selectedContent = (int) argb;
        restyle();
    }

    public void setContent(long argb) {
        content = (int) argb;
        restyle();
    }

    public void setOutline(long argb) {
        outline = (int) argb;
        restyle();
    }

    /** Returns the segment view at index for TestAgent's select-tab, or null. */
    View segmentAt(int index) {
        if (index < 0 || index >= getChildCount()) return null;
        return getChildAt(index);
    }

    int resolvedSelectedFillColor() {
        return lastSelectedFill;
    }

    int resolvedOutlineColor() {
        return lastOutlineColor;
    }

    private void rebuildSegments() {
        removeAllViews();
        for (int i = 0; i < items.length(); i++) {
            JSONObject obj = items.optJSONObject(i);
            String title = obj == null ? "" : obj.optString("title");
            String drawing = obj == null ? "" : obj.optString("drawing");
            boolean template = obj == null || obj.optBoolean("iconTemplate", true);
            boolean itemDisabled = obj != null && obj.optBoolean("disabled", false);
            addView(buildSegment(i, title, drawing, template, itemDisabled));
        }
        restyle();
        requestLayout();
    }

    private View buildSegment(int index, String title, String drawing, boolean template, boolean itemDisabled) {
        LinearLayout seg = new LinearLayout(getContext());
        seg.setOrientation(HORIZONTAL);
        seg.setGravity(Gravity.CENTER);
        seg.setPaddingRelative(dp(12), dp(8), dp(12), dp(8));
        seg.setClickable(true);
        seg.setFocusable(true);
        seg.setTag(new SegmentMeta(index, title, !drawing.isEmpty(), template, itemDisabled));

        CheckView check = new CheckView(getContext());
        check.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        check.setVisibility(GONE);
        LayoutParams checkLp = new LayoutParams(dp(CHECK_DP), dp(CHECK_DP));
        checkLp.setMarginEnd(title.isEmpty() ? 0 : dp(6));
        seg.addView(check, checkLp);

        ImageView icon = new ImageView(getContext());
        icon.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        Drawable d = decodeIcon(drawing);
        if (d != null) {
            icon.setImageDrawable(d);
            icon.setVisibility(VISIBLE);
        } else {
            icon.setVisibility(GONE);
        }
        LayoutParams iconLp = new LayoutParams(dp(ICON_DP), dp(ICON_DP));
        iconLp.setMarginEnd(title.isEmpty() ? 0 : dp(6));
        seg.addView(icon, iconLp);

        TextView label = new TextView(getContext());
        label.setText(title);
        label.setTextSize(TypedValue.COMPLEX_UNIT_SP, LABEL_SP);
        label.setTypeface(Typeface.create("sans-serif-medium", Typeface.NORMAL));
        label.setIncludeFontPadding(false);
        label.setSingleLine(true);
        label.setEllipsize(TextUtils.TruncateAt.END);
        label.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        label.setVisibility(title.isEmpty() ? GONE : VISIBLE);
        seg.addView(label, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));

        seg.setContentDescription(title);
        seg.setAccessibilityDelegate(new AccessibilityDelegate() {
            @Override
            public void onInitializeAccessibilityNodeInfo(View host, AccessibilityNodeInfo info) {
                super.onInitializeAccessibilityNodeInfo(host, info);
                boolean chosen = index == selectedIndex;
                info.setClassName("android.widget.Button");
                info.setCheckable(true);
                info.setChecked(chosen);
                info.setSelected(chosen);
                info.setEnabled(host.isEnabled());
                info.setCollectionItemInfo(AccessibilityNodeInfo.CollectionItemInfo.obtain(0, 1, index, 1, false, chosen));
            }
        });
        seg.setOnClickListener(v -> {
            if (!isEnabled() || itemDisabled) return;
            if (selectedIndex == index) return;
            selectedIndex = index;
            restyle();
            if (changeListener != null) changeListener.onChange(index);
        });
        return seg;
    }

    private Drawable decodeIcon(String drawing) {
        if (drawing == null || drawing.isEmpty()) return null;
        byte[] ops = Base64.decode(drawing, Base64.DEFAULT);
        int px = Math.max(1, dp(ICON_DP));
        Bitmap bitmap = Bitmap.createBitmap(px, px, Bitmap.Config.ARGB_8888);
        Canvas canvas = new Canvas(bitmap);
        canvas.scale(px / 24f, px / 24f);
        CanvasNode.play(canvas, 24, 24, ops);
        return new BitmapDrawable(getResources(), bitmap);
    }

    private void restyle() {
        boolean isDark = isDark();
        int onSurface = isDark ? 0xffe6e0e9 : 0xff1d1b20;
        boolean controlEnabled = !(propDisabled || hostDisabled);
        int borderCol = controlEnabled
                ? (outline != 0 ? outline : (isDark ? 0xff938f99 : 0xff79747e))
                : withAlpha(onSurface, 0x1f);
        int selBg = selectedContainer != 0
                ? selectedContainer
                : (accent != 0 ? withAlpha(accent, 0x29) : (isDark ? 0xff4a4458 : 0xffe8def8));
        int selFg = selectedContent != 0
                ? selectedContent
                : (content != 0 ? content : (isDark ? 0xffe8def8 : 0xff1d192b));
        int idleFg = content != 0 ? content : onSurface;
        int disabledFg = withAlpha(onSurface, 0x61);
        int disabledSelBg = withAlpha(onSurface, 0x1f);

        lastSelectedFill = selBg;
        lastOutlineColor = borderCol;
        borderPaint.setColor(borderCol);
        borderPaint.setStrokeWidth(Math.max(1f, dp(STROKE_DP)));

        for (int i = 0; i < getChildCount(); i++) {
            LinearLayout seg = (LinearLayout) getChildAt(i);
            SegmentMeta meta = (SegmentMeta) seg.getTag();
            boolean segEnabled = controlEnabled && !meta.disabled;
            boolean chosen = i == selectedIndex;
            seg.setEnabled(segEnabled);
            seg.setClickable(segEnabled);
            seg.setFocusable(segEnabled);
            seg.setSelected(chosen);

            int bg = chosen ? (segEnabled ? selBg : disabledSelBg) : 0;
            int fg = segEnabled ? (chosen ? selFg : idleFg) : disabledFg;

            GradientDrawable fill = new GradientDrawable();
            fill.setColor(bg);
            if (segEnabled) {
                GradientDrawable mask = new GradientDrawable();
                mask.setColor(0xffffffff);
                seg.setBackground(new Ripple(ColorStateList.valueOf(withAlpha(fg, 0x1f)), fill, mask));
            } else {
                seg.setBackground(fill);
            }

            CheckView check = (CheckView) seg.getChildAt(0);
            ImageView icon = (ImageView) seg.getChildAt(1);
            TextView label = (TextView) seg.getChildAt(2);
            boolean showCheck = chosen && !meta.title.isEmpty();
            check.setVisibility(showCheck ? VISIBLE : GONE);
            check.setColor(fg);
            icon.setVisibility(meta.hasIcon && !showCheck ? VISIBLE : GONE);
            icon.setImageTintList(meta.template || !segEnabled ? ColorStateList.valueOf(fg) : null);
            label.setTextColor(fg);
        }
        invalidate();
    }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int count = getChildCount();
        int minH = dp(MIN_HEIGHT_DP);
        if (count == 0) {
            setMeasuredDimension(resolveSize(0, widthSpec), resolveSize(minH, heightSpec));
            return;
        }
        int unspec = MeasureSpec.makeMeasureSpec(0, MeasureSpec.UNSPECIFIED);
        int maxW = dp(MIN_SEGMENT_WIDTH_DP);
        int maxH = minH;
        for (int i = 0; i < count; i++) {
            View child = getChildAt(i);
            child.measure(unspec, unspec);
            maxW = Math.max(maxW, child.getMeasuredWidth());
            maxH = Math.max(maxH, child.getMeasuredHeight());
        }
        int naturalW = maxW * count;
        int wMode = MeasureSpec.getMode(widthSpec);
        int wSize = MeasureSpec.getSize(widthSpec);
        int totalW = wMode == MeasureSpec.EXACTLY ? wSize
                : wMode == MeasureSpec.AT_MOST ? Math.min(naturalW, wSize)
                : naturalW;
        int totalH = MeasureSpec.getMode(heightSpec) == MeasureSpec.EXACTLY
                ? MeasureSpec.getSize(heightSpec)
                : resolveSize(maxH, heightSpec);

        int baseW = totalW / count;
        int rem = totalW - baseW * count;
        int hExact = MeasureSpec.makeMeasureSpec(totalH, MeasureSpec.EXACTLY);
        for (int i = 0; i < count; i++) {
            int cw = baseW + (i < rem ? 1 : 0);
            getChildAt(i).measure(MeasureSpec.makeMeasureSpec(cw, MeasureSpec.EXACTLY), hExact);
        }
        setMeasuredDimension(totalW, totalH);
    }

    @Override
    protected void dispatchDraw(Canvas canvas) {
        float w = getWidth(), h = getHeight();
        if (w <= 0 || h <= 0) {
            super.dispatchDraw(canvas);
            return;
        }
        float radius = h / 2f;
        bounds.set(0, 0, w, h);
        clipPath.reset();
        clipPath.addRoundRect(bounds, radius, radius, Path.Direction.CW);
        int save = canvas.save();
        canvas.clipPath(clipPath);
        super.dispatchDraw(canvas);
        // Vertical 1 dp dividers between adjacent segments.
        int count = getChildCount();
        for (int i = 1; i < count; i++) {
            float x = getChildAt(i).getLeft();
            if (getLayoutDirection() == LAYOUT_DIRECTION_RTL) {
                x = getChildAt(i).getRight();
            }
            canvas.drawLine(x, 0, x, h, borderPaint);
        }
        canvas.restoreToCount(save);

        // Pill outline inset by half a stroke so edges remain sharp.
        float inset = borderPaint.getStrokeWidth() / 2f;
        bounds.set(inset, inset, w - inset, h - inset);
        canvas.drawRoundRect(bounds, Math.max(0f, radius - inset), Math.max(0f, radius - inset), borderPaint);
    }

    @Override
    protected void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        density = getContext().getResources().getDisplayMetrics().density;
        rebuildSegments();
    }

    @Override
    public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
        super.onInitializeAccessibilityNodeInfo(info);
        info.setEnabled(!(propDisabled || hostDisabled));
        info.setCollectionInfo(AccessibilityNodeInfo.CollectionInfo.obtain(
                1, getChildCount(), false, AccessibilityNodeInfo.CollectionInfo.SELECTION_MODE_SINGLE));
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

    private static final class SegmentMeta {
        final int index;
        final String title;
        final boolean hasIcon;
        final boolean template;
        final boolean disabled;

        SegmentMeta(int index, String title, boolean hasIcon, boolean template, boolean disabled) {
            this.index = index;
            this.title = title;
            this.hasIcon = hasIcon;
            this.template = template;
            this.disabled = disabled;
        }
    }

    /** Crisp Material 3 leading checkmark drawn in the selected segment's content color. */
    private static final class CheckView extends View {
        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Path path = new Path();

        CheckView(Context context) {
            super(context);
            paint.setStyle(Paint.Style.STROKE);
            paint.setStrokeCap(Paint.Cap.ROUND);
            paint.setStrokeJoin(Paint.Join.ROUND);
        }

        void setColor(int color) {
            paint.setColor(color);
            invalidate();
        }

        @Override
        protected void onDraw(Canvas canvas) {
            super.onDraw(canvas);
            float w = getWidth(), h = getHeight();
            if (w <= 0 || h <= 0) return;
            paint.setStrokeWidth(Math.max(1.5f, Math.min(w, h) * 0.12f));
            path.reset();
            path.moveTo(w * 0.18f, h * 0.52f);
            path.lineTo(w * 0.40f, h * 0.74f);
            path.lineTo(w * 0.82f, h * 0.28f);
            canvas.drawPath(path, paint);
        }
    }
}
