package android.graphics;

/** Keeps the last blur's radius. */
public final class RenderEffect {
    public final float blur;

    private RenderEffect(float blur) { this.blur = blur; }

    private static float of(RenderEffect e) { return e == null ? 0 : e.blur; }

    public static RenderEffect createColorFilterEffect(ColorFilter filter) { return new RenderEffect(0); }
    public static RenderEffect createColorFilterEffect(ColorFilter filter, RenderEffect input) { return new RenderEffect(of(input)); }
    public static RenderEffect createBlurEffect(float rx, float ry, Shader.TileMode mode) { return new RenderEffect(rx); }
    public static RenderEffect createBlurEffect(float rx, float ry, RenderEffect input, Shader.TileMode mode) { return new RenderEffect(rx); }
    public static RenderEffect createChainEffect(RenderEffect outer, RenderEffect inner) { return new RenderEffect(Math.max(of(outer), of(inner))); }
    public static RenderEffect createOffsetEffect(float x, float y) { return new RenderEffect(0); }
    public static RenderEffect createOffsetEffect(float x, float y, RenderEffect input) { return new RenderEffect(of(input)); }
    public static RenderEffect createBlendModeEffect(RenderEffect dst, RenderEffect src, BlendMode mode) { return new RenderEffect(Math.max(of(dst), of(src))); }
}
