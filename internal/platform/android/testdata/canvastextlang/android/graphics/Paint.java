package android.graphics;

import java.awt.Font;
import java.awt.GraphicsEnvironment;
import java.awt.Shape;
import java.awt.font.FontRenderContext;
import java.awt.font.GlyphVector;
import java.awt.geom.Path2D;
import java.util.Arrays;
import java.util.HashSet;
import java.util.Locale;
import java.util.Set;

public class Paint {
    public static final int ANTI_ALIAS_FLAG = 1;
    public static final int FILTER_BITMAP_FLAG = 2;
    public static final int UNDERLINE_TEXT_FLAG = 8;
    public static final int STRIKE_THRU_TEXT_FLAG = 16;
    public static final int LINEAR_TEXT_FLAG = 0x40;
    public static final int SUBPIXEL_TEXT_FLAG = 0x80;
    public static final int HINTING_OFF = 0;

    public static final FontRenderContext FRC = new FontRenderContext(null, true, true);
    private static final Set<String> FAMILIES = new HashSet<>(Arrays.asList(
            GraphicsEnvironment.getLocalGraphicsEnvironment().getAvailableFontFamilyNames(Locale.ROOT)));

    public enum Style { FILL, STROKE }
    public enum Cap { BUTT, ROUND, SQUARE }
    public enum Join { MITER, ROUND, BEVEL }

    public static class FontMetrics {
        public float ascent = -12, descent = 4, top = -12, bottom = 4, leading = 0;
    }

    public static class FontMetricsInt {
        public int ascent = -12, descent = 4, top = -12, bottom = 4, leading = 0;
    }

    private float textSize = 16;
    private int color = Color.BLACK;
    private int flags;
    private Typeface typeface = Typeface.DEFAULT;
    private float letterSpacing;
    private String fontFeatureSettings;
    private String fontVariationSettings;
    /** Null for the user's locale list, which one setTextLocale narrows to its locale. */
    private Locale locale;
    private float shadowRadius, shadowDx, shadowDy;
    private int shadowColor;
    private Style style = Style.FILL;
    private float strokeWidth = 1f;
    private Cap strokeCap = Cap.BUTT;
    private Join strokeJoin = Join.MITER;
    private float strokeMiter = 10f;
    private Shader shader;
    private boolean dither;

    public Paint() {}
    public Paint(int flags) { this.flags = flags; }
    public Paint(Paint p) { set(p); }

    public void set(Paint p) {
        this.textSize = p.textSize;
        this.color = p.color;
        this.flags = p.flags;
        this.typeface = p.typeface;
        this.letterSpacing = p.letterSpacing;
        this.fontFeatureSettings = p.fontFeatureSettings;
        this.fontVariationSettings = p.fontVariationSettings;
        this.locale = p.locale;
        this.shadowRadius = p.shadowRadius;
        this.shadowDx = p.shadowDx;
        this.shadowDy = p.shadowDy;
        this.shadowColor = p.shadowColor;
        this.style = p.style;
        this.strokeWidth = p.strokeWidth;
        this.strokeCap = p.strokeCap;
        this.strokeJoin = p.strokeJoin;
        this.strokeMiter = p.strokeMiter;
        this.shader = p.shader;
        this.dither = p.dither;
    }

    /** Restores the user's locale list too, as Android's does since API 24. */
    public void reset() {
        locale = null;
        textSize = 16;
        color = Color.BLACK;
        flags = 0;
        typeface = Typeface.DEFAULT;
        letterSpacing = 0;
        fontFeatureSettings = null;
        fontVariationSettings = null;
        shadowRadius = shadowDx = shadowDy = 0;
        shadowColor = 0;
        style = Style.FILL;
        strokeWidth = 1f;
        strokeCap = Cap.BUTT;
        strokeJoin = Join.MITER;
        strokeMiter = 10f;
        shader = null;
        dither = false;
    }

    public static String pickCJKFamily(Locale loc) {
        Locale eff = loc != null ? loc : Locale.getDefault();
        String lang = eff.getLanguage().toLowerCase(Locale.ROOT);
        String script = eff.getScript().toLowerCase(Locale.ROOT);
        String country = eff.getCountry().toUpperCase(Locale.ROOT);
        String[] candidates;
        if ("ja".equals(lang)) {
            candidates = new String[] {"Noto Sans CJK JP", "Hiragino Sans", "Yu Gothic", "MS Gothic"};
        } else if ("ko".equals(lang)) {
            candidates = new String[] {"Noto Sans CJK KR", "Apple SD Gothic Neo", "Malgun Gothic"};
        } else if ("hant".equals(script) || "TW".equals(country) || "HK".equals(country) || "MO".equals(country)) {
            candidates = new String[] {"Noto Sans CJK TC", "PingFang TC", "Microsoft JhengHei"};
        } else {
            candidates = new String[] {"Noto Sans CJK SC", "PingFang SC", "Microsoft YaHei"};
        }
        for (String c : candidates) {
            if (FAMILIES.contains(c)) return c;
        }
        return Font.SANS_SERIF;
    }

    public static boolean hasDistinctJaAndZhHans() {
        String ja = pickCJKFamily(Locale.forLanguageTag("ja"));
        String zh = pickCJKFamily(Locale.forLanguageTag("zh-Hans"));
        if (ja.equals(zh)) return false;
        Font fJa = new Font(ja, Font.PLAIN, 36);
        Font fZh = new Font(zh, Font.PLAIN, 36);
        return fJa.canDisplayUpTo("骨直。") == -1 && fZh.canDisplayUpTo("骨直。") == -1;
    }

