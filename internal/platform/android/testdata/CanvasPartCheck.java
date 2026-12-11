package dev.oneo.nsgo;

import java.util.Arrays;

/** Checks which accessibility changes CanvasPart reports between two drawings of the screen-reader checklist's canvas. */
public final class CanvasPartCheck {
    private static void check(boolean cond, String msg) {
        if (!cond) throw new AssertionError(msg);
    }

    private static CanvasPart part(String id, float y, int role, String label, float value, String valueText,
            int expanded, int checked, int live) {
        return new CanvasPart(10, y, 220, 28, role, id, label, "", "", value, 0, role == 1 ? 100 : 0,
                10, valueText, false, false, false, expanded, checked, live, 0);
    }

    /** The checklist's canvas: a slider, a mixed checkbox, a collapsed disclosure, a polite score and an empty assertive alert. */
    private static CanvasPart[] mixer(float volume, int checked, int expanded, int score, String alert) {
        return new CanvasPart[] {
            part("volume", 10, 1, "Master volume", volume, (int) volume + "%", 0, 0, 0),
            part("mute", 44, 2, "Audio channels", 0, "", 0, checked, 0),
            part("menu", 78, 3, "Graphics", 0, "", expanded, 0, 0),
            part("score", 146, 4, "Score", 0, Integer.toString(score), 0, 0, 1),
            part("alert", 180, 5, alert, 0, "", 0, 0, 2),
        };
    }

    private static void expect(CanvasPart[] prev, CanvasPart[] next, int[] want, boolean structure, String what) {
        int[] got = CanvasPart.changes(prev, next);
        check(Arrays.equals(got, want), what + ": changes = " + Arrays.toString(got) + ", want " + Arrays.toString(want));
        check(CanvasPart.structureChanged(prev, next) == structure, what + ": structureChanged != " + structure);
    }

    public static void main(String[] args) {
        CanvasPart[] base = mixer(50, 3, 1, 100, "");
        expect(base, mixer(50, 3, 1, 100, ""), new int[5], false, "unchanged redraw");
        expect(base, mixer(60, 3, 1, 100, ""), new int[] {CanvasPart.CHANGED_VALUE, 0, 0, 0, 0}, false, "increment");
        expect(base, mixer(50, 2, 1, 100, ""), new int[] {0, CanvasPart.CHANGED_STATE, 0, 0, 0}, false, "check");
        expect(base, mixer(50, 3, 2, 100, ""), new int[] {0, 0, CanvasPart.CHANGED_STATE, 0, 0}, false, "expand");
        // A live node reports its new LiveText alone, never also a value change, so it is spoken once.
        expect(base, mixer(50, 3, 1, 110, ""), new int[] {0, 0, 0, CanvasPart.CHANGED_LIVE, 0}, false, "polite score");
        expect(base, mixer(50, 3, 1, 100, "Low health 100"), new int[] {0, 0, 0, 0, CanvasPart.CHANGED_LIVE}, false,
                "assertive alert");
        expect(mixer(50, 3, 1, 100, "Low health 100"), base, new int[5], false, "live text cleared");

        CanvasPart[] relabeled = mixer(50, 3, 1, 100, "");
        relabeled[2] = part("menu", 78, 3, "Display", 0, "", 1, 0, 0);
        expect(base, relabeled, new int[] {0, 0, CanvasPart.CHANGED_LABEL, 0, 0}, false, "label");

        CanvasPart[] moved = mixer(50, 3, 1, 100, "");
        moved[0] = part("volume", 20, 1, "Master volume", 50, "50%", 0, 0, 0);
        expect(base, moved, new int[5], true, "moved bounds");

        // Nodes match by NodeID across a reorder, so the changed checkbox still reports its new state.
        CanvasPart[] reordered = mixer(50, 2, 1, 100, "");
        CanvasPart first = reordered[0];
        reordered[0] = reordered[1];
        reordered[1] = first;
        expect(base, reordered, new int[] {CanvasPart.CHANGED_STATE, 0, 0, 0, 0}, true, "reorder");

        CanvasPart[] added = Arrays.copyOf(base, 6);
        added[5] = part("bonus", 248, 3, "Bonus round", 0, "", 0, 0, 0);
        expect(base, added, new int[6], true, "added node");
        expect(added, base, new int[5], true, "removed node");

        check(CanvasPart.reconcile(base, reordered, 0) == 1, "reconcile follows NodeID");
        check(CanvasPart.reconcile(added, base, 5) == -1, "reconcile drops a removed node");
        System.out.println("ok");
    }
}
