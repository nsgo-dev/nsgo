package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.ColorStateList;
import android.content.res.Configuration;
import android.content.res.Resources;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.Paint;
import android.graphics.Path;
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
import android.widget.ProgressBar;
import android.widget.TextView;

/**
 * core.SystemButton's view on Android: a Material 3 Filled ("prominent"),
 * Filled Tonal ("glass") or Text ("plain") button drawn with framework views,
 * following the app's theme, dynamic colors and light/dark appearance. Native
 * components build it by reflection, so its constructor, setters, command and
 * listener are public.
 */
public final class SystemButton extends LinearLayout implements SystemControl {
    /** Hears presses on an enabled, non-busy button. */
    public interface OnPressListener {
        void onPress();
    }

    private final ImageView iconView;
    private final ProgressBar busyView;
    private final TextView labelView;
    private final ChevronView chevronView;
    private final GradientDrawable fillDrawable;
    private final GradientDrawable maskDrawable;

    private OnPressListener pressListener;
    private float density;
    private String title = "";
    private String variant = "glass";
    private String size = "";
    private String symbol = "";
    private String iconDrawing = "";
    private boolean iconTemplate = true;
    private int tint;
    private int onTint;
    private int container;
    private int onContainer;
    private boolean hasDark;
    private boolean dark;
    private boolean propDisabled;
    private boolean hostDisabled;
    private boolean busy;
    private boolean popUp;
    private boolean alignStart;
    private boolean flushEnd;
    private boolean semibold;
    private int lastFillColor;
    private int lastForegroundColor;

    public SystemButton(Context context) {
        super(context);
        density = context.getResources().getDisplayMetrics().density;
        setOrientation(HORIZONTAL);
        setGravity(Gravity.CENTER);
        setClickable(true);
        setFocusable(true);
        setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_YES);

        fillDrawable = new GradientDrawable();
        fillDrawable.setShape(GradientDrawable.RECTANGLE);
        maskDrawable = new GradientDrawable();
        maskDrawable.setShape(GradientDrawable.RECTANGLE);
        maskDrawable.setColor(0xffffffff);

        iconView = new ImageView(context);
        iconView.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        iconView.setVisibility(GONE);
        addView(iconView, new LayoutParams(dp(18), dp(18)));

        busyView = new ProgressBar(context, null, android.R.attr.progressBarStyleSmall);
        busyView.setIndeterminate(true);
        busyView.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        busyView.setVisibility(GONE);
        addView(busyView, new LayoutParams(dp(18), dp(18)));

