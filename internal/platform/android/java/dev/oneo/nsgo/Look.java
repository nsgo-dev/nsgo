package dev.oneo.nsgo;

import android.graphics.BlendMode;
import android.graphics.ColorMatrix;
import android.graphics.ColorMatrixColorFilter;
import android.graphics.Paint;
import android.graphics.PorterDuff;
import android.graphics.PorterDuffColorFilter;
import android.graphics.RenderEffect;
import android.graphics.Shader;
import android.os.Build;
import android.view.View;

/**
 * The animatable part of what an ItemViewStyle draws, in pixels and ARGB:
 * what a transition moves from and to.
 */
final class Look {
    int background, borderColor, shadowColor;
    float radius, border, opacity = 1, shadowRadius, shadowDx, shadowDy;
    /** The view's own elevation, by which Android casts its shadow and orders it among its siblings. */
    float elevation;
    float translateX, translateY, scaleX = 1, scaleY = 1, rotation;
    /**
     * The style's own Scale, ScaleX and ScaleY, 0 when unset, which
     * scaleX and scaleY combine as core.Transform.Scales does: animated
     * scales combine with them again.
     */
    float rawScale, rawScaleX, rawScaleY;
    /**
     * Each side's border width and color (top, right, bottom, left), set
     * when they differ; otherwise every side is border and borderColor.
     */
    boolean sides;
    float[] borders = new float[4];
    int[] borderColors = new int[4];
    /** Each corner's radius (top left, top right, bottom right, bottom left), null when radius rounds them all. */
    float[] corners;
    boolean continuous;
    int borderStyle;
    Outline outline;
    Shadow[] shadows = {};
    Box.Gradient[] gradients = {};
    /** `maskImage`: draws the view (outer shadows, body, children and outline) masked by this gradient's alpha; null for none. */
    Box.Gradient mask;
    /** `backgroundClip: "text"`: the background and gradients paint in a text's glyphs, not its box. */
    boolean clipText;
    /** Turns out of the plane, the depth they are seen from and where they act, from the center. */
    float rotationX, rotationY, cameraDistance, originX, originY;
    boolean backfaceHidden;
    /** The depth the children's turns are seen from, 0 for none. */
    float childPerspective;
    /** A color matrix of the filters (4×5, offsets from 0 to 1), null for none, and their blur. */
    float[] colorMatrix;
    float blur;
    /** The filters' drop shadow, in pixels, null for none: drawn from Android 12. */
    Shadow dropShadow;
    /** The blend mode, as driver.BlendMode numbers them. */
    int blend;
    /**
     * The clip path (driver.ClipPath): how far its top, right, bottom and left edges move in, in pixels, then as
     * fractions of the box's height or width, then its corners' radii in pixels (top left, top right, bottom right,
     * bottom left); null for none.
     */
    float[] clipPath;

    /** One box shadow, in pixels. */
    static final class Shadow {
        float dx, dy, blur, spread;
        int color;
        boolean inset;
    }

    /** An outline, in pixels. */
    static final class Outline {
        float width, offset;
        int color, style;
    }

    Look copy() {
        Look l = new Look();
        l.copyFrom(this);
        return l;
    }

