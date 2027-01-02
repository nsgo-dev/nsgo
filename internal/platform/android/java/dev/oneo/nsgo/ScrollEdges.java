package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.BlendMode;
import android.graphics.Canvas;
import android.graphics.LinearGradient;
import android.graphics.Paint;
import android.graphics.PorterDuff;
import android.graphics.PorterDuffXfermode;
import android.graphics.RecordingCanvas;
import android.graphics.RenderEffect;
import android.graphics.RenderNode;
import android.graphics.Shader;
import android.os.Build;
import android.view.View;
import android.widget.FrameLayout;

import java.util.function.Consumer;
import java.util.function.Predicate;

/**
 * Outer frame of a scroll node: holds the scroll view (VScroll, HScroll or
 * ZoomScroll) and draws its scroll edge effects over the scrolled content.
 *
 * Each side's effect shows only as far as content has scrolled under its bars
 * ({@link ScrollEdgeMath#edgeStrength}), and over a non-opaque background the
 * scroll view's {@link Scrolling.FadingDrawer} fades the content itself
 * ({@link ScrollEdgeMath#fadeStops}) in place of painting a tint overlay.
 *
 * From Android 12 (API 31) with hardware acceleration, the content is recorded
 * into a RenderNode once per frame and each active side blurs its band through
 * RenderEffect.createBlurEffect: progressive multi-level masked blurs for a
 * soft edge, or a uniform blur for a hard edge, under the smoothstep or flat
 * tint (for opaque backgrounds) and hairline. Before Android 12 (or on a
 * software canvas), it falls back to the unblurred translucent gradient scrim
 * and hairline.
 */
final class ScrollEdges extends FrameLayout {
    Predicate<android.view.MotionEvent> touchAllowed;
    /** core.PointerEvents on this scroll view node. */
    int pointerEvents;

    /** A touch going down where pointerEvents refuses it, the clip path cuts the view away, or a front sibling occludes it reaches neither it nor its children. */
    @Override
    public boolean dispatchTouchEvent(android.view.MotionEvent e) {
        int action = e.getActionMasked();
        // A touch it has still ends once the view takes no more.
        if (pointerEvents == Protocol.POINTER_EVENTS_NONE && action != android.view.MotionEvent.ACTION_CANCEL) return false;
        if (touchAllowed != null && !touchAllowed.test(e)) return false;
        if (action == android.view.MotionEvent.ACTION_DOWN || action == android.view.MotionEvent.ACTION_POINTER_DOWN) {
            int idx = e.getActionIndex();
            if (Box.cutsOut(this, e.getX(idx), e.getY(idx))) return false;
        }
        return super.dispatchTouchEvent(e);
    }

    @Override
    public boolean onInterceptTouchEvent(android.view.MotionEvent e) {
        if (pointerEvents == Protocol.POINTER_EVENTS_BOX_ONLY) return true;
        return super.onInterceptTouchEvent(e);
    }

    @Override
    public boolean onTouchEvent(android.view.MotionEvent e) {
        if (pointerEvents == Protocol.POINTER_EVENTS_NONE || pointerEvents == Protocol.POINTER_EVENTS_BOX_NONE) {
            return false;
        }
        return super.onTouchEvent(e);
    }

    private final float density;
    private final Scrolling.Config.Edge[] edges = new Scrolling.Config.Edge[4];
    private final float[] strengths = new float[4];
    private final Paint paint = new Paint(Paint.ANTI_ALIAS_FLAG);
    private final int[] rect = new int[4];
    private final float[] line = new float[4];
    private final int[] stopColors = new int[ScrollEdgeMath.SOFT_TINT_STEPS + 1];
    private final float[] stopPositions = new float[ScrollEdgeMath.SOFT_TINT_STEPS + 1];
    private final TintCache[] tintCaches = new TintCache[4];
    private boolean hasEdges;
    /** Lazily instantiated only on API 31+ so older ART runtimes never load RenderNode/RenderEffect. */
    private Hardware hardware;
    /** What NsgoView answers about backdrop filters, null until it sets it, and the state Backdrop keeps for this view, null before Android 12. */
    Backdrop.Host backdropHost;
    final Object backdropState = Backdrop.createState();
    private final Backdrop.Callbacks backdropCallbacks = new Backdrop.Callbacks() {
        @Override public void superDraw(Canvas canvas) { drawDecorated(canvas); }
        @Override public boolean drawChild(Canvas canvas, View child, long drawingTime) {
            return ScrollEdges.this.drawChild(canvas, child, drawingTime);
        }
        @Override public void superOnDrawForeground(Canvas canvas) { ScrollEdges.super.onDrawForeground(canvas); }
    };