    public Font awtFont() {
        int awtStyle = Font.PLAIN;
        if (typeface != null) {
            if (typeface.weight >= 600) awtStyle |= Font.BOLD;
            if (typeface.italic) awtStyle |= Font.ITALIC;
        }
        return new Font(pickCJKFamily(locale), awtStyle, Math.max(1, Math.round(textSize))).deriveFont(textSize);
    }

    public void setAntiAlias(boolean aa) {}
    public void setDither(boolean dither) { this.dither = dither; }
    public boolean isDither() { return dither; }
    public void setFilterBitmap(boolean filter) {}
    public void setAlpha(int a) { color = (color & 0x00ffffff) | ((a & 0xff) << 24); }
    public void setTextSize(float s) { textSize = s; }
    public float getTextSize() { return textSize; }
    public void setTypeface(Typeface t) { typeface = t; }
    public Typeface getTypeface() { return typeface; }
    public void setColor(int c) { color = c; }
    public int getColor() { return color; }
    public void setFlags(int f) { flags = f; }
    public int getFlags() { return flags; }
    public void setHinting(int mode) {}
    public void setLetterSpacing(float ls) { letterSpacing = ls; }
    public void setFontFeatureSettings(String f) { fontFeatureSettings = f; }
    public String getFontFeatureSettings() { return fontFeatureSettings; }
    public boolean setFontVariationSettings(String v) { fontVariationSettings = v; return true; }
    public String getFontVariationSettings() { return fontVariationSettings; }
    public void setTextLocale(Locale l) { locale = l; }
    public Locale getTextLocale() { return locale; }
    public void setShader(Shader s) { shader = s; }
    public Shader getShader() { return shader; }
    public void setColorFilter(ColorFilter filter) {}
    public void setBlendMode(BlendMode mode) {}
    public void setXfermode(Xfermode x) {}
    public void setMaskFilter(MaskFilter maskfilter) {}
    public void setShadowLayer(float r, float dx, float dy, int c) {
        shadowRadius = r;
        shadowDx = dx;
        shadowDy = dy;
        shadowColor = c;
    }
    public void clearShadowLayer() { shadowRadius = shadowDx = shadowDy = 0; shadowColor = 0; }
    public boolean hasShadow() { return (shadowColor >>> 24) != 0 && shadowRadius > 0; }
    public int getShadowColor() { return shadowColor; }
    public float getShadowDx() { return shadowDx; }
    public float getShadowDy() { return shadowDy; }
    public void setStyle(Style s) { style = s; }
    public Style getStyle() { return style; }
    public void setStrokeWidth(float w) { strokeWidth = w; }
    public float getStrokeWidth() { return strokeWidth; }
    public void setStrokeCap(Cap c) { strokeCap = c; }
    public void setStrokeJoin(Join j) { strokeJoin = j; }
    public void setStrokeMiter(float miter) { strokeMiter = miter; }
    public void setPathEffect(PathEffect e) {}

    public void getTextPath(String text, int start, int end, float x, float y, Path path) {
        path.rewind();
        String sub = text.substring(start, end);
        if (sub.isEmpty()) return;
        GlyphVector gv = awtFont().createGlyphVector(FRC, sub);
        Shape outline = gv.getOutline(x, y);
        path.awt.append(outline, false);
    }

    public float getUnderlineThickness() { return Math.max(1f, textSize / 16f); }
    public float getUnderlinePosition() { return textSize / 8f; }
    public float getStrikeThruPosition() { return -textSize * 0.3f; }
    public FontMetrics getFontMetrics() {
        FontMetrics fm = new FontMetrics();
        getFontMetrics(fm);
        return fm;
    }
    public float getFontMetrics(FontMetrics fm) {
        fm.ascent = -textSize * 0.8f;
        fm.descent = textSize * 0.2f;
        fm.top = fm.ascent;
        fm.bottom = fm.descent;
        return fm.descent - fm.ascent;
    }
    public FontMetricsInt getFontMetricsInt() {
        FontMetricsInt fm = new FontMetricsInt();
        getFontMetricsInt(fm);
        return fm;
    }
    public int getFontMetricsInt(FontMetricsInt fm) {
        fm.ascent = -Math.round(textSize * 0.8f);
        fm.descent = Math.round(textSize * 0.2f);
        fm.top = fm.ascent;
        fm.bottom = fm.descent;
        return fm.descent - fm.ascent;
    }

    public float measureText(String text) {
        return measureText(text, 0, text.length());
    }

    public void getTextBounds(String text, int start, int end, Rect bounds) {
        bounds.set(0, -Math.round(textSize * 0.6f), Math.round(measureText(text, start, end)), 0);
    }

    /** Counts from the side the run's direction starts at, as Android's does. */
    public float getRunAdvance(CharSequence text, int start, int end, int contextStart, int contextEnd,
            boolean isRtl, int offset) {
        return measureText(text, start, offset);
    }

    public float measureText(CharSequence text, int start, int end) {
        if (end <= start) return 0f;
        String sub = text.subSequence(start, end).toString();
        return (float) awtFont().getStringBounds(sub, FRC).getWidth();
    }
}
