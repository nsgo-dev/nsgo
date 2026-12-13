package dev.oneo.nsgo;

import android.content.Context;
import android.view.ViewGroup;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebView;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;

/**
 * Ends the renderer process of WebNode's WebView on the JVM: the client keeps the app alive, a new WebView with the old one's settings takes its place, the error is reported in NsgoView.event's wire format for Go's readEvent, and the page loads again once for each page that finished loading.
 */
public final class WebGoneCheck {
    public static void main(String[] args) throws Exception {
        List<byte[]> frames = new ArrayList<>();
        WebNode.Reporter reporter = new WebNode.Reporter() {
            @Override
            public void report(int kind, String text, WebNode.Navigation navigation) {}

            @Override
            public void error(String text, WebNode.Navigation nav, String domain, int code) {
                frames.add(WebErrorCheck.encodeEvent(Protocol.EVENT_ERROR, 78, text, code, nav, domain != null ? domain : ""));
            }

            @Override
            public void message(String data, String url) {}

            @Override
            public void download(String data) {}

            @Override
            public void askPermissions(String[] permissions, Consumer<Boolean> answer) {
                answer.accept(false);
            }
        };
        Context context = new Context();
        ViewGroup holder = new ViewGroup(context);
        holder.addView(new android.view.View(context), null);
        WebNode node = new WebNode(context, reporter);
        holder.addView(node.view, new ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));
        configure(node, "https://app.example/", "", "");
        // The page went elsewhere, as a link does.
        node.view.currentUrl = "https://app.example/next";

        WebView dead = node.view;
        check(dead.client.onRenderProcessGone(dead, detail(true)), "onRenderProcessGone returned false, which ends the app");
        WebView fresh = node.view;
        check(fresh != dead && dead.destroyed, "the dead WebView was not replaced and destroyed");
        check(holder.indexOfChild(fresh) == 1 && holder.indexOfChild(dead) < 0 && fresh.getLayoutParams() == dead.getLayoutParams(),
                "the new WebView did not take the dead one's place");
        check(!fresh.getSettings().getJavaScriptEnabled(), "the new WebView lost NoJavaScript");
        check("https://app.example/next".equals(fresh.lastLoadedUrl) && fresh.loadUrlCalls == 1, "the page it showed did not load again: " + fresh.lastLoadedUrl);

        // Gone again before that page finished loading: reported, not loaded again.
        WebView second = node.view;
        check(second.client.onRenderProcessGone(second, detail(false)), "onRenderProcessGone returned false");
        check(node.view.loadUrlCalls == 0, "a page that had not loaded since loaded again");

        // A callback for a view the node already replaced does nothing.
        int before = frames.size();
        check(node.view.client.onRenderProcessGone(second, detail(true)), "onRenderProcessGone returned false");
        check(frames.size() == before && second.destroyed, "a replaced view's callback reported");

        // Once a page loads, the app's HTML source loads again as the app loaded it.
        configure(node, "", "<p>hi</p>", "");
        node.view.client.onPageFinished(node.view, "about:blank");
        WebView third = node.view;
        check(third.client.onRenderProcessGone(third, detail(true)), "onRenderProcessGone returned false");
        check("<p>hi</p>".equals(node.view.lastLoadedHTML), "the app's HTML did not load again");

        DataOutputStream out = new DataOutputStream(System.out);
        out.writeInt(frames.size());
        for (byte[] frame : frames) {
            out.writeInt(frame.length);
            out.write(frame);
        }
        out.flush();
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }

    private static RenderProcessGoneDetail detail(boolean crashed) {
        return new RenderProcessGoneDetail() {
            @Override
            public boolean didCrash() {
                return crashed;
            }

            @Override
            public int rendererPriorityAtExit() {
                return 0;
            }
        };
    }

    private static void configure(WebNode node, String src, String html, String baseURL) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        Protocol.writeString(d, src);
        Protocol.writeString(d, html);
        Protocol.writeString(d, baseURL);
        Protocol.writeString(d, ""); // injected
        Protocol.writeString(d, ""); // injectedBefore
        Protocol.writeString(d, ""); // userAgent
        Protocol.writeString(d, ""); // userAgentSuffix
        d.writeByte(1 << 1); // noJavaScript
        Protocol.writeString(d, ""); // hosts
        Protocol.writeString(d, ""); // schemes
        Protocol.writeString(d, ""); // downloadDir
        d.writeInt(0); // headerCount
        node.configure(new DataInputStream(new ByteArrayInputStream(bytes.toByteArray())));
    }
}
