package dev.oneo.nsgo;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.Intent;
import android.content.pm.ActivityInfo;
import android.content.pm.PackageManager;
import android.content.pm.ResolveInfo;
import android.content.res.TypedArray;
import android.graphics.Rect;
import android.graphics.drawable.Drawable;
import android.text.Layout;
import android.view.ActionMode;
import android.view.Menu;
import android.view.MenuItem;
import android.view.MotionEvent;
import android.view.View;
import android.view.ViewGroup;
import android.widget.FrameLayout;
import android.widget.ImageView;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;

/**
 * A selection across the texts of a selection area (a view with
 * SelectionArea, or a selectable text outside one), as Android's text
 * views select: a long press selects a word and shows the system's
 * handles and its floating toolbar with Copy and Select all; the handles
 * move the ends, and a tap elsewhere clears it. It follows the model of
 * internal/driver/selection.go, on the UI thread, with Android's word
 * boundaries (BreakIterator). Points are in the host view's pixels, and
 * the texts' boxes in the area's, so what is around the area may move,
 * scale and turn it.
 */
final class Selection {
    /** A place in the area's texts: a text by its index, and a UTF-16 offset. */
    static final class Position {
        final int text, offset;

        Position(int text, int offset) {
            this.text = text;
            this.offset = offset;
        }

        boolean before(Position o) {
            return text < o.text || text == o.text && offset < o.offset;
        }
    }

    /** Receives selection changes: the text selected and the box of the texts it touches, in the area's pixels; empty text and zero size for no selection. */
    interface Listener {
        void onSelectionChange(String text, int x, int y, int width, int height);
    }

    /** Maps points between the host view and one in it. */
    interface Places {
        /** The point x, y of view in the host. */
        float[] toHost(View view, float x, float y);

        /** The host's point x, y in view, or null when a transform leaves view no area. */
        float[] fromHost(View view, float x, float y);
    }

    private final ViewGroup host;
    private final Places places;
    final View area;
    private final Listener listener;
    /** The area's texts in document order, and their content boxes in the area. */
    private final List<TextNode> texts = new ArrayList<>();
    private final List<Rect> boxes = new ArrayList<>();
    private Position start, end;
    /** The texts the ends are in, to find them again after a batch. */
    private TextNode startText, endText;
    private final ImageView[] handles = new ImageView[2];
    /** Which of the theme's handles each shows, 0 the left one and 1 the right, and the color it is tinted. */
    private final int[] shape = new int[2], tint = new int[2];
    /** Whether a drag moves the start. */
    private boolean movesStart;
    private ActionMode toolbar;
    private final int[] hostAt = new int[2];
    /** The extent (in area pixels) and text last reported. */
    private int toldX, toldY, toldWidth, toldHeight;
    private String toldText = "";

    Selection(ViewGroup host, View area, Listener listener, Places places) {
        this.host = host;
        this.area = area;
        this.listener = listener;
        this.places = places;
    }

    /** Lists the area's texts again, with their boxes in it. */
    private void list() {
        texts.clear();
        boxes.clear();
        walk(area);
    }

    /** The box in the area, or in the host with inHost, around the content of t. */
    private Rect box(TextNode t, boolean inHost) {
        float left = Float.MAX_VALUE, top = Float.MAX_VALUE, right = -Float.MAX_VALUE, bottom = -Float.MAX_VALUE;
        int w = t.layout().getWidth(), h = t.layout().getHeight();
        for (int corner = 0; corner < 4; corner++) {
            float[] p = places.toHost(t, t.textX() + (corner % 2) * w, t.textY() + (corner / 2) * h);
            if (!inHost) p = places.fromHost(area, p[0], p[1]);
            if (p == null) return new Rect(0, 0, 0, 0);
            left = Math.min(left, p[0]);
            top = Math.min(top, p[1]);
            right = Math.max(right, p[0]);
            bottom = Math.max(bottom, p[1]);
        }
        return new Rect(Math.round(left), Math.round(top), Math.round(right), Math.round(bottom));
    }