        labelView = new TextView(context);
        labelView.setIncludeFontPadding(false);
        labelView.setSingleLine(true);
        labelView.setEllipsize(TextUtils.TruncateAt.END);
        labelView.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        labelView.setVisibility(GONE);
        addView(labelView, new LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT));

        chevronView = new ChevronView(context);
        chevronView.setImportantForAccessibility(IMPORTANT_FOR_ACCESSIBILITY_NO);
        chevronView.setVisibility(GONE);
        addView(chevronView, new LayoutParams(dp(18), dp(18)));

        setOnClickListener(v -> {
            if (!busy && isEnabled() && pressListener != null) {
                pressListener.onPress();
            }
        });
        applyLayoutProps();
        restyle();
    }

    public void setOnPressListener(OnPressListener l) {
        pressListener = l;
    }

    public void setTitle(String value) {
        title = value == null ? "" : value;
        labelView.setText(title);
        labelView.setVisibility(title.isEmpty() ? GONE : VISIBLE);
        applyLayoutProps();
        restyle();
    }

    public void setVariant(String value) {
        variant = value == null || value.isEmpty() ? "glass" : value;
        applyLayoutProps();
        restyle();
    }

    public void setSize(String value) {
        size = value == null ? "" : value;
        applyLayoutProps();
        updateIconDrawable();
        restyle();
    }

    public void setSymbol(String value) {
        symbol = value == null ? "" : value;
        updateIconDrawable();
        applyLayoutProps();
        restyle();
    }

    public void setIconDrawing(String value) {
        iconDrawing = value == null ? "" : value;
        updateIconDrawable();
        applyLayoutProps();
        restyle();
    }

    public void setIconTemplate(boolean value) {
        iconTemplate = value;
        restyle();
    }

    public void setTint(long argb) {
        tint = (int) argb;
        restyle();
    }

    public void setOnTint(long argb) {
        onTint = (int) argb;
        restyle();
    }

    public void setContainer(long argb) {
        container = (int) argb;
        restyle();
    }

    public void setOnContainer(long argb) {
        onContainer = (int) argb;
        restyle();
    }

    public void setDark(boolean value) {
        hasDark = true;
        dark = value;
        restyle();
    }

    public void setDisabled(boolean value) {
        propDisabled = value;
        updateEnabled();
    }

    @Override
    public void setHostDisabled(boolean value) {
        hostDisabled = value;
        updateEnabled();
    }

    private void updateEnabled() {
        boolean on = !(propDisabled || hostDisabled);
        setEnabled(on);
        setClickable(on);
        setFocusable(on);
        restyle();
    }

    public void setBusy(boolean value) {
        busy = value;
        applyLayoutProps();
        restyle();
    }

    public void setPopUp(boolean value) {
        popUp = value;
        chevronView.setVisibility(popUp ? VISIBLE : GONE);
        applyLayoutProps();
        restyle();
    }

    public void setAlignStart(boolean value) {
        alignStart = value;
        setGravity(alignStart ? (Gravity.CENTER_VERTICAL | Gravity.START) : Gravity.CENTER);
        requestLayout();
    }

    public void setFlushEnd(boolean value) {
        flushEnd = value;
        applyLayoutProps();
    }

    public void setSemibold(boolean value) {
        semibold = value;
        applyTypography();
        requestLayout();
    }

    public void setFontScale(float ignored) {
        applyTypography();
        requestLayout();
    }

    /** Activates the button as a press does (core.Ref.Command("activate")). */
    public void activate() {
        if (isEnabled() && !busy) {
            performClick();
        }
    }

    /** Last resolved container fill ARGB color, for tests. */
    int resolvedFillColor() {
        return lastFillColor;
    }

    /** Last resolved foreground ARGB color, for tests. */
    int resolvedForegroundColor() {
        return lastForegroundColor;
    }

    @Override
    protected void onSizeChanged(int w, int h, int oldw, int oldh) {
        super.onSizeChanged(w, h, oldw, oldh);
        float radius = h > 0 ? h / 2f : dp(minHeightDp()) / 2f;
        fillDrawable.setCornerRadius(radius);
        maskDrawable.setCornerRadius(radius);
    }

    @Override
    protected void onMeasure(int widthSpec, int heightSpec) {
        int minH = dp(minHeightDp());
        int minW = title.isEmpty() && !popUp ? minH : dp(48);
        setMinimumHeight(minH);
        setMinimumWidth(minW);
        super.onMeasure(widthSpec, heightSpec);
        int w = Math.max(getMeasuredWidth(), minW);
        int h = Math.max(getMeasuredHeight(), minH);
        setMeasuredDimension(resolveSize(w, widthSpec), resolveSize(h, heightSpec));
    }

    @Override
    protected void onConfigurationChanged(Configuration newConfig) {
        super.onConfigurationChanged(newConfig);
        density = getContext().getResources().getDisplayMetrics().density;
        applyLayoutProps();
        updateIconDrawable();
        restyle();
    }

    @Override
    public void onInitializeAccessibilityNodeInfo(AccessibilityNodeInfo info) {
        super.onInitializeAccessibilityNodeInfo(info);
        info.setClassName("android.widget.Button");
        info.setEnabled(isEnabled());
        info.setClickable(isEnabled() && !busy);
        if (getContentDescription() == null && !title.isEmpty()) {
            info.setText(title);
        }
    }

    private float minHeightDp() {
        if ("small".equals(size)) return 32f;
        if ("large".equals(size)) return 48f;
        return 40f;
    }

    private float iconSizeDp() {
        if ("small".equals(size)) return 16f;
        if ("large".equals(size)) return 20f;
        return 18f;
    }

    private void applyTypography() {
        float sp = "small".equals(size) ? 13f : "large".equals(size) ? 15f : 14f;
        labelView.setTextSize(TypedValue.COMPLEX_UNIT_SP, sp);
        labelView.setTypeface(semibold
                ? Typeface.create(Typeface.SANS_SERIF, 600, false)
                : Typeface.create("sans-serif-medium", Typeface.NORMAL));
    }

    private void applyLayoutProps() {
        applyTypography();
        boolean hasIcon = iconView.getDrawable() != null;
        boolean hasLeading = busy || hasIcon;
        busyView.setVisibility(busy ? VISIBLE : GONE);
        iconView.setVisibility(!busy && hasIcon ? VISIBLE : GONE);

        int iconPx = dp(iconSizeDp());
        int gapPx = title.isEmpty() ? 0 : dp(8);
        LayoutParams iconLp = (LayoutParams) iconView.getLayoutParams();
        iconLp.width = iconPx;
        iconLp.height = iconPx;
        iconLp.setMarginEnd(gapPx);
        iconView.setLayoutParams(iconLp);

        LayoutParams busyLp = (LayoutParams) busyView.getLayoutParams();
        busyLp.width = iconPx;
        busyLp.height = iconPx;
        busyLp.setMarginEnd(gapPx);
        busyView.setLayoutParams(busyLp);

        int chevronPx = dp(18);
        LayoutParams chevronLp = (LayoutParams) chevronView.getLayoutParams();
        chevronLp.width = chevronPx;
        chevronLp.height = chevronPx;
        chevronLp.setMarginStart(title.isEmpty() && !hasLeading ? 0 : dp(4));
        chevronView.setLayoutParams(chevronLp);

        int padStart, padEnd, padVert;
        if (title.isEmpty() && !popUp) {
            padStart = 0;
            padEnd = 0;
            padVert = 0;
        } else if ("plain".equals(variant)) {
            padStart = dp(12);
            padEnd = flushEnd ? 0 : dp(12);
            padVert = dp(6);
        } else {
            boolean small = "small".equals(size);
            padStart = dp(hasLeading ? (small ? 12 : 16) : (small ? 16 : 24));
            padEnd = dp(popUp ? (small ? 12 : 16) : (small ? 16 : 24));
            padVert = dp(small ? 6 : 8);
        }
        setPaddingRelative(padStart, padVert, padEnd, padVert);
        setGravity(alignStart ? (Gravity.CENTER_VERTICAL | Gravity.START) : Gravity.CENTER);
        requestLayout();
    }

    private void updateIconDrawable() {
        Drawable d = drawable(symbol);
        if (d == null && !iconDrawing.isEmpty()) {
            byte[] ops = Base64.decode(iconDrawing, Base64.DEFAULT);
            int px = Math.max(1, dp(iconSizeDp()));
            Bitmap bitmap = Bitmap.createBitmap(px, px, Bitmap.Config.ARGB_8888);
            Canvas canvas = new Canvas(bitmap);
            canvas.scale(px / 24f, px / 24f);
            CanvasNode.play(canvas, 24, 24, ops);
            d = new BitmapDrawable(getResources(), bitmap);
        }
        iconView.setImageDrawable(d != null ? d.mutate() : null);
    }

    private void restyle() {
        boolean isDark = isDark();
        int onSurface = isDark ? 0xffe6e0e9 : 0xff1d1b20;
        int fill;
        int fg;
        if (!isEnabled()) {
            fill = "plain".equals(variant) ? 0 : withAlpha(onSurface, 0x1f);
            fg = withAlpha(onSurface, 0x61);
        } else if ("prominent".equals(variant)) {
            fill = tint != 0 ? tint : (isDark ? 0xffd0bcff : 0xff6750a4);
            fg = onTint != 0 ? onTint : (isDark ? 0xff381e72 : 0xffffffff);
        } else if ("plain".equals(variant)) {
            fill = 0;
            fg = tint != 0 ? tint : (isDark ? 0xffd0bcff : 0xff6750a4);
        } else {
            fill = container != 0 ? container : (isDark ? 0xff4a4458 : 0xffe8def8);
            fg = onContainer != 0 ? onContainer : (tint != 0 ? tint : (isDark ? 0xffe8def8 : 0xff1d192b));
        }
        lastFillColor = fill;
        lastForegroundColor = fg;

        float radius = getHeight() > 0 ? getHeight() / 2f : dp(minHeightDp()) / 2f;
        fillDrawable.setColor(fill);
        fillDrawable.setCornerRadius(radius);
        maskDrawable.setCornerRadius(radius);
        if (isEnabled()) {
            setBackground(new Ripple(ColorStateList.valueOf(withAlpha(fg, 0x1f)), fillDrawable, maskDrawable));
        } else {
            setBackground(fillDrawable);
        }

        labelView.setTextColor(fg);
        ColorStateList tintList = ColorStateList.valueOf(fg);
        iconView.setImageTintList(iconTemplate || !isEnabled() ? tintList : null);
        busyView.setIndeterminateTintList(tintList);
        chevronView.setColor(fg);
        invalidate();
    }

    private Drawable drawable(String name) {
        if (name == null || name.isEmpty()) return null;
        Resources res = getContext().getResources();
        int id;
        if (name.startsWith("android:")) {
            res = Resources.getSystem();
            id = res.getIdentifier(name.substring(8), "drawable", "android");
        } else {
            id = res.getIdentifier(name, "drawable", getContext().getPackageName());
        }
        if (id == 0) return null;
        try {
            return res.getDrawable(id, null);
        } catch (Resources.NotFoundException e) {
            return null;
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

    /** Crisp Material 3 pop-up dropdown chevron drawn in the button's foreground color. */
    private static final class ChevronView extends View {
        private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
        private final Path path = new Path();

        ChevronView(Context context) {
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
            paint.setStrokeWidth(Math.max(1.5f, Math.min(w, h) * 0.1f));
            path.reset();
            path.moveTo(w * 0.30f, h * 0.38f);
            path.lineTo(w * 0.50f, h * 0.22f);
            path.lineTo(w * 0.70f, h * 0.38f);
            path.moveTo(w * 0.30f, h * 0.62f);
            path.lineTo(w * 0.50f, h * 0.78f);
            path.lineTo(w * 0.70f, h * 0.62f);
            canvas.drawPath(path, paint);
        }
    }
}