    /** Copies every field of src into this look without allocating border arrays. */
    void copyFrom(Look src) {
        background = src.background;
        borderColor = src.borderColor;
        shadowColor = src.shadowColor;
        radius = src.radius;
        border = src.border;
        opacity = src.opacity;
        shadowRadius = src.shadowRadius;
        shadowDx = src.shadowDx;
        shadowDy = src.shadowDy;
        elevation = src.elevation;
        translateX = src.translateX;
        translateY = src.translateY;
        scaleX = src.scaleX;
        scaleY = src.scaleY;
        rotation = src.rotation;
        rawScale = src.rawScale;
        rawScaleX = src.rawScaleX;
        rawScaleY = src.rawScaleY;
        sides = src.sides;
        System.arraycopy(src.borders, 0, borders, 0, 4);
        System.arraycopy(src.borderColors, 0, borderColors, 0, 4);
        corners = src.corners;
        continuous = src.continuous;
        borderStyle = src.borderStyle;
        outline = src.outline;
        shadows = src.shadows;
        gradients = src.gradients;
        mask = src.mask;
        clipText = src.clipText;
        rotationX = src.rotationX;
        rotationY = src.rotationY;
        cameraDistance = src.cameraDistance;
        originX = src.originX;
        originY = src.originY;
        backfaceHidden = src.backfaceHidden;
        childPerspective = src.childPerspective;
        colorMatrix = src.colorMatrix;
        blur = src.blur;
        dropShadow = src.dropShadow;
        blend = src.blend;
        clipPath = src.clipPath;
    }

    /** Whether this look and o draw the same Box background, border, shadows, gradients and outline. */
    boolean sameBox(Look o) {
        if (o == this) return true;
        if (o == null || background != o.background || borderColor != o.borderColor
                || radius != o.radius || border != o.border || sides != o.sides
                || continuous != o.continuous || borderStyle != o.borderStyle) {
            return false;
        }
        if (sides) {
            for (int i = 0; i < 4; i++) {
                if (borders[i] != o.borders[i] || borderColors[i] != o.borderColors[i]) return false;
            }
        }
        if (corners != o.corners && !java.util.Arrays.equals(corners, o.corners)) return false;
        if (outline != o.outline) {
            if (outline == null || o.outline == null
                    || outline.width != o.outline.width || outline.offset != o.outline.offset
                    || outline.color != o.outline.color || outline.style != o.outline.style) {
                return false;
            }
        }
        if (!sameShadow(boxShadow(), o.boxShadow())) return false;
        if (shadows != o.shadows && (shadows.length != 0 || o.shadows.length != 0)) return false;
        if (gradients != o.gradients && (gradients.length != 0 || o.gradients.length != 0)) return false;
        if (mask != o.mask && !sameGradient(mask, o.mask)) return false;
        if (clipText != o.clipText) return false;
        return clipPath == o.clipPath || java.util.Arrays.equals(clipPath, o.clipPath);
    }

    /** Whether a clip path or a mask cuts what the view draws. */
    boolean cuts() {
        return clipPath != null || mask != null;
    }

    /** Whether this look and o apply the same RenderEffect / hardware-layer filter and blend mode. */
    boolean sameEffects(Look o) {
        if (o == this) return true;
        if (o == null || blur != o.blur || blend != o.blend) return false;
        if (colorMatrix != o.colorMatrix && !java.util.Arrays.equals(colorMatrix, o.colorMatrix)) return false;
        return sameShadow(dropShadow, o.dropShadow) && sameShadow(contentShadow(), o.contentShadow());
    }

    private static boolean sameShadow(Shadow a, Shadow b) {
        return a == b || a != null && b != null && a.dx == b.dx && a.dy == b.dy && a.blur == b.blur
                && a.spread == b.spread && a.color == b.color && a.inset == b.inset;
    }

    /** The shadow of shadowColor, null for none: of the box when the view has a fill, else of what it draws. */
    private Shadow styleShadow(boolean box) {
        if ((shadowColor >>> 24) == 0 || shadowRadius <= 0 && shadowDx == 0 && shadowDy == 0) return null;
        if (box != ((background >>> 24) != 0 || gradients.length > 0)) return null;
        Shadow s = new Shadow();
        s.dx = shadowDx;
        s.dy = shadowDy;
        s.blur = 2 * Math.max(shadowRadius, 0);
        s.color = shadowColor;
        return s;
    }

    Shadow boxShadow() {
        return styleShadow(true);
    }

    Shadow contentShadow() {
        return styleShadow(false);
    }