    private void walk(View v) {
        if (v.getVisibility() != View.VISIBLE) return;
        if (v instanceof TextNode) {
            TextNode t = (TextNode) v;
            if (t.selectable != Protocol.SELECTABLE_OFF && t.layout() != null) {
                texts.add(t);
                boxes.add(box(t, false));
            }
            return;
        }
        if (v instanceof ViewGroup) {
            ViewGroup g = (ViewGroup) v;
            for (int i = 0; i < g.getChildCount(); i++) walk(g.getChildAt(i));
        }
    }

    private CharSequence content(int i) {
        return texts.get(i).layout().getText();
    }

    private boolean continues(int i) {
        return i > 0 && i < texts.size() && texts.get(i).continuesText;
    }

    private boolean continuesFrom(int prev, int cur) {
        if (prev < 0 || cur <= prev) return false;
        for (int j = prev + 1; j <= cur; j++) {
            if (!continues(j)) return false;
        }
        return true;
    }

    private static boolean isTrailingLineSpace(CharSequence c, int from) {
        if (from >= c.length()) return false;
        for (int i = from; i < c.length(); i++) {
            char ch = c.charAt(i);
            if (!Character.isWhitespace(ch) || ch == '\n') return false;
        }
        return true;
    }

    /** The offset nearest the host's point x, y in text i, clamped into it. */
    private int offsetAt(int i, float x, float y) {
        TextNode t = texts.get(i);
        Layout l = t.layout();
        float[] p = places.fromHost(t, x, y);
        if (p == null) return 0;
        p[0] -= t.textX();
        p[1] -= t.textY();
        float px = Math.min(Math.max(p[0], 0), l.getWidth());
        float py = Math.min(Math.max(p[1], 0), l.getHeight() - 1);
        int offset = l.getOffsetForHorizontal(l.getLineForVertical((int) py), px);
        CharSequence c = l.getText();
        if (offset > 0 && offset < c.length() && Character.isLowSurrogate(c.charAt(offset))) offset--;
        if (p[0] > l.getWidth() && continues(i + 1) && isTrailingLineSpace(c, offset)) {
            return c.length();
        }
        return offset;
    }

    /** The position under the host's point hostX, hostY, by the hit-testing rule of selection.go; null without texts. */
    private Position hit(float hostX, float hostY) {
        int count = texts.size();
        float[] at = places.fromHost(area, hostX, hostY);
        if (count == 0 || at == null) return null;
        float x = at[0], y = at[1];
        for (int i = 0; i < count; i++) {
            if (boxes.get(i).contains((int) x, (int) y)) return new Position(i, offsetAt(i, hostX, hostY));
        }
        int nearest = -1;
        float best = 0;
        for (int i = 0; i < count; i++) {
            Rect f = boxes.get(i);
            if (y < f.top || y >= f.bottom) continue;
            float d = x < f.left ? f.left - x : Math.max(x - f.right, 0);
            if (nearest < 0 || d < best) {
                nearest = i;
                best = d;
            }
        }
        if (nearest >= 0) return new Position(nearest, offsetAt(nearest, hostX, hostY));
        int above = -1, below = -1;
        for (int i = count - 1; i >= 0; i--) {
            if (boxes.get(i).bottom <= y) {
                above = i;
                break;
            }
        }
        for (int i = 0; i < count; i++) {
            if (boxes.get(i).top > y) {
                below = i;
                break;
            }
        }
        if (above >= 0 && (below < 0 || y - boxes.get(above).bottom <= boxes.get(below).top - y)) {
            return new Position(above, content(above).length());
        }
        if (below >= 0) return new Position(below, 0);
        return new Position(count - 1, content(count - 1).length());
    }