    ScrollEdges(Context context, float density) {
        super(context);
        this.density = density;
        paint.setStyle(Paint.Style.FILL);
    }

    @Override
    public void draw(Canvas canvas) {
        if (!hasEdges && backdropHost != null && backdropHost.hasBackdropDescendant(this)) {
            Backdrop.drawContainer(this, canvas, backdropHost, backdropCallbacks, backdropState);
            return;
        }
        drawDecorated(canvas);
    }

    /** The callbacks a blur draws this view child by child with, null while its edges draw over its children. */
    Backdrop.Callbacks backdropDescent() {
        return hasEdges ? null : backdropCallbacks;
    }

    private void drawDecorated(Canvas canvas) {
        // Box keeps the outer shadows and outline outside the content clip.
        Box.decorate(canvas, this, this::drawContent);
    }

    private void drawContent(Canvas canvas) {
        if (!hasEdges || backdropHost == null || !backdropHost.hasBackdropDescendant(this)) {
            super.draw(canvas);
            return;
        }
        // The edges record the scroller in dispatchDraw, so it draws there, and a backdrop filter inside it blurs what this view and its ancestors drew.
        View scroller = null;
        for (int i = 0; i < getChildCount() && scroller == null; i++) {
            if (backdropHost.hasBackdropDescendant(getChildAt(i))) scroller = getChildAt(i);
        }
        if (scroller != null) backdropHost.setInherited(scroller, Backdrop.forwardContainerBackground(this, backdropState, scroller));
        try {
            super.draw(canvas);
        } finally {
            if (scroller != null) backdropHost.setInherited(scroller, null);
        }
    }

    boolean hasEdges() {
        return hasEdges;
    }

    /** Updates the four scroll edge effects from ItemScrollConfig. */
    void setEdges(Scrolling.Config.Edge[] next) {
        boolean changed = false;
        boolean any = false;
        for (int i = 0; i < 4; i++) {
            Scrolling.Config.Edge e = next != null ? next[i] : null;
            if (e != null && ScrollEdgeMath.band(e.effect, e.extent) <= 0f) e = null;
            if (!sameEdge(edges[i], e)) {
                edges[i] = e;
                changed = true;
                if (e == null) tintCaches[i] = null;
            }
            if (edges[i] != null) any = true;
        }
        if (!changed) return;
        hasEdges = any;
        if (hardware != null) hardware.sync(edges, hasEdges);
        invalidate();
    }

    private static boolean sameEdge(Scrolling.Config.Edge a, Scrolling.Config.Edge b) {
        if (a == b) return true;
        if (a == null || b == null) return false;
        return a.effect == b.effect && a.extent == b.extent && a.tint == b.tint && a.line == b.line;
    }

    @Override
    public void onDescendantInvalidated(View child, View target) {
        super.onDescendantInvalidated(child, target);
        if (hasEdges && child != this) invalidate();
    }

    @Override
    protected void onDetachedFromWindow() {
        super.onDetachedFromWindow();
        if (hardware != null) hardware.discard();
    }

    /** Keeps the node's own outer shadows and outline outside its Overflow clip, as NsgoView's other styled views do. */
    private void drawChildren(Canvas canvas) {
        super.dispatchDraw(canvas);
    }

    @Override
    protected void dispatchDraw(Canvas canvas) {
        int save = Box.children(canvas, this);
        drawEdges(canvas);
        if (save >= 0) canvas.restoreToCount(save);
    }