    /**
     * The look t of the way from a to b for the properties in mask (all
     * when 0), and b's for the rest. Corner radius moves with the border.
     * A look without a depth is seen from platformDepth.
     */
    static Look mix(Look a, Look b, float t, int mask, float platformDepth) {
        Look l = b.copy();
        if (has(mask, Protocol.TRANSITION_OPACITY)) l.opacity = Math.max(0, Math.min(1, mix(a.opacity, b.opacity, t)));
        if (has(mask, Protocol.TRANSITION_BACKGROUND)) l.background = mix(a.background, b.background, t);
        if (has(mask, Protocol.TRANSITION_BORDER)) {
            l.borderColor = mix(a.borderColor, b.borderColor, t);
            l.border = snapWidth(mix(a.border, b.border, t));
            l.radius = Math.max(0, mix(a.radius, b.radius, t));
            // A look with one border moves as one with it on every side.
            l.sides = a.sides || b.sides;
            for (int i = 0; i < 4; i++) {
                l.borders[i] = snapWidth(mix(a.side(i), b.side(i), t));
                l.borderColors[i] = mix(a.sideColor(i), b.sideColor(i), t);
            }
            // A look with one radius moves as one with it at every corner.
            if (a.corners != null || b.corners != null) {
                l.radius = 0;
                l.corners = new float[4];
                for (int i = 0; i < 4; i++) l.corners[i] = Math.max(0, mix(a.corner(i), b.corner(i), t));
            }
            if (a.outline != null || b.outline != null) l.outline = mix(a.outline, b.outline, t);
        }
        if (has(mask, Protocol.TRANSITION_SHADOW)) {
            // Box shadows move layer by layer when the layers match.
            if (a.shadows.length == b.shadows.length && b.shadows.length > 0) {
                l.shadows = new Shadow[b.shadows.length];
                for (int i = 0; i < l.shadows.length; i++) l.shadows[i] = mix(a.shadows[i], b.shadows[i], t);
            }
            l.shadowColor = mix(a.shadowColor, b.shadowColor, t);
            l.shadowRadius = Math.max(0, mix(a.shadowRadius, b.shadowRadius, t));
            l.shadowDx = mix(a.shadowDx, b.shadowDx, t);
            l.shadowDy = mix(a.shadowDy, b.shadowDy, t);
            l.elevation = Math.max(0, mix(a.elevation, b.elevation, t));
        }
        if (has(mask, Protocol.TRANSITION_TRANSFORM)) {
            l.translateX = mix(a.translateX, b.translateX, t);
            l.translateY = mix(a.translateY, b.translateY, t);
            l.scaleX = mix(a.scaleX, b.scaleX, t);
            l.scaleY = mix(a.scaleY, b.scaleY, t);
            l.rotation = mix(a.rotation, b.rotation, t);
            l.rotationX = mix(a.rotationX, b.rotationX, t);
            l.rotationY = mix(a.rotationY, b.rotationY, t);
            l.cameraDistance = mixDepth(a.cameraDistance, b.cameraDistance, t, platformDepth);
            l.originX = mix(a.originX, b.originX, t);
            l.originY = mix(a.originY, b.originY, t);
        }
        // Only a blur, or none, moves its radius; other filters change at once.
        if (has(mask, Protocol.TRANSITION_FILTER) && a.colorMatrix == null && b.colorMatrix == null
                && a.dropShadow == null && b.dropShadow == null) {
            l.blur = Math.max(0, mix(a.blur, b.blur, t));
        }
        // To or from none, the clip path changes at once.
        if (has(mask, Protocol.TRANSITION_CLIP_PATH) && a.clipPath != null && b.clipPath != null
                && !java.util.Arrays.equals(a.clipPath, b.clipPath)) {
            float[] c = new float[12];
            for (int i = 0; i < 12; i++) c[i] = mix(a.clipPath[i], b.clipPath[i], t);
            for (int i = 8; i < 12; i++) c[i] = Math.max(0, c[i]);
            l.clipPath = c;
        }
        return l;
    }

