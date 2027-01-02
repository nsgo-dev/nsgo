package dev.oneo.nsgo;

import android.content.Context;
import android.webkit.WebView;
import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.function.Consumer;

/**
 * Exercises WebNode.find on the JVM against Android stubs and writes each
 * reply in NsgoView.event's wire format so Go's readEvent decodes the exact
 * bytes Java produces.
 */
public final class WebFindCheck {
    public static void main(String[] args) throws Exception {
        List<byte[]> frames = new ArrayList<>();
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
        };

        WebNode node = new WebNode(new Context(), reporter);
        WebView.FindListener listener = node.view.findListener;
        if (listener == null) {
            throw new AssertionError("WebNode did not install a FindListener");
        }

        // 1. New query uses findAllAsync; intermediate updates (isDoneCounting=false) are ignored.
        node.find("invoice", false, (found, matches, err) -> frames.add(encodeReply(1, found, matches, err)));
        listener.onFindResultReceived(0, 1, false);
        if (!frames.isEmpty()) {
            throw new AssertionError("intermediate FindListener update answered early");
        }
        listener.onFindResultReceived(0, 3, true);

        // 2 & 3. Same query advances forward, then backward via findNext.
        node.find("invoice", false, (found, matches, err) -> frames.add(encodeReply(2, found, matches, err)));
        listener.onFindResultReceived(1, 3, true);
        node.find("invoice", true, (found, matches, err) -> frames.add(encodeReply(3, found, matches, err)));
        listener.onFindResultReceived(0, 3, true);

        // 4. Match counts above WEB_FIND_LIMIT clamp to WEB_FIND_LIMIT.
        node.find("many", false, (found, matches, err) -> frames.add(encodeReply(4, found, matches, err)));
        listener.onFindResultReceived(0, 1500, true);

        // 5. Missing text resets active query so a subsequent identical search calls findAllAsync again.
        node.find("missing", false, (found, matches, err) -> frames.add(encodeReply(5, found, matches, err)));
        listener.onFindResultReceived(0, 0, true);

        // 6. Empty query calls clearMatches and answers immediately.
        node.find("", false, (found, matches, err) -> frames.add(encodeReply(6, found, matches, err)));

        // 7. New query with backward=true and >1 matches runs findAllAsync then findNext(false).
        node.find("pair", true, (found, matches, err) -> frames.add(encodeReply(7, found, matches, err)));
        listener.onFindResultReceived(0, 2, true);
        if (frames.size() != 6) {
            throw new AssertionError("backward new query answered before stepping backward");
        }
        listener.onFindResultReceived(1, 2, true);

        // 8. Navigation resets an in-flight search without hanging.
        node.find("inflight", false, (found, matches, err) -> frames.add(encodeReply(8, found, matches, err)));
        node.view.client.onPageStarted(node.view, "https://example.test/next", null);

        List<String> wantCalls = Arrays.asList(
                "all:invoice",
                "next:forward",
                "next:backward",
                "clear",
                "all:many",
                "clear",
                "all:missing",
                "clear",
                "all:pair",
                "next:backward",
                "clear",
                "all:inflight"
        );
        if (!wantCalls.equals(node.view.findCalls)) {
            throw new AssertionError("findCalls = " + node.view.findCalls + ", want " + wantCalls);
        }

        // Teardown detaches FindListener.
        node.destroy();
        if (node.view.findListener != null) {
            throw new AssertionError("destroy() did not clear FindListener");
        }

        DataOutputStream out = new DataOutputStream(System.out);
        out.writeInt(frames.size());
        for (byte[] frame : frames) {
            out.writeInt(frame.length);
            out.write(frame);
        }
        out.flush();
    }

    private static byte[] encodeReply(int count, boolean found, int matches, String error) {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        try {
            d.writeInt(0); // main surface
            d.writeByte(Protocol.EVENT_FILES);
            d.writeInt(0); // node ID
            d.writeInt(count);
            d.writeFloat(0);
            d.writeFloat(0);
            Protocol.writeString(d, error != null ? error : "");
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeInt(matches);
            d.writeByte(0); // phase
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeBoolean(false); // no navigation
            d.writeLong(0);
            d.writeLong(0);
            d.writeBoolean(false);
            Protocol.writeString(d, Protocol.WEB_FIND_REPLY);
            d.writeBoolean(found);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeByte(0); // modifiers
            d.writeByte(Protocol.MOUSE_BUTTON_NONE);
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        return bytes.toByteArray();
    }
}