    private void readStrengths() {
        for (int i = 0; i < getChildCount(); i++) {
            View child = getChildAt(i);
            if (child instanceof Scrolling.Scroller) {
                ((Scrolling.Scroller) child).edgeStrengths(strengths);
                return;
            }
        }
        for (int i = 0; i < 4; i++) {
            strengths[i] = edges[i] != null ? 1f : 0f;
        }
    }

    /** Draws the children and, where content has scrolled under an edge, its effect. */
    private void drawEdges(Canvas canvas) {
        if (!hasEdges) {
            super.dispatchDraw(canvas);
            return;
        }
        int w = getWidth(), h = getHeight();
        if (w <= 0 || h <= 0) {
            super.dispatchDraw(canvas);
            return;
        }
        readStrengths();
        boolean anyActive = false;
        boolean anyFades = false;
        for (int side = 0; side < 4; side++) {
            Scrolling.Config.Edge e = edges[side];
            if (e != null && strengths[side] > 0f) {
                anyActive = true;
                if (ScrollEdgeMath.fadesContent(e.effect, e.extent, e.tint)) {
                    anyFades = true;
                }
            }
        }
        if (!anyActive) {
            super.dispatchDraw(canvas);
            return;
        }
        if (Build.VERSION.SDK_INT >= 31 && canvas.isHardwareAccelerated()) {
            if (hardware == null) hardware = new Hardware(density);
            hardware.record(w, h, this::drawChildren);
            int layerSave = anyFades ? canvas.saveLayer(0, 0, w, h, null) : -1;
            hardware.drawContent(canvas);
            for (int side = 0; side < 4; side++) {
                Scrolling.Config.Edge e = edges[side];
                float k = strengths[side];
                if (e == null || k <= 0f) continue;
                float bandPts = ScrollEdgeMath.band(e.effect, e.extent);
                int bandPx = Math.round(bandPts * density);
                if (bandPx <= 0) continue;
                ScrollEdgeMath.bandRect(side, w, h, bandPx, rect);
                int bL = rect[0], bT = rect[1], bR = rect[2], bB = rect[3];
                if (bR <= bL || bB <= bT) continue;
                boolean fades = ScrollEdgeMath.fadesContent(e.effect, e.extent, e.tint);
                hardware.drawSide(canvas, side, e, k, fades, w, h, bL, bT, bR, bB);
            }
            if (layerSave >= 0) canvas.restoreToCount(layerSave);
            for (int side = 0; side < 4; side++) {
                Scrolling.Config.Edge e = edges[side];
                float k = strengths[side];
                if (e == null || k <= 0f) continue;
                float bandPts = ScrollEdgeMath.band(e.effect, e.extent);
                int bandPx = Math.round(bandPts * density);
                if (bandPx <= 0) continue;
                ScrollEdgeMath.bandRect(side, w, h, bandPx, rect);
                int bL = rect[0], bT = rect[1], bR = rect[2], bB = rect[3];
                if (bR <= bL || bB <= bT) continue;
                boolean fades = ScrollEdgeMath.fadesContent(e.effect, e.extent, e.tint);
                drawSideOverlay(canvas, side, e, k, fades, bandPts, bL, bT, bR, bB,
                        ScrollEdgeMath.EDGE_TINT, ScrollEdgeMath.EDGE_TINT);
            }
            return;
        }
        super.dispatchDraw(canvas);
        for (int side = 0; side < 4; side++) {
            Scrolling.Config.Edge e = edges[side];
            float k = strengths[side];
            if (e == null || k <= 0f) continue;
            float bandPts = ScrollEdgeMath.band(e.effect, e.extent);
            int bandPx = Math.round(bandPts * density);
            if (bandPx <= 0) continue;
            ScrollEdgeMath.bandRect(side, w, h, bandPx, rect);
            int bL = rect[0], bT = rect[1], bR = rect[2], bB = rect[3];
            if (bR <= bL || bB <= bT) continue;
            boolean fades = ScrollEdgeMath.fadesContent(e.effect, e.extent, e.tint);
            drawSideOverlay(canvas, side, e, k, fades, bandPts, bL, bT, bR, bB,
                    ScrollEdgeMath.UNBLURRED_SOFT_TINT, ScrollEdgeMath.UNBLURRED_HARD_TINT);
        }
    }

