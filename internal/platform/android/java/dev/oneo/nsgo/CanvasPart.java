package dev.oneo.nsgo;

import java.util.Arrays;

/** A CanvasNode's virtual accessibility node, as NsgoView decodes it from Go, and what changed in it between two drawings. Pure Java so JVM tests can check which accessibility events a redraw sends without an Android runtime. */
final class CanvasPart {
    static final int ACTION_ACTIVATE = 1;
    static final int ACTION_INCREMENT = 2;
    static final int ACTION_DECREMENT = 4;
    static final int ACTION_SCROLL = 8;
    static final int ACTION_DISMISS = 16;

    /** The node's value or value text changed. */
    static final int CHANGED_VALUE = 1;
    /** The node's checked, expanded, selected, disabled or busy state changed. */
    static final int CHANGED_STATE = 2;
    /** The node's label changed. */
    static final int CHANGED_LABEL = 4;
    /** A live node's LiveText changed, which a screen reader announces. */
    static final int CHANGED_LIVE = 8;

    final float x, y, w, h;
    final int role;
    final String id, label, hint, testID;
    final float value, min, max, step;
    final String valueText;
    final boolean selected, disabled, busy;
    final int expanded, checked, live, actions;

    CanvasPart(float x, float y, float w, float h, int role, String id, String label, String hint, String testID,
            float value, float min, float max, float step, String valueText,
            boolean selected, boolean disabled, boolean busy, int expanded, int checked, int live, int actions) {
        this.x = x;
        this.y = y;
        this.w = w;
        this.h = h;
        this.role = role;
        this.id = id != null ? id : "";
        this.label = label != null ? label : "";
        this.hint = hint != null ? hint : "";
        this.testID = testID != null ? testID : "";
        this.value = value;
        this.min = min;
        this.max = max;
        this.step = step;
        this.valueText = valueText != null ? valueText : "";
        this.selected = selected;
        this.disabled = disabled;
        this.busy = busy;
        this.expanded = expanded;
        this.checked = checked;
        this.live = live;
        this.actions = actions;
    }

    String nodeID() {
        return !id.isEmpty() ? id : testID;
    }

    boolean hasRange() {
        return max > min;
    }

    String liveText() {
        String val = valueText;
        if (val.isEmpty() && hasRange()) {
            val = Float.toString(value);
        }
        if (!label.isEmpty() && !val.isEmpty()) return label + ", " + val;
        if (!label.isEmpty()) return label;
        return val.trim();
    }

    /** Returns the index in next of the node at prevIndex in prev, matched by NodeID, or by index between unnamed nodes, or -1 when it is gone. */
    static int reconcile(CanvasPart[] prev, CanvasPart[] next, int prevIndex) {
        if (prev == null || next == null || prevIndex < 0 || prevIndex >= prev.length) return -1;
        String id = prev[prevIndex].nodeID();
        if (!id.isEmpty()) {
            for (int i = 0; i < next.length; i++) {
                if (id.equals(next[i].nodeID())) return i;
            }
            return -1;
        }
        return prevIndex < next.length && next[prevIndex].nodeID().isEmpty() ? prevIndex : -1;
    }

    /** Returns, for each node in next, its index in prev, matched as reconcile matches, or -1 for a new node. */
    static int[] previous(CanvasPart[] prev, CanvasPart[] next) {
        int[] from = new int[next.length];
        Arrays.fill(from, -1);
        if (prev == null) return from;
        for (int i = 0; i < prev.length; i++) {
            int at = reconcile(prev, next, i);
            if (at >= 0 && from[at] < 0) from[at] = i;
        }
        return from;
    }

    /** Returns the CHANGED_ flags of each node in next against its match in prev; a new node has none, as a screen reader finds it through the tree, and a live node reports only a change of its LiveText, so it is spoken once. */
    static int[] changes(CanvasPart[] prev, CanvasPart[] next) {
        int[] from = previous(prev, next);
        int[] out = new int[next.length];
        for (int i = 0; i < next.length; i++) {
            if (from[i] < 0) continue;
            CanvasPart a = prev[from[i]], b = next[i];
            if (b.live != 0) {
                if (!a.liveText().equals(b.liveText()) && !b.liveText().isEmpty()) out[i] = CHANGED_LIVE;
                continue;
            }
            if (Float.compare(a.value, b.value) != 0 || !a.valueText.equals(b.valueText)) out[i] |= CHANGED_VALUE;
            if (a.checked != b.checked || a.expanded != b.expanded || a.selected != b.selected
                    || a.disabled != b.disabled || a.busy != b.busy) {
                out[i] |= CHANGED_STATE;
            }
            if (!a.label.equals(b.label)) out[i] |= CHANGED_LABEL;
        }
        return out;
    }

    /** Reports whether next differs from prev in more than its nodes' values, states and labels: nodes added, removed or reordered, or a node's bounds, role, hint, range, actions or live setting changed, which a screen reader learns from the whole canvas's subtree. */
    static boolean structureChanged(CanvasPart[] prev, CanvasPart[] next) {
        if (prev == null || prev.length != next.length) return true;
        int[] from = previous(prev, next);
        for (int i = 0; i < next.length; i++) {
            if (from[i] != i) return true;
            CanvasPart a = prev[i], b = next[i];
            if (a.x != b.x || a.y != b.y || a.w != b.w || a.h != b.h || a.role != b.role || !a.hint.equals(b.hint)
                    || a.min != b.min || a.max != b.max || a.step != b.step || a.live != b.live
                    || a.actions != b.actions || !a.id.equals(b.id) || !a.testID.equals(b.testID)) {
                return true;
            }
        }
        return false;
    }
}
