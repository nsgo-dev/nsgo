package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.Color;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebChromeClient;
import android.widget.FrameLayout;
import java.util.function.Consumer;

/**
 * Verifies WebNode HTML fullscreen enter, duplicate refusal, app-initiated
 * leaveFullScreen (Back), page-initiated onHideCustomView, system bar hiding
 * and restoration, and cleanup on renderer process death.
 */
public final class WebFullScreenCheck {
    private static void check(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    public static void main(String[] args) {
        Context ctx = new Context();
        FrameLayout root = new FrameLayout(ctx);
        WindowInsetsController insets = new WindowInsetsController();
        insets.behavior = 1; // arbitrary preexisting behavior
        root.windowInsetsController = insets;

        final boolean[] fullScreenActive = {false};
        final int[] fullScreenTransitions = {0};

        WebNode.Reporter reporter = new WebNode.Reporter() {
            @Override
            public void report(int kind, String text, WebNode.Navigation navigation) {}

            @Override
            public void error(String text, WebNode.Navigation nav, String domain, int code) {}

            @Override
            public void message(String data, String url) {}

            @Override
            public void download(String data) {}

            @Override
            public void askPermissions(String[] permissions, Consumer<Boolean> answer) {
                answer.accept(false);
            }

            @Override
            public void fullScreen(boolean active) {
                fullScreenActive[0] = active;
                fullScreenTransitions[0]++;
            }

            @Override
            public boolean hasFullScreenWeb() {
                return fullScreenActive[0];
            }
        };

        WebNode node = new WebNode(ctx, reporter);
        root.addView(node.view, new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.MATCH_PARENT));
        node.view.rootView = root;
        node.view.attachedToWindow = true;

        WebChromeClient chrome = node.view.chrome;
        check(chrome != null, "WebNode did not install WebChromeClient");

        int allBars = WindowInsets.Type.statusBars() | WindowInsets.Type.navigationBars();

        // 1. Enter fullscreen.
        View video = new View(ctx);
        int[] hiddenCalls = {0};
        chrome.onShowCustomView(video, () -> hiddenCalls[0]++);
        check(fullScreenActive[0], "reporter should see fullscreen active");
        check(root.children.size() == 2, "root should have WebView + cover, got " + root.children.size());
        FrameLayout cover = (FrameLayout) root.children.get(1);
        check(cover.backgroundColor == Color.BLACK, "cover background must be black");
        check(cover.clickable, "cover must consume clicks");
        check(cover.children.size() == 1 && cover.children.get(0) == video, "cover must hold custom view");
        check(video.focused, "custom view must request focus");
        check(insets.behavior == WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE,
                "transient bars behavior should be set");
        check((insets.hiddenMask & allBars) == allBars, "status and navigation bars should be hidden");

        // 2. Second fullscreen request while active is refused immediately.
        int[] refusedCalls = {0};
        chrome.onShowCustomView(new View(ctx), () -> refusedCalls[0]++);
        check(refusedCalls[0] == 1, "second fullscreen request must be refused");
        check(root.children.size() == 2, "refused request must not add cover");

        // 3. App-side exit (Back) removes cover, restores bars, and notifies callback once.
        node.leaveFullScreen();
        check(!fullScreenActive[0], "reporter should see fullscreen ended");
        check(root.children.size() == 1, "cover should be removed");
        check(insets.behavior == 1, "system bar behavior should be restored");
        check((insets.shownMask & allBars) == allBars && insets.hiddenMask == 0, "system bars should be restored");
        check(hiddenCalls[0] == 1, "callback should fire once on leaveFullScreen");

        // 4. Page-side hide (onHideCustomView) removes cover and restores bars without firing callback again.
        View video2 = new View(ctx);
        int[] hiddenCalls2 = {0};
        chrome.onShowCustomView(video2, () -> hiddenCalls2[0]++);
        check(fullScreenActive[0] && root.children.size() == 2, "second enter should succeed");
        chrome.onHideCustomView();
        check(!fullScreenActive[0] && root.children.size() == 1, "onHideCustomView should remove cover");
        check(insets.behavior == 1 && insets.hiddenMask == 0, "onHideCustomView should restore bars");
        check(hiddenCalls2[0] == 0, "onHideCustomView should not invoke page callback");

        // 5. Renderer process death clears active fullscreen cover cleanly.
        View video3 = new View(ctx);
        chrome.onShowCustomView(video3, () -> {});
        check(fullScreenActive[0] && root.children.size() == 2, "third enter should succeed");
        node.view.client.onRenderProcessGone(node.view, new RenderProcessGoneDetail() {
            @Override public boolean didCrash() { return true; }
            @Override public int rendererPriorityAtExit() { return 0; }
        });
        check(!fullScreenActive[0], "renderer death should clear fullscreen state");
        check(root.children.size() == 1, "renderer death should remove cover");
        check(insets.behavior == 1 && insets.hiddenMask == 0, "renderer death should restore bars");

        System.out.println("ok");
    }
}