    private void drawSideOverlay(Canvas canvas, int side, Scrolling.Config.Edge e, float k, boolean fades,
            float bandPts, int bL, int bT, int bR, int bB, float softMost, float hardMost) {
        if (e.effect == ScrollEdgeMath.SOFT) {
            if (fades || (e.tint >>> 24) == 0) return;
            Shader shader = softTintShader(side, e.extent, bandPts, e.tint, softMost * k, bL, bT, bR, bB);
            paint.setShader(shader);
            paint.setColor(0xff000000);
            canvas.drawRect(bL, bT, bR, bB, paint);
            paint.setShader(null);
            return;
        }
        if (e.effect == ScrollEdgeMath.HARD) {
            paint.setShader(null);
            if (!fades && (e.tint >>> 24) != 0) {
                paint.setColor(ScrollEdgeMath.withAlpha(e.tint, hardMost * k));
                canvas.drawRect(bL, bT, bR, bB, paint);
            }
            int lineColor = ScrollEdgeMath.withAlpha(e.line, k);
            if ((lineColor >>> 24) != 0) {
                float linePx = ScrollEdgeMath.HAIRLINE_WIDTH * density;
                ScrollEdgeMath.hairlineRect(side, bL, bT, bR, bB, linePx, line);
                paint.setColor(lineColor);
                canvas.drawRect(line[0], line[1], line[2], line[3], paint);
            }
        }
    }

    private Shader softTintShader(int side, float extent, float bandPts, int tint, float most,
            int bL, int bT, int bR, int bB) {
        TintCache tc = tintCaches[side];
        if (tc != null && tc.extent == extent && tc.band == bandPts && tc.tint == tint && tc.most == most
                && tc.l == bL && tc.t == bT && tc.r == bR && tc.b == bB) {
            return tc.shader;
        }
        ScrollEdgeMath.edgeLine(side, bL, bT, bR, bB, line);
        if (line[0] == line[2] && line[1] == line[3]) line[3] = line[1] + 1f;
        ScrollEdgeMath.softTintStops(extent, bandPts, tint, most, stopColors, stopPositions);
        Shader shader = new LinearGradient(line[0], line[1], line[2], line[3],
                stopColors, stopPositions, Shader.TileMode.CLAMP);
        if (tc == null) tc = tintCaches[side] = new TintCache();
        tc.extent = extent;
        tc.band = bandPts;
        tc.tint = tint;
        tc.most = most;
        tc.l = bL;
        tc.t = bT;
        tc.r = bR;
        tc.b = bB;
        tc.shader = shader;
        return shader;
    }

    private static final class TintCache {
        float extent, band, most;
        int tint, l, t, r, b;
        Shader shader;
    }

    /**
     * API 31+ GPU-accelerated RenderNode + RenderEffect blur implementation,
     * isolated into its own class so API 28-30 never resolve RenderNode or
     * RenderEffect.
     */
    private static final class Hardware {
        private final float density;
        private RenderNode contentNode;
        private final SideBlur[] sides = new SideBlur[4];
        private final int[] cap = new int[4];
        private final float[] maskLine = new float[4];
        private final Paint erasePaint = new Paint();
        private final Paint clearPaint = new Paint();

        Hardware(float density) {
            this.density = density;
            erasePaint.setXfermode(new PorterDuffXfermode(PorterDuff.Mode.DST_OUT));
            clearPaint.setXfermode(new PorterDuffXfermode(PorterDuff.Mode.CLEAR));
        }

        void sync(Scrolling.Config.Edge[] edges, boolean hasEdges) {
            for (int i = 0; i < 4; i++) {
                if (edges[i] == null && sides[i] != null) {
                    sides[i].discard();
                    sides[i] = null;
                }
            }
            if (!hasEdges && contentNode != null) {
                contentNode.discardDisplayList();
                contentNode = null;
            }
        }

