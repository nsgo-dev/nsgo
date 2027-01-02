package dev.oneo.nsgo;

import android.content.Context;
import android.content.res.Resources;
import android.graphics.Canvas;
import android.view.Gravity;
import android.view.View;
import android.view.accessibility.AccessibilityNodeInfo;
import java.util.ArrayList;
import java.util.Base64;
import java.util.List;

public final class SystemControlsCheck {
    private static void check(boolean cond, String why) {
        if (!cond) throw new AssertionError(why);
    }

    private static void checkButton(Context ctx) {
        int unspec = View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED);
        SystemButton btn = new SystemButton(ctx);
        int[] presses = {0};
        btn.setOnPressListener(() -> presses[0]++);
        btn.setTitle("Save");
        btn.setVariant("prominent");
        btn.setTint(0xff6750a4L);
        btn.setOnTint(0xffffffffL);
        btn.measure(unspec, unspec);
        check(btn.getMeasuredHeight() == 80, "default button height at 2x density: " + btn.getMeasuredHeight());
        check(btn.resolvedFillColor() == 0xff6750a4, "prominent fill color");
        check(btn.resolvedForegroundColor() == 0xffffffff, "prominent foreground color");

        // Press and activate fire onPress.
        check(btn.performClick(), "enabled button click");
        btn.activate();
        check(presses[0] == 2, "press count = " + presses[0]);

        // Busy shows progress indicator and suppresses clicks.
        btn.setBusy(true);
        btn.performClick();
        btn.activate();
        check(presses[0] == 2, "busy button must suppress presses");
        AccessibilityNodeInfo busyInfo = btn.createAccessibilityNodeInfoForTest();
        check("android.widget.Button".contentEquals(busyInfo.getClassName()), "button className");
        check(!busyInfo.isClickable(), "busy button not clickable in a11y");
        btn.setBusy(false);

        // Prop disabled and host disabled both suppress presses and combine cleanly.
        btn.setDisabled(true);
        btn.setHostDisabled(false);
        check(!btn.isEnabled(), "propDisabled must stay disabled when hostDisabled clears");
        check(!btn.performClick(), "disabled button click");
        btn.activate();
        check(presses[0] == 2, "disabled button must suppress presses");
        btn.setDisabled(false);
        btn.setHostDisabled(true);
        check(!btn.isEnabled(), "hostDisabled disables control");
        btn.setHostDisabled(false);
        check(btn.isEnabled(), "both cleared re-enables control");

        // Filled tonal ("glass") with dynamic colors in light and dark mode.
        btn.setVariant("glass");
        btn.setContainer(0xffe8def8L);
        btn.setOnContainer(0xff1d192bL);
        check(btn.resolvedFillColor() == 0xffe8def8, "tonal dynamic fill");
        check(btn.resolvedForegroundColor() == 0xff1d192b, "tonal dynamic foreground");
        btn.setContainer(0);
        btn.setOnContainer(0);
        btn.setTint(0);
        btn.setDark(true);
        check(btn.resolvedFillColor() == 0xff4a4458, "dark baseline tonal fill");
        btn.setDark(false);
        check(btn.resolvedFillColor() == 0xffe8def8, "light baseline tonal fill");

        // Plain variant with flushEnd removes trailing padding.
        btn.setVariant("plain");
        btn.setFlushEnd(true);
        check(btn.resolvedFillColor() == 0, "plain button has transparent fill");
        check(btn.getPaddingEnd() == 0, "plain flushEnd drops trailing padding");
        btn.setAlignStart(true);
        check(btn.getGravity() == (Gravity.CENTER_VERTICAL | Gravity.START), "alignStart gravity");

        // Sizes: small (32 dp = 64 px) and large (48 dp = 96 px).
        btn.setSize("small");
        btn.measure(unspec, unspec);
        check(btn.getMeasuredHeight() == 64, "small button height: " + btn.getMeasuredHeight());
        btn.setSize("large");
        btn.setSemibold(true);
        btn.measure(unspec, unspec);
        check(btn.getMeasuredHeight() == 96, "large button height: " + btn.getMeasuredHeight());

