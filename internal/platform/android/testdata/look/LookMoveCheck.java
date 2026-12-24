package dev.oneo.nsgo;

import android.view.View;

/** Checks that a transition moves every part of a look, and that a depth taken away leaves the platform's. */
public final class LookMoveCheck {
    private static final float PLATFORM = 1280;
    private static final int[] PARTS = {Protocol.TRANSITION_TRANSFORM, Protocol.TRANSITION_BORDER, Protocol.TRANSITION_SHADOW};

    private static Look look(float x) {
        Look l = new Look();
        l.rotationX = x;
        l.rotationY = 2 * x;
        l.cameraDistance = 10 * x;
        l.originX = 3 * x;
        l.originY = 4 * x;
        l.corners = new float[] {x, 0, 2 * x, 0};
        l.outline = new Look.Outline();
        l.outline.width = x;
        l.outline.offset = x / 2;
        l.outline.color = 0xff000000 | (int) x;
        Look.Shadow s = new Look.Shadow();
        s.dx = x;
        s.dy = 2 * x;
        s.blur = 3 * x;
        s.spread = x / 2;
        s.color = 0xff000000 | (int) x;
        l.shadows = new Look.Shadow[] {s};
        l.shadowRadius = x;
        l.shadowDx = 2 * x;
        l.shadowDy = 3 * x;
        l.elevation = 4 * x;
        return l;
    }

    private static void same(String what, float[] got, float... want) {
        for (int i = 0; i < want.length; i++) {
            if (Math.abs(got[i] - want[i]) > 1) {
                throw new AssertionError(what + " is " + java.util.Arrays.toString(got) + ", want " + java.util.Arrays.toString(want));
            }
        }
    }

    private static float[] want(int part, boolean moves) {
        float[] w = part(part, look(moves ? 30 : 40));
        if (moves && part == Protocol.TRANSITION_TRANSFORM) w[2] = 2 / (1 / 200f + 1 / 400f);
        return w;
    }

    private static float depth(Look a, Look b, float t) {
        return Look.mix(a, b, t, Protocol.TRANSITION_TRANSFORM, PLATFORM).cameraDistance;
    }

    private static float[] part(int part, Look l) {
        if (part == Protocol.TRANSITION_TRANSFORM) return new float[] {l.rotationX, l.rotationY, l.cameraDistance, l.originX, l.originY};
        if (part == Protocol.TRANSITION_BORDER) {
            return new float[] {l.corners[0], l.corners[1], l.corners[2], l.outline.width, l.outline.offset, l.outline.color & 0xff};
        }
        Look.Shadow s = l.shadows[0];
        return new float[] {s.dx, s.dy, s.blur, s.spread, s.color & 0xff, l.shadowRadius, l.shadowDx, l.shadowDy, l.elevation};
    }

    public static void main(String[] args) {
        for (int moving : PARTS) {
            Look mid = Look.mix(look(20), look(40), 0.5f, moving, PLATFORM);
            for (int p : PARTS) same("part " + p + " as " + moving + " moves", part(p, mid), want(p, p == moving));
        }

        // One radius moves to a radius per corner.
        Look round = new Look();
        round.radius = 10;
        Look mid = Look.mix(round, look(40), 0.5f, Protocol.TRANSITION_BORDER, PLATFORM);
        same("a radius on its way to corners", mid.corners, 25, 5, 45, 5);

        // An outline grows from nothing, and shrinks to it.
        same("an appearing outline", new float[] {Look.mix(new Look(), look(40), 0.5f, 0, PLATFORM).outline.width}, 20);
        same("a leaving outline", new float[] {Look.mix(look(40), new Look(), 0.5f, 0, PLATFORM).outline.width}, 20);
        if (Look.mix(look(40), new Look(), 1, 0, PLATFORM).outline != null) throw new AssertionError("a gone outline stays");

        // Shadows that do not match change at once.
        Look inset = look(40);
        inset.shadows[0].inset = true;
        same("an inset shadow", new float[] {Look.mix(look(20), inset, 0.5f, 0, PLATFORM).shadows[0].blur}, 120);
        if (Look.mix(new Look(), look(40), 0.5f, 0, PLATFORM).shadows.length != 1) throw new AssertionError("a new shadow is missing");

        // A depth moves by its reciprocal, from the platform's when there is none, and never comes near 0.
        same("a depth on its way", new float[] {depth(new Look(), look(40), 0), depth(new Look(), look(40), 0.5f), depth(new Look(), look(40), 1)},
                0, 2 / (1 / PLATFORM + 1 / 400f), 400);
        same("a depth on its way out", new float[] {depth(look(40), new Look(), 0), depth(look(40), new Look(), 0.99f), depth(look(40), new Look(), 1)},
                400, 1 / (0.99f / PLATFORM + 0.01f / 400), 0);

        View v = new View();
        float platform = v.getCameraDistance();
        Box box = new Box();
        new Look().apply(v, box, false);
        same("the depth of a plain view", new float[] {v.cameraDistance}, platform);
        look(40).apply(v, box, false);
        same("a depth", new float[] {v.cameraDistance}, 400);
        look(20).apply(v, box, false);
        new Look().apply(v, box, false);
        same("the depth taken away", new float[] {v.cameraDistance}, platform);
    }
}