    /**
     * The depth t of the way from a to b, 0 for none: by their reciprocals, how strongly they bend a view, as
     * driver.MixStyles does, since depths near 0 on the way to or from none would throw the view out of shape.
     */
    private static float mixDepth(float a, float b, float t, float none) {
        if (a == b || t == 0) return a;
        if (t == 1) return b;
        float bend = mix(1 / (a > 0 ? a : none), 1 / (b > 0 ? b : none), t);
        return bend > 0 ? 1 / bend : 0;
    }

    /** The outline t of the way from a to b, either null for none, which grows from or shrinks to nothing in the other's style. */
    private static Outline mix(Outline a, Outline b, float t) {
        Outline none = new Outline(), o = new Outline();
        o.style = (b != null ? b : a).style;
        if (a == null) a = none;
        if (b == null) b = none;
        o.width = snapWidth(mix(a.width, b.width, t));
        o.offset = mix(a.offset, b.offset, t);
        o.color = mix(a.color, b.color, t);
        return o.width > 0 ? o : null;
    }

    /** The box shadow t of the way from a to b, or b when only one of them is inset. */
    private static Shadow mix(Shadow a, Shadow b, float t) {
        if (a.inset != b.inset) return b;
        Shadow s = new Shadow();
        s.dx = mix(a.dx, b.dx, t);
        s.dy = mix(a.dy, b.dy, t);
        s.blur = Math.max(0, mix(a.blur, b.blur, t));
        s.spread = mix(a.spread, b.spread, t);
        s.color = mix(a.color, b.color, t);
        s.inset = b.inset;
        return s;
    }

    /**
     * Draws the look on view through its background. View transforms
     * scale, then rotate, then translate around the center, as core's do,
     * and touches follow them. Only properties that changed since the last
     * apply on bg are written, so transform-only frames avoid invalidating
     * the background drawable or resetting RenderEffects. fading tells
     * whether the view's opacity is moving, such as in a transition.
     */
    void apply(View view, Box bg, boolean fading) {
        if (!bg.sameLook(this)) {
            Look prior = bg.applied();
            bg.decorate(this);
            // A text's own draw paints the clipped background: redraw it when
            // that background, its gradients or the clip flag change.
            if (view instanceof TextNode && (clipText || (prior != null && prior.clipText))) {
                view.invalidate();
            }
        }
        // A view below full opacity with an overlapping render is drawn through a layer of its bounds, which cuts off the shadows and outline it draws outside them. While its opacity moves, fade each of its draws instead; at a steady opacity keep the layer, which fades the view and its children as one, as other platforms do.
        boolean flat = fading && bg.drawsOutside();
        if (flat != bg.flattened) {
            bg.flattened = flat;
            view.forceHasOverlappingRendering(!flat && view.hasOverlappingRendering());
            view.invalidate();
        }
        Look prev = bg.applied();
        boolean away = backfaceHidden && Math.cos(Math.toRadians(rotationX)) * Math.cos(Math.toRadians(rotationY)) < 0;
        float alpha = away ? 0 : opacity;
        if (prev == null || alpha != bg.appliedAlpha()) view.setAlpha(alpha);
        if (prev == null || elevation != prev.elevation) view.setElevation(elevation);
        if (prev == null || translateX != prev.translateX) view.setTranslationX(translateX);
        if (prev == null || translateY != prev.translateY) view.setTranslationY(translateY);
        if (prev == null || scaleX != prev.scaleX) view.setScaleX(scaleX);
        if (prev == null || scaleY != prev.scaleY) view.setScaleY(scaleY);
        if (prev == null || rotation != prev.rotation) view.setRotation(rotation);
        if (prev == null || rotationX != prev.rotationX) view.setRotationX(rotationX);
        if (prev == null || rotationY != prev.rotationY) view.setRotationY(rotationY);
        if (prev == null ? cameraDistance > 0 : cameraDistance != prev.cameraDistance) {
            // Without a depth of its own again, the view goes back to the platform's.
            float platform = bg.platformDepth(view);
            view.setCameraDistance(cameraDistance > 0 ? cameraDistance : platform);
        }
        if (originX != 0 || originY != 0) {
            view.setPivotX(view.getWidth() / 2f + originX);
            view.setPivotY(view.getHeight() / 2f + originY);
        } else if (view.isPivotSet()) {
            view.resetPivot();
        }
        if (prev == null || !sameEffects(prev) || cuts() != prev.cuts()) effects(view, bg);
        bg.recordApplied(this, alpha);
    }