    /** The position for selecting a word at x, y: the character directly under x, y when the nearest caret stands after it. */
    private Position hitWord(float x, float y) {
        Position p = hit(x, y);
        if (p == null || p.offset <= 0) return p;
        CharSequence c = content(p.text);
        if (p.offset > c.length()) return p;
        int before = p.offset - Character.charCount(Character.codePointBefore(c, p.offset));
        TextNode t = texts.get(p.text);
        float[] at = places.fromHost(t, x, y);
        if (at == null) return p;
        float localX = at[0] - t.textX();
        float localY = at[1] - t.textY();
        Layout l = t.layout();
        int line = l.getLineForOffset(before);
        float top = l.getLineTop(line);
        float bottom = l.getLineBottom(line);
        if (localY < top || localY >= bottom) return p;
        float x0 = l.getPrimaryHorizontal(before);
        float x1;
        if (p.offset == l.getLineEnd(line) && line < l.getLineCount() - 1) {
            float startX = l.getPrimaryHorizontal(l.getLineStart(line));
            float w = l.getLineWidth(line);
            x1 = l.getParagraphDirection(line) == Layout.DIR_RIGHT_TO_LEFT ? startX - w : startX + w;
        } else {
            float primary = l.getPrimaryHorizontal(p.offset);
            float secondary = l.getSecondaryHorizontal(p.offset);
            if (primary != secondary && secondary != x0 && Math.abs(secondary - x0) < Math.abs(primary - x0)) {
                x1 = secondary;
            } else {
                x1 = primary;
            }
        }
        float left = Math.min(x0, x1);
        float right = Math.max(x0, x1);
        if (localX >= left && localX < right) {
            return new Position(p.text, before);
        }
        return p;
    }

    /** Selects the word at x, y, as a long press does; false when nothing is there. */
    boolean selectWordAt(float x, float y) {
        list();
        Position p = hitWord(x, y);
        if (p == null) return false;
        int[] range = WordBreak.wordRange(content(p.text), p.offset);
        set(new Position(p.text, range[0]), new Position(p.text, range[1]));
        return true;
    }

    /** Selects every text of the area. */
    void selectAll() {
        list();
        if (texts.isEmpty()) {
            clear();
            return;
        }
        int last = texts.size() - 1;
        set(new Position(0, 0), new Position(last, content(last).length()));
    }

    /** Begins moving end h, 0 the start and 1 the end, keeping the other. */
    void beginDrag(int h) {
        movesStart = h == 0;
    }

    /** Moves the end beginDrag took to x, y; past the other end it becomes that end, which stays where it is. */
    void drag(float x, float y) {
        if (start == null) return;
        list();
        Position p = hit(x, y);
        if (p == null) return;
        Position fixed = movesStart ? end : start;
        movesStart = p.before(fixed);
        if (movesStart) {
            set(p, fixed);
        } else {
            set(fixed, p);
        }
    }

    private void set(Position s, Position e) {
        start = s;
        end = e;
        startText = texts.get(s.text);
        endText = texts.get(e.text);
        show();
    }

    /** Has each text draw its part, reports any change, and places the handles and the toolbar. */
    private void show() {
        for (int i = 0; i < texts.size(); i++) {
            int from = 0, to = content(i).length();
            if (start == null || i < start.text || i > end.text) {
                from = to = 0;
            } else {
                if (i == start.text) from = start.offset;
                if (i == end.text) to = end.offset;
            }
            texts.get(i).select(from, to);
        }
        tell();
        placeHandles();
        if (toolbar != null) toolbar.invalidateContentRect();
    }

    /** Follows the texts after a batch, or as views scroll; false once the area is gone. */
    boolean refresh() {
        if (!area.isAttachedToWindow() || start == null) return false;
        List<TextNode> before = new ArrayList<>(texts);
        list();
        int s = texts.indexOf(startText), e = texts.indexOf(endText);
        for (TextNode t : before) {
            if (!texts.contains(t)) t.select(0, 0);
        }
        if (s < 0 || e < 0) return false;
        start = new Position(s, Math.min(start.offset, content(s).length()));
        end = new Position(e, Math.min(end.offset, content(e).length()));
        show();
        return true;
    }

    /** Clears the highlight, the handles and the toolbar. */
    void clear() {
        for (TextNode t : texts) t.select(0, 0);
        for (ImageView h : handles) {
            if (h != null) host.removeView(h);
        }
        if (toolbar != null) {
            ActionMode t = toolbar;
            toolbar = null;
            t.finish();
        }
        start = end = null;
        startText = endText = null;
        tell();
    }