        void discard() {
            for (int i = 0; i < 4; i++) {
                if (sides[i] != null) {
                    sides[i].discard();
                    sides[i] = null;
                }
            }
            if (contentNode != null) {
                contentNode.discardDisplayList();
                contentNode = null;
            }
        }

        void record(int w, int h, Consumer<Canvas> drawChildren) {
            if (contentNode == null) {
                contentNode = new RenderNode("nsgo-scroll-content");
            }
            contentNode.setPosition(0, 0, w, h);
            contentNode.setClipToBounds(true);
            RecordingCanvas rec = contentNode.beginRecording(w, h);
            drawChildren.accept(rec);
            contentNode.endRecording();
        }

        void drawContent(Canvas canvas) {
            if (contentNode != null) canvas.drawRenderNode(contentNode);
        }

        void drawSide(Canvas canvas, int side, Scrolling.Config.Edge e, float k, boolean fades,
                int w, int h, int bL, int bT, int bR, int bB) {
            int effectiveBandPx = (side == ScrollEdgeMath.SIDE_TOP || side == ScrollEdgeMath.SIDE_BOTTOM)
                    ? (bB - bT) : (bR - bL);
            if (effectiveBandPx <= 0) return;

            SideBlur sb = sides[side];
            if (sb == null || sb.effect != e.effect || sb.w != w || sb.h != h || sb.bandPx != effectiveBandPx) {
                if (sb != null) sb.discard();
                sb = buildSide(side, e.effect, w, h, effectiveBandPx);
                sides[side] = sb;
            }
            if (sb == null || sb.nodes.length == 0) return;
            applyStrength(sb, k);

            int save = canvas.save();
            canvas.clipRect(bL, bT, bR, bB);
            if (fades && e.effect == ScrollEdgeMath.HARD) {
                canvas.drawRect(bL, bT, bR, bB, clearPaint);
            }
            for (int i = 0; i < sb.nodes.length; i++) {
                RenderNode node = sb.nodes[i];
                if (node == null) continue;
                int capL = sb.capL[i], capT = sb.capT[i], capW = sb.capW[i], capH = sb.capH[i];
                if (fades && e.effect == ScrollEdgeMath.SOFT && sb.masks[i] != null) {
                    int es = canvas.save();
                    canvas.translate(capL, capT);
                    erasePaint.setShader(sb.masks[i]);
                    canvas.drawRect(0, 0, capW, capH, erasePaint);
                    erasePaint.setShader(null);
                    canvas.restoreToCount(es);
                }
                RecordingCanvas lrec = node.beginRecording(capW, capH);
                if (!fades && (e.tint >>> 24) != 0) lrec.drawColor(e.tint);
                lrec.translate(-capL, -capT);
                lrec.drawRenderNode(contentNode);
                node.endRecording();
                canvas.drawRenderNode(node);
            }
            canvas.restoreToCount(save);
        }

        private void applyStrength(SideBlur sb, float k) {
            if (sb.strength == k) return;
            sb.strength = k;
            if (sb.effect == ScrollEdgeMath.SOFT) {
                ScrollEdgeMath.Level[] levels = ScrollEdgeMath.softLevels();
                for (int i = 0; i < sb.nodes.length && i < levels.length; i++) {
                    RenderNode node = sb.nodes[i];
                    if (node == null) continue;
                    float r = levels[i].total * k * density;
                    if (r > 0f) {
                        RenderEffect blur = RenderEffect.createBlurEffect(r, r, Shader.TileMode.CLAMP);
                        node.setRenderEffect(RenderEffect.createBlendModeEffect(blur, sb.maskEffects[i], BlendMode.DST_IN));
                    } else {
                        node.setRenderEffect(sb.maskEffects[i]);
                    }
                }
                return;
            }
            if (sb.effect == ScrollEdgeMath.HARD && sb.nodes[0] != null) {
                float r = ScrollEdgeMath.HARD_BLUR * k * density;
                sb.nodes[0].setRenderEffect(r > 0f ? RenderEffect.createBlurEffect(r, r, Shader.TileMode.CLAMP) : null);
            }
        }