    /**
     * Gives the view its filters and blend mode: RenderEffects from
     * Android 12, else a layer whose paint takes the color matrix and the
     * blend mode, without the blur. What a clip path or a mask cuts, bg
     * filters before it cuts.
     */
    private void effects(View view, Box bg) {
        ColorMatrixColorFilter filter = null;
        if (colorMatrix != null) {
            float[] m = colorMatrix.clone();
            // Android's offsets are from 0 to 255.
            for (int i = 4; i < 20; i += 5) m[i] *= 255;
            filter = new ColorMatrixColorFilter(new ColorMatrix(m));
        }
        if (Build.VERSION.SDK_INT >= 31) {
            RenderEffect effect = null;
            // The first of the filters, as it is of what the view draws.
            Shadow content = contentShadow();
            if (content != null) effect = dropShadow(null, content);
            if (filter != null) {
                effect = effect == null ? RenderEffect.createColorFilterEffect(filter)
                        : RenderEffect.createColorFilterEffect(filter, effect);
            }
            float radius = blurRadius(blur);
            if (radius > 0) {
                RenderEffect b = RenderEffect.createBlurEffect(radius, radius, Shader.TileMode.DECAL);
                effect = effect == null ? b : RenderEffect.createChainEffect(b, effect);
            }
            if (dropShadow != null && (dropShadow.color >>> 24) != 0) effect = dropShadow(effect, dropShadow);
            boolean inside = effect != null && cuts();
            bg.filterInside(view, inside ? effect : null);
            view.setRenderEffect(inside ? null : effect);
            filter = null;
        }
        if (filter == null && blend == 0) {
            if (view.getLayerType() != View.LAYER_TYPE_NONE) view.setLayerType(View.LAYER_TYPE_NONE, null);
            return;
        }
        Paint paint = new Paint();
        paint.setColorFilter(filter);
        if (blend != 0 && Build.VERSION.SDK_INT >= 29) paint.setBlendMode(BLENDS[Math.min(blend, BLENDS.length - 1)]);
        view.setLayerType(View.LAYER_TYPE_HARDWARE, paint);
    }

    /**
     * The view's drawing through effect, then under it its shadow s: what
     * it draws in s's color, blurred as a box shadow's blur, offset.
     */
    private static RenderEffect dropShadow(RenderEffect effect, Shadow s) {
        RenderEffect drawn = effect != null ? effect : RenderEffect.createOffsetEffect(0, 0);
        RenderEffect shadow = RenderEffect.createColorFilterEffect(
                new PorterDuffColorFilter(s.color, PorterDuff.Mode.SRC_IN), drawn);
        float radius = blurRadius(s.blur / 2);
        if (radius > 0) shadow = RenderEffect.createBlurEffect(radius, radius, shadow, Shader.TileMode.DECAL);
        shadow = RenderEffect.createOffsetEffect(s.dx, s.dy, shadow);
        return RenderEffect.createBlendModeEffect(shadow, drawn, BlendMode.SRC_OVER);
    }