        // SVG icon drawing and popUp chevron.
        int playedBefore = CanvasNode.played;
        btn.setIconDrawing(Base64.getEncoder().encodeToString(new byte[] {1, 2, 3}));
        check(CanvasNode.played == playedBefore + 1, "SVG icon decoded through CanvasNode.play");
        btn.setPopUp(true);
        check(btn.getChildAt(3).getVisibility() == View.VISIBLE, "popUp shows chevron");
    }

    private static void checkSegmented(Context ctx) {
        int unspec = View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED);
        SegmentedButton seg = new SegmentedButton(ctx);
        List<Integer> changes = new ArrayList<>();
        seg.setOnChangeListener(changes::add);
        seg.setItems("[{\"title\":\"Day\"},{\"title\":\"Week\"},{\"title\":\"Month\",\"disabled\":true}]");
        seg.setSelectedIndex(0);
        check(changes.isEmpty(), "setSelectedIndex must not emit onChange");
        check(seg.getChildCount() == 3, "segment count");

        // Equal-width measurement under unspecified and exact width.
        seg.measure(unspec, unspec);
        check(seg.getMeasuredHeight() == 80, "segmented height 40 dp = 80 px: " + seg.getMeasuredHeight());
        int w0 = seg.segmentAt(0).getMeasuredWidth();
        int w1 = seg.segmentAt(1).getMeasuredWidth();
        int w2 = seg.segmentAt(2).getMeasuredWidth();
        check(w0 == w1 && w1 == w2 && w0 >= 96, "segments have equal widths: " + w0 + "," + w1 + "," + w2);

        int exact300 = View.MeasureSpec.makeMeasureSpec(300, View.MeasureSpec.EXACTLY);
        seg.measure(exact300, unspec);
        check(seg.getMeasuredWidth() == 300, "exact width honored");
        check(seg.segmentAt(0).getMeasuredWidth() == 100 && seg.segmentAt(1).getMeasuredWidth() == 100, "equal split");
        seg.layout(0, 0, 300, seg.getMeasuredHeight());
        Canvas canvas = new Canvas();
        seg.draw(canvas);
        check(canvas.linesDrawn == 2, "two dividers for three segments: " + canvas.linesDrawn);
        check(canvas.roundRects.size() == 1, "pill outline drawn");

        // Clicking an enabled unselected segment selects it and emits onChange.
        check(seg.segmentAt(1).performClick(), "click enabled segment 1");
        check(changes.size() == 1 && changes.get(0) == 1, "onChange(1)");
        // Clicking the already-selected segment does not re-emit.
        seg.segmentAt(1).performClick();
        check(changes.size() == 1, "re-clicking selected segment is a no-op");
        // Clicking a disabled segment does nothing.
        check(!seg.segmentAt(2).isEnabled(), "segment 2 disabled");
        check(!seg.segmentAt(2).performClick(), "disabled segment ignores click");
        check(changes.size() == 1, "disabled segment emits nothing");

        // Control-level disabled disables all segments.
        seg.setDisabled(true);
        check(!seg.segmentAt(0).isEnabled() && !seg.segmentAt(1).isEnabled(), "control disabled disables all");
        seg.setDisabled(false);
        check(seg.segmentAt(0).isEnabled() && !seg.segmentAt(2).isEnabled(), "re-enabling preserves item disabled");

        // Dynamic colors & light/dark appearance.
        seg.setSelectedContainer(0xff4a4458L);
        seg.setOutline(0xff938f99L);
        check(seg.resolvedSelectedFillColor() == 0xff4a4458, "dynamic selected container");
        check(seg.resolvedOutlineColor() == 0xff938f99, "dynamic outline");

        // Accessibility: CollectionInfo on container, CollectionItemInfo & checked on items.
        AccessibilityNodeInfo parentInfo = seg.createAccessibilityNodeInfoForTest();
        check(parentInfo.getCollectionInfo() != null && parentInfo.getCollectionInfo().columnCount == 3, "collectionInfo");
        AccessibilityNodeInfo item1Info = seg.segmentAt(1).createAccessibilityNodeInfoForTest();
        check(item1Info.isCheckable() && item1Info.isChecked() && item1Info.isSelected(), "selected segment a11y");
        check(item1Info.getCollectionItemInfo() != null && item1Info.getCollectionItemInfo().columnIndex == 1
                && item1Info.getCollectionItemInfo().selected, "collectionItemInfo");
    }

    private static void checkProgress(Context ctx) {
        int unspec = View.MeasureSpec.makeMeasureSpec(0, View.MeasureSpec.UNSPECIFIED);
        ProgressIndicator p = new ProgressIndicator(ctx);
        p.measure(unspec, unspec);
        check(p.getMeasuredWidth() == 0, "unspecified width stays 0 for flexible layout: " + p.getMeasuredWidth());
        check(p.getMeasuredHeight() == 8, "4 dp height at 2x density = 8 px: " + p.getMeasuredHeight());

        p.setValue(1.5);
        check(p.progressValue() == 1.0f, "clamps > 1");
        p.setValue(-0.5);
        check(p.progressValue() == 0.0f, "clamps < 0");
        p.setValue(0.4);
        check(Math.abs(p.progressValue() - 0.4f) < 0.001f, "sets 0.4");

        // LTR vs RTL active span and invalidation on direction change.
        float[] ltr = ProgressIndicator.activeSpan(200f, 0.4f, false);
        float[] rtl = ProgressIndicator.activeSpan(200f, 0.4f, true);
        check(ltr[0] == 0f && ltr[1] == 80f, "LTR active span");
        check(rtl[0] == 120f && rtl[1] == 200f, "RTL active span");

        p.setTint(0xffd0bcffL);
        p.setTrack(0xff4a4458L);
        p.setDark(true);
        p.layout(0, 0, 200, 8);
        Canvas ltrCanvas = new Canvas();
        p.draw(ltrCanvas);
        check(p.resolvedActiveColor() == 0xffd0bcff && p.resolvedTrackColor() == 0xff4a4458, "dynamic progress colors");
        check(ltrCanvas.roundRects.size() == 2, "draws track and active bar");
        check(ltrCanvas.circles.size() == 1, "draws Material 3 stop indicator");
        check(ltrCanvas.roundRects.get(1).left == 0f && ltrCanvas.roundRects.get(1).right == 80f, "LTR drawn active bar");

        int invBefore = p.getInvalidations();
        p.setLayoutDirection(View.LAYOUT_DIRECTION_RTL);
        check(p.getInvalidations() > invBefore, "RTL change invalidates");
        Canvas rtlCanvas = new Canvas();
        p.draw(rtlCanvas);
        check(rtlCanvas.roundRects.get(1).left == 120f && rtlCanvas.roundRects.get(1).right == 200f, "RTL drawn active bar");

        // Accessibility: ProgressBar class, RangeInfo and percentage state description.
        AccessibilityNodeInfo info = p.createAccessibilityNodeInfoForTest();
        check("android.widget.ProgressBar".contentEquals(info.getClassName()), "progress className");
        check(info.getRangeInfo() != null && Math.abs(info.getRangeInfo().current - 0.4f) < 0.001f, "rangeInfo");
        check("40%".contentEquals(info.getStateDescription()), "stateDescription: " + info.getStateDescription());
    }

    private static void checkSwitch(Context ctx) {
        Switch sw = new Switch(ctx);
        sw.setDisabled(true);
        sw.setHostDisabled(false);
        check(!sw.isEnabled(), "Switch propDisabled preserved when hostDisabled false");
        sw.setDisabled(false);
        sw.setHostDisabled(true);
        check(!sw.isEnabled(), "Switch hostDisabled disables");
        sw.setHostDisabled(false);
        check(sw.isEnabled(), "Switch enabled when both false");
    }

    public static void main(String[] args) {
        Resources res = new Resources(2.0f, 1.0f);
        Context ctx = new Context(res);
        checkButton(ctx);
        checkSegmented(ctx);
        checkProgress(ctx);
        checkSwitch(ctx);
        System.out.println("ok");
    }
}