        private SideBlur buildSide(int side, int effect, int w, int h, int bandPx) {
            if (effect == ScrollEdgeMath.SOFT) {
                ScrollEdgeMath.Level[] levels = ScrollEdgeMath.softLevels();
                SideBlur sb = new SideBlur(effect, w, h, bandPx, levels.length);
                for (int i = 0; i < levels.length; i++) {
                    ScrollEdgeMath.Level l = levels[i];
                    float r = l.total * density;
                    if (r <= 0f) continue;
                    int margin = ScrollEdgeMath.blurMarginPx(r);
                    ScrollEdgeMath.captureRect(side, w, h, bandPx, margin, cap);
                    int capL = cap[0], capT = cap[1], capW = cap[2] - cap[0], capH = cap[3] - cap[1];
                    if (capW <= 0 || capH <= 0) continue;
                    ScrollEdgeMath.levelMaskLine(side, capW, capH, bandPx, l.full, l.gone, maskLine);
                    if (maskLine[0] == maskLine[2] && maskLine[1] == maskLine[3]) maskLine[3] = maskLine[1] + 1f;
                    LinearGradient mask = new LinearGradient(
                            maskLine[0], maskLine[1], maskLine[2], maskLine[3],
                            0xff000000, 0x00000000, Shader.TileMode.CLAMP);
                    RenderEffect maskEffect = RenderEffect.createShaderEffect(mask);
                    RenderNode node = new RenderNode("nsgo-scroll-edge-soft-" + side + "-" + i);
                    node.setPosition(capL, capT, capL + capW, capT + capH);
                    node.setClipToBounds(true);
                    sb.nodes[i] = node;
                    sb.masks[i] = mask;
                    sb.maskEffects[i] = maskEffect;
                    sb.capL[i] = capL;
                    sb.capT[i] = capT;
                    sb.capW[i] = capW;
                    sb.capH[i] = capH;
                }
                return sb;
            }
            if (effect == ScrollEdgeMath.HARD) {
                float r = ScrollEdgeMath.HARD_BLUR * density;
                if (r <= 0f) return null;
                int margin = ScrollEdgeMath.blurMarginPx(r);
                ScrollEdgeMath.captureRect(side, w, h, bandPx, margin, cap);
                int capL = cap[0], capT = cap[1], capW = cap[2] - cap[0], capH = cap[3] - cap[1];
                if (capW <= 0 || capH <= 0) return null;
                SideBlur sb = new SideBlur(effect, w, h, bandPx, 1);
                RenderNode node = new RenderNode("nsgo-scroll-edge-hard-" + side);
                node.setPosition(capL, capT, capL + capW, capT + capH);
                node.setClipToBounds(true);
                sb.nodes[0] = node;
                sb.capL[0] = capL;
                sb.capT[0] = capT;
                sb.capW[0] = capW;
                sb.capH[0] = capH;
                return sb;
            }
            return null;
        }

        private static final class SideBlur {
            final int effect, w, h, bandPx;
            float strength = -1f;
            final RenderNode[] nodes;
            final LinearGradient[] masks;
            final RenderEffect[] maskEffects;
            final int[] capL, capT, capW, capH;

            SideBlur(int effect, int w, int h, int bandPx, int count) {
                this.effect = effect;
                this.w = w;
                this.h = h;
                this.bandPx = bandPx;
                this.nodes = new RenderNode[count];
                this.masks = new LinearGradient[count];
                this.maskEffects = new RenderEffect[count];
                this.capL = new int[count];
                this.capT = new int[count];
                this.capW = new int[count];
                this.capH = new int[count];
            }

            void discard() {
                for (int i = 0; i < nodes.length; i++) {
                    if (nodes[i] != null) {
                        nodes[i].discardDisplayList();
                        nodes[i] = null;
                    }
                    masks[i] = null;
                    maskEffects[i] = null;
                }
            }
        }
    }
}