    /** The radius Android's blurs, RenderEffect's and mask filters', take for a standard deviation of sigma, CSS's measure: theirs is 0.577 radius + 0.5. */
    static float blurRadius(float sigma) {
        return Math.max(0, (sigma - 0.5f) / 0.57735f);
    }

    /** Android's blend modes in driver.BlendMode's order, normal first. */
    private static final BlendMode[] BLENDS = Build.VERSION.SDK_INT >= 29 ? new BlendMode[] {
        BlendMode.SRC_OVER, BlendMode.MULTIPLY, BlendMode.SCREEN, BlendMode.OVERLAY, BlendMode.DARKEN,
        BlendMode.LIGHTEN, BlendMode.COLOR_DODGE, BlendMode.COLOR_BURN, BlendMode.HARD_LIGHT, BlendMode.SOFT_LIGHT,
        BlendMode.DIFFERENCE, BlendMode.EXCLUSION, BlendMode.HUE, BlendMode.SATURATION, BlendMode.COLOR,
        BlendMode.LUMINOSITY, BlendMode.PLUS,
    } : null;

    /** Sets scaleX and scaleY from the raw scales, as core.Transform.Scales. */
    void combineScales() {
        float[] xy = scales(rawScale, rawScaleX, rawScaleY);
        scaleX = xy[0];
        scaleY = xy[1];
    }

    private static float[] scales(float s, float sx, float sy) {
        float x = 1, y = 1;
        if (s != 0) x = y = s;
        if (sx != 0) x = sx;
        if (sy != 0) y = sy;
        return new float[] {x, y};
    }

    /**
     * The look with an animator's bound values in place of its own, as
     * core.AnimatedValues.Apply: points become pixels at density.
     */
    Look animated(Animator.Values v, float density) {
        Look l = new Look();
        animatedInto(l, v, density);
        return l;
    }

    /** Writes this look with v applied into l, reusing l without allocating. */
    void animatedInto(Look l, Animator.Values v, float density) {
        l.copyFrom(this);
        if (v.has(Animator.PROP_OPACITY)) l.opacity = v.opacity;
        if (v.has(Animator.PROP_TRANSLATE_X)) l.translateX = v.translateX * density;
        if (v.has(Animator.PROP_TRANSLATE_Y)) l.translateY = v.translateY * density;
        boolean s = v.has(Animator.PROP_SCALE), sx = v.has(Animator.PROP_SCALE_X), sy = v.has(Animator.PROP_SCALE_Y);
        if (s || sx || sy) {
            float sc = s ? v.scale : rawScale;
            float scx = sx ? v.scaleX : rawScaleX;
            float scy = sy ? v.scaleY : rawScaleY;
            float x = 1, y = 1;
            if (sc != 0) x = y = sc;
            if (scx != 0) x = scx;
            if (scy != 0) y = scy;
            l.scaleX = x;
            l.scaleY = y;
        }
        if (v.has(Animator.PROP_ROTATE)) l.rotation = v.rotate;
        if (v.has(Animator.PROP_BACKGROUND)) l.background = Text.argb(v.background);
        if (v.has(Animator.PROP_BORDER_COLOR)) {
            l.borderColor = Text.argb(v.borderColor);
            if (l.sides) java.util.Arrays.fill(l.borderColors, l.borderColor);
        }
        if (v.has(Animator.PROP_SHADOW_COLOR)) l.shadowColor = Text.argb(v.shadowColor);
        if (v.has(Animator.PROP_SHADOW_RADIUS)) l.shadowRadius = v.shadowRadius * density;
        if (v.has(Animator.PROP_SHADOW_OPACITY)) {
            int a = Math.round(((l.shadowColor >>> 24) & 0xff) * Math.max(0, Math.min(1, v.shadowOpacity)));
            l.shadowColor = (l.shadowColor & 0x00ffffff) | (a << 24);
        }
        if (v.has(Animator.PROP_ROTATE_X)) l.rotationX = v.rotateX;
        if (v.has(Animator.PROP_ROTATE_Y)) l.rotationY = v.rotateY;
    }