    /** Reports the selection's text and the box of the texts it touches, in the area's pixels, when either changed. */
    private void tell() {
        int left = 0, top = 0, right = 0, bottom = 0;
        if (start != null) {
            for (int i = start.text; i <= end.text; i++) {
                CharSequence c = content(i);
                int from = i == start.text ? start.offset : 0;
                int to = i == end.text ? end.offset : c.length();
                if (from >= to) continue;
                Rect f = boxes.get(i);
                if (bottom <= top) {
                    left = f.left;
                    top = f.top;
                    right = f.right;
                    bottom = f.bottom;
                } else {
                    left = Math.min(left, f.left);
                    top = Math.min(top, f.top);
                    right = Math.max(right, f.right);
                    bottom = Math.max(bottom, f.bottom);
                }
            }
        }
        int x = 0, y = 0, width = 0, height = 0;
        String selected = "";
        if (bottom > top) {
            x = left;
            y = top;
            width = right - left;
            height = bottom - top;
            selected = text();
        }
        if (x == toldX && y == toldY && width == toldWidth && height == toldHeight && selected.equals(toldText)) {
            return;
        }
        toldX = x;
        toldY = y;
        toldWidth = width;
        toldHeight = height;
        toldText = selected;
        if (listener != null) listener.onSelectionChange(selected, x, y, width, height);
    }

    /** The selected text: continued texts joined directly, texts on one row joined by a tab, others by a line break; attachments as their copy text. */
    String text() {
        if (start == null) return "";
        StringBuilder out = new StringBuilder();
        Rect previous = null;
        int prevIndex = -1;
        for (int i = start.text; i <= end.text; i++) {
            CharSequence c = content(i);
            int from = i == start.text ? start.offset : 0, to = i == end.text ? end.offset : c.length();
            if (from >= to) continue;
            Rect f = boxes.get(i);
            if (previous != null && !continuesFrom(prevIndex, i)) {
                out.append(previous.top < f.bottom && f.top < previous.bottom ? '\t' : '\n');
            }
            previous = f;
            prevIndex = i;
            out.append(texts.get(i).copy.text(c, from, to));
        }
        return out.toString();
    }

    /** The place of end h, 0 the start and 1 the end. */
    private Position end(int h) {
        return h == 0 ? start : end;
    }

    /** Whether the character end h selects up to is right-to-left, so the selection lies on the caret's other side. */
    private boolean rtlAt(int h) {
        Position p = end(h);
        Layout l = texts.get(p.text).layout();
        return l.getText().length() > 0 && l.isRtlCharAt(h == 0 ? Math.min(p.offset, l.getText().length() - 1) : Math.max(p.offset - 1, 0));
    }

    /** The caret of end h in the host: x at the edge of what it selects at its line's bottom, the line's top and bottom there, and the caret's middle. */
    private float[] caret(int h) {
        Position p = end(h);
        TextNode t = texts.get(p.text);
        Layout l = t.layout();
        int line = l.getLineForOffset(p.offset);
        boolean rtlLine = l.getParagraphDirection(line) == Layout.DIR_RIGHT_TO_LEFT;
        float x = t.textX() + (rtlAt(h) == rtlLine ? l.getPrimaryHorizontal(p.offset) : l.getSecondaryHorizontal(p.offset));
        float[] top = places.toHost(t, x, t.textY() + l.getLineTop(line));
        float[] bottom = places.toHost(t, x, t.textY() + l.getLineBottom(line));
        return new float[] {bottom[0], top[1], bottom[1], (top[0] + bottom[0]) / 2, (top[1] + bottom[1]) / 2};
    }

    /**
     * Puts the system's handles under the ends, their points at the carets,
     * in the start text's highlight made opaque (SelectionColors.handle), or
     * the theme's.
     */
    private void placeHandles() {
        if (start == null) return;
        int color = startText != null ? startText.selectionColor() : 0;
        if (color != 0) color = SelectionColors.handle(color);
        for (int h = 0; h < 2; h++) {
            // Each handle stands outside the selection, so a right-to-left end takes the other one.
            int side = rtlAt(h) ? 1 - h : h;
            boolean added = handles[h] == null;
            if (added) handles[h] = handle(h);
            if (added || shape[h] != side || tint[h] != color) {
                shape[h] = side;
                tint[h] = color;
                Drawable d = drawable(side);
                if (color != 0) d.setTint(color);
                handles[h].setImageDrawable(d);
            }
            if (added) host.addView(handles[h]);
            Drawable d = handles[h].getDrawable();
            float[] c = caret(h);
            // As TextView places them: the left one's point three quarters
            // across, the right one's a quarter.
            int w = d.getIntrinsicWidth(), x = Math.round(c[0] - (side == 0 ? w * 3 / 4f : w / 4f));
            FrameLayout.LayoutParams lp = new FrameLayout.LayoutParams(w, d.getIntrinsicHeight());
            lp.leftMargin = x;
            lp.topMargin = Math.round(c[2]);
            handles[h].setLayoutParams(lp);
            handles[h].bringToFront();
        }
    }

