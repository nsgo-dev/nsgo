package dev.oneo.nsgo;

import android.graphics.Canvas;
import android.graphics.Paint;
import android.view.View;

/** Verifies that Box and Look ask Android for the borders, shadows and blurs other platforms draw. */
public final class BoxStyleCheck {
    private static final int BLACK = 0xff000000, RED = 0xffff0000;

    private static void check(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    private static View view(Look look) {
        View view = new View();
        view.width = view.height = 100;
        Box box = new Box();
        view.background = box;
        look.apply(view, box, false);
        return view;
    }

    /** What view draws: its background, a mark of its content's, then what goes over it. */
    private static Canvas draw(View view) {
        Canvas canvas = new Canvas();
        int save = Box.begin(canvas, view);
        Box box = (Box) view.background;
        box.setBounds(0, 0, view.width, view.height);
        box.draw(canvas);
        canvas.drawPaint(new Paint());
        Box.end(canvas, view, save);
        return canvas;
    }

    private static int content(Canvas canvas) {
        for (int i = 0; i < canvas.draws.size(); i++) if ("paint".equals(canvas.draws.get(i).kind)) return i;
        throw new AssertionError("no content");
    }

    private static void borderOverContent(boolean clip, float radius) {
        Look look = new Look();
        look.background = RED;
        look.border = 4;
        look.borderColor = BLACK;
        look.radius = radius;
        View view = view(look);
        ((Box) view.background).clip = clip;
        Canvas canvas = draw(view);
        int content = content(canvas), fills = 0, borders = 0;
        for (int i = 0; i < canvas.draws.size(); i++) {
            Canvas.Draw d = canvas.draws.get(i);
            if (d.color == RED && d.style == Paint.Style.FILL) {
                fills++;
                check(i < content, "the fill is over the content");
            }
            if (d.style == Paint.Style.STROKE) {
                borders++;
                check(i > content, "the border is under the content");
            }
        }
        check(fills == 1 && borders == 1, "drew " + fills + " fills and " + borders + " borders");
    }

    private static Look sides(int style, int top, int bottom, float topWidth, float radius) {
        Look l = new Look();
        l.sides = true;
        l.borders = new float[] {topWidth, topWidth, 4, topWidth};
        l.borderColors = new int[] {top, top, bottom, top};
        l.borderStyle = style;
        l.radius = radius;
        return l;
    }

    private static void dashedSides(int style) {
        int shown = 0;
        for (Canvas.Draw d : draw(view(sides(style, BLACK, BLACK, 0, 0))).draws) {
            if (d.style != Paint.Style.STROKE) continue;
            shown++;
            check(d.hasPathEffect && d.strokeWidth == 4 && d.minY == 98, "the bottom's dashes run from " + d.minY + ", want 98");
        }
        check(shown == 1, "a bottom border drew " + shown + " lines");
        // Each side has its own width and color, on rounded boxes too.
        for (float radius : new float[] {0, 20}) {
            shown = 0;
            for (Canvas.Draw d : draw(view(sides(style, RED, BLACK, 2, radius))).draws) {
                if (d.style != Paint.Style.STROKE) continue;
                shown++;
                check(d.color == RED ? d.strokeWidth == 2 : d.strokeWidth == 4, "a side has another's width");
            }
            check(shown == 4, "four sides drew " + shown + " lines");
        }
        shown = 0;
        for (Canvas.Draw d : draw(view(sides(style, 0, BLACK, 4, 0))).draws) if (d.style == Paint.Style.STROKE) shown++;
        check(shown == 1, "the bottom's dashes under clear sides drew " + shown + " lines");
    }

    private static Look shadow() {
        Look l = new Look();
        l.shadowColor = BLACK;
        l.shadowRadius = 8;
        l.shadowDy = 12;
        return l;
    }

    private static void shadows() {
        Look look = shadow();
        look.background = RED;
        View view = view(look);
        check(view.elevation == 0, "a shadow raises the view by " + view.elevation + " among its siblings");
        boolean cast = false;
        for (Canvas.Draw d : draw(view).draws) cast |= d.hasMaskFilter && d.color == BLACK && d.minY == 12;
        check(cast, "no shadow at its offset under a filled box");
        check(view.effect == null, "a filled box casts its content's shadow too");
        // Without a fill, the shadow is of what the view draws.
        view = view(shadow());
        check(view.effect != null && deviates(view.effect.blur, 8), "no shadow of the content of a view without a fill");
        for (Canvas.Draw d : draw(view).draws) check(!d.hasMaskFilter, "a view without a fill casts its box's shadow");
        look = new Look();
        look.elevation = 6;
        check(view(look).elevation == 6, "the view's own elevation is lost");
    }

    /** Whether radius gives Android's blurs a standard deviation of sigma. */
    private static boolean deviates(float radius, float sigma) {
        return Math.abs(0.57735f * radius + 0.5f - sigma) < 0.01f;
    }

    public static void main(String[] args) {
        for (float radius : new float[] {0, 10}) {
            borderOverContent(false, radius);
            borderOverContent(true, radius);
        }
        dashedSides(Protocol.BORDER_DASHED);
        dashedSides(Protocol.BORDER_DOTTED);
        shadows();
        Look look = new Look();
        look.blur = 20;
        check(deviates(view(look).effect.blur, 20), "Blur's amount is not its standard deviation");
        check(Look.blurRadius(0) == 0, "no blur has a radius");
        System.out.println("ok");
    }
}