    /** Side i's border width and color, whether or not the sides differ. */
    float side(int i) {
        return sides ? borders[i] : border;
    }

    /** Corner i's radius, whether or not the corners differ. */
    float corner(int i) {
        return corners != null ? corners[i] : radius;
    }

    int sideColor(int i) {
        return sides ? borderColors[i] : borderColor;
    }

    /** Whether any corner is rounded, as driver.ViewStyle.Rounded. */
    boolean rounded() {
        if (corners != null) {
            return corners[0] > 0 || corners[1] > 0 || corners[2] > 0 || corners[3] > 0;
        }
        return radius > 0;
    }

    /** Whether a rounded box stops its fill under a uniform solid border, as driver.ViewStyle.Rim: visible fill and border with at least one opaque, no per-side borders, no dashes or dots, and no gradients. */
    boolean hasRim() {
        int bgAlpha = background >>> 24, borderAlpha = borderColor >>> 24;
        return rounded() && border > 0 && !sides && borderAlpha != 0 && bgAlpha != 0
                && (bgAlpha == 0xff || borderAlpha == 0xff)
                && borderStyle != Protocol.BORDER_DASHED && borderStyle != Protocol.BORDER_DOTTED
                && gradients.length == 0 && !clipText;
    }

    /** The border color composited over the background for a rim, as driver.ViewStyle.Rim. */
    int rimColor() {
        return over(borderColor, background);
    }

    /** How far the fill stops inside the outer edge under a rim, as driver.ViewStyle.Rim. */
    float rimInset() {
        return border * 3 / 4;
    }

    /** Composites ARGB color top over opaque ARGB color under, as driver.Color.Over. */
    static int over(int top, int under) {
        int a = top >>> 24;
        int r = (((top >>> 16) & 0xff) * a + ((under >>> 16) & 0xff) * (255 - a) + 127) / 255;
        int g = (((top >>> 8) & 0xff) * a + ((under >>> 8) & 0xff) * (255 - a) + 127) / 255;
        int b = ((top & 0xff) * a + (under & 0xff) * (255 - a) + 127) / 255;
        return 0xff000000 | (r << 16) | (g << 8) | b;
    }

    /**
     * A border or outline width snapped to whole device pixels, as browsers
     * paint them (CSS Values 4, "snap as a border width"): 0 stays 0, under
     * one pixel becomes one pixel, otherwise rounded down. The epsilon keeps
     * n / density dp at n px despite float rounding.
     */
    static float snapWidth(float px) {
        if (!(px > 0)) return 0;
        return Math.max(1f, (float) Math.floor(px + 1e-3f));
    }

    private static boolean sameGradient(Box.Gradient a, Box.Gradient b) {
        if (a == b) return true;
        if (a == null || b == null) return false;
        return a.kind == b.kind && a.x0 == b.x0 && a.y0 == b.y0 && a.x1 == b.x1 && a.y1 == b.y1
                && a.cx == b.cx && a.cy == b.cy && a.rx == b.rx && a.ry == b.ry && a.angle == b.angle
                && java.util.Arrays.equals(a.offsets, b.offsets)
                && java.util.Arrays.equals(a.colors, b.colors);
    }

    static boolean has(int mask, int property) {
        return mask == 0 || (mask & property) != 0;
    }

    private static float mix(float a, float b, float t) {
        return a + (b - a) * t;
    }

    /** Mixes two ARGB colors channel by channel, clamped for curves that overshoot. */
    private static int mix(int a, int b, float t) {
        int c = 0;
        for (int shift = 0; shift < 32; shift += 8) {
            int x = (a >>> shift) & 0xff, y = (b >>> shift) & 0xff;
            c |= Math.max(0, Math.min(255, Math.round(x + (y - x) * t))) << shift;
        }
        return c;
    }
}