    /** The theme's handle that stands left of a selection (0) or right of it (1). */
    private Drawable drawable(int side) {
        TypedArray a = host.getContext().obtainStyledAttributes(new int[] {
            side == 0 ? android.R.attr.textSelectHandleLeft : android.R.attr.textSelectHandleRight});
        Drawable d = a.getDrawable(0).mutate();
        a.recycle();
        return d;
    }

    private ImageView handle(int h) {
        ImageView v = new ImageView(host.getContext());
        float[] grab = new float[2];
        v.setOnTouchListener((view, e) -> {
            float x = e.getRawX(), y = e.getRawY();
            host.getLocationOnScreen(hostAt);
            x -= hostAt[0];
            y -= hostAt[1];
            switch (e.getActionMasked()) {
                case MotionEvent.ACTION_DOWN: {
                    // Where the finger is from the caret's middle, kept as it moves.
                    float[] c = caret(h);
                    beginDrag(h);
                    grab[0] = x - c[3];
                    grab[1] = y - c[4];
                    hideToolbar();
                    break;
                }
                case MotionEvent.ACTION_MOVE:
                    drag(x - grab[0], y - grab[1]);
                    break;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    showToolbar();
                    break;
            }
            return true;
        });
        return v;
    }

    /** Whether x, y is on a handle. */
    boolean onHandle(float x, float y) {
        for (ImageView h : handles) {
            if (h != null && h.getParent() != null && x >= h.getLeft() && x < h.getRight() && y >= h.getTop() && y < h.getBottom()) {
                return true;
            }
        }
        return false;
    }

    /** Menu group and starting order for ACTION_PROCESS_TEXT items, after Copy and Select all. */
    static final int PROCESS_TEXT_GROUP = 1;
    static final int PROCESS_TEXT_ORDER_START = 100;

    /** Query intent for apps offering read-only text actions (Translate, web search, etc.). */
    static Intent processTextQueryIntent() {
        return new Intent(Intent.ACTION_PROCESS_TEXT).setType("text/plain");
    }

    /** Launch intent for a resolved ACTION_PROCESS_TEXT activity over a read-only selection. */
    static Intent processTextIntent(ActivityInfo info, String selected, boolean newTask) {
        Intent intent = new Intent(Intent.ACTION_PROCESS_TEXT)
                .setType("text/plain")
                .putExtra(Intent.EXTRA_PROCESS_TEXT, selected)
                .putExtra(Intent.EXTRA_PROCESS_TEXT_READONLY, true)
                .setClassName(info.packageName, info.name);
        if (newTask) intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        return intent;
    }

    /** Supported ACTION_PROCESS_TEXT activities in PackageManager's order, filtered as Android's TextView filters them. */
    static List<ResolveInfo> processTextActivities(Context context) {
        PackageManager pm = context.getPackageManager();
        if (pm == null) return Collections.emptyList();
        List<ResolveInfo> resolved = pm.queryIntentActivities(processTextQueryIntent(), 0);
        if (resolved == null || resolved.isEmpty()) return Collections.emptyList();
        List<ResolveInfo> supported = new ArrayList<>(resolved.size());
        String ownPackage = context.getPackageName();
        for (ResolveInfo info : resolved) {
            if (!isSupportedProcessTextActivity(context, ownPackage, info)) continue;
            CharSequence label = info.loadLabel(pm);
            if (label == null || label.length() == 0) continue;
            supported.add(info);
        }
        return supported;
    }

    private static boolean isSupportedProcessTextActivity(Context context, String ownPackage, ResolveInfo info) {
        if (info == null || info.activityInfo == null) return false;
        ActivityInfo ai = info.activityInfo;
        if (ai.packageName == null || ai.name == null) return false;
        if (ownPackage != null && ownPackage.equals(ai.packageName)) return true;
        if (!ai.exported) return false;
        return ai.permission == null || context.checkSelfPermission(ai.permission) == PackageManager.PERMISSION_GRANTED;
    }

    private static boolean isActivityContext(Context context) {
        Context c = context;
        while (c instanceof ContextWrapper) {
            if (c instanceof Activity) return true;
            c = ((ContextWrapper) c).getBaseContext();
        }
        return c instanceof Activity;
    }

    static boolean launchProcessText(Context context, ActivityInfo info, String selected) {
        if (info == null || selected == null || selected.isEmpty()) return false;
        Intent intent = processTextIntent(info, selected, !isActivityContext(context));
        try {
            context.startActivity(intent);
            return true;
        } catch (ActivityNotFoundException | SecurityException e) {
            return false;
        }
    }

    /** Copies the current selection through the same path as the floating toolbar. */
    void copy() {
        ClipboardManager clipboard = host.getContext().getSystemService(ClipboardManager.class);
        clipboard.setPrimaryClip(ClipData.newPlainText(null, text()));
        hideToolbar();
    }

    private void populateProcessTextMenu(Menu menu, List<ResolveInfo> out) {
        out.clear();
        if (isEmpty()) return;
        Context context = host.getContext();
        PackageManager pm = context.getPackageManager();
        if (pm == null) return;
        List<ResolveInfo> activities = processTextActivities(context);
        for (int i = 0; i < activities.size(); i++) {
            ResolveInfo info = activities.get(i);
            MenuItem item = menu.add(PROCESS_TEXT_GROUP, Menu.NONE, PROCESS_TEXT_ORDER_START + i, info.loadLabel(pm));
            item.setShowAsAction(MenuItem.SHOW_AS_ACTION_IF_ROOM);
            out.add(info);
        }
    }

    /** Shows the floating toolbar over the selection: Copy, Select all and ACTION_PROCESS_TEXT apps. */
    void showToolbar() {
        if (start == null || toolbar != null) return;
        final List<ResolveInfo> processText = new ArrayList<>();
        toolbar = host.startActionMode(new ActionMode.Callback2() {
            @Override
            public boolean onCreateActionMode(ActionMode mode, Menu menu) {
                menu.add(Menu.NONE, android.R.id.copy, 0, android.R.string.copy);
                menu.add(Menu.NONE, android.R.id.selectAll, 1, android.R.string.selectAll);
                populateProcessTextMenu(menu, processText);
                return true;
            }

            @Override
            public boolean onPrepareActionMode(ActionMode mode, Menu menu) {
                menu.removeGroup(PROCESS_TEXT_GROUP);
                populateProcessTextMenu(menu, processText);
                return true;
            }

            @Override
            public boolean onActionItemClicked(ActionMode mode, MenuItem item) {
                if (item.getItemId() == android.R.id.copy) {
                    copy();
                    return true;
                }
                if (item.getItemId() == android.R.id.selectAll) {
                    selectAll();
                    mode.invalidate();
                    return true;
                }
                if (item.getGroupId() == PROCESS_TEXT_GROUP) {
                    int index = item.getOrder() - PROCESS_TEXT_ORDER_START;
                    if (index >= 0 && index < processText.size()) {
                        launchProcessText(host.getContext(), processText.get(index).activityInfo, text());
                        mode.finish();
                        return true;
                    }
                }
                return false;
            }

            @Override
            public void onDestroyActionMode(ActionMode mode) {
                if (toolbar == mode) toolbar = null;
            }

            @Override
            public void onGetContentRect(ActionMode mode, View view, Rect out) {
                if (start == null) return;
                float[] a = caret(0), b = caret(1);
                out.set((int) Math.min(a[0], b[0]), (int) Math.min(a[1], a[2]), (int) Math.max(a[0], b[0]) + 1, (int) Math.max(b[1], b[2]));
                if (start.text != end.text || a[1] != b[1]) {
                    out.left = Math.min(out.left, box(startText, true).left);
                    out.right = Math.max(out.right, box(endText, true).right);
                }
            }
        }, ActionMode.TYPE_FLOATING);
    }

    private void hideToolbar() {
        if (toolbar != null) {
            ActionMode t = toolbar;
            toolbar = null;
            t.finish();
        }
    }

    boolean isEmpty() {
        return start == null || start.text == end.text && start.offset == end.offset;
    }
}
