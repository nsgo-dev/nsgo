package dev.oneo.nsgo;

import android.content.Context;
import android.os.Build;
import android.webkit.WebView;
import androidx.webkit.WebViewCompat;
import androidx.webkit.WebViewFeature;
import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.util.function.Consumer;
import org.chromium.support_lib_glue.SupportLibReflectionUtil;

/**
 * Verifies WebNode audio muting when androidx.webkit is on the host classpath:
 * prefers WebViewFeature/WebViewCompat when supported, falls back to the
 * WebView provider's Chromium support-library boundary if the host's
 * androidx.webkit reports unsupported while the provider supports MUTE_AUDIO,
 * and stays a no-op when neither reports support.
 */
public final class WebMuteAndroidXCheck {
    private static final WebNode.Reporter REPORTER = new WebNode.Reporter() {
        @Override public void report(int kind, String text, WebNode.Navigation navigation) {}
        @Override public void error(String text, WebNode.Navigation nav, String domain, int code) {}
        @Override public void message(String data, String url) {}
        @Override public void download(String data) {}
        @Override public void askPermissions(String[] permissions, Consumer<Boolean> answer) { answer.accept(false); }
    };

    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        byte[] startMuted = readFrame(in);
        byte[] unmuteSameSource = readFrame(in);

        Build.VERSION.SDK_INT = 35;
        Build.TYPE = "user";
        WebView.webViewClassLoader = WebMuteAndroidXCheck.class.getClassLoader();

        // 1. androidx.webkit reports MUTE_AUDIO supported -> uses WebViewCompat.setAudioMuted directly.
        WebNode.AudioMute.reset();
        WebViewFeature.supported = true;
        WebViewFeature.checkCalls = 0;
        WebViewCompat.calls = 0;
        WebViewCompat.mutedByView.clear();
        SupportLibReflectionUtil.reset("MUTE_AUDIO");

        WebNode node = new WebNode(new Context(), REPORTER);
        configure(node, startMuted);
        check(WebViewFeature.checkCalls == 1 && WebViewCompat.calls == 1
                && Boolean.TRUE.equals(WebViewCompat.mutedByView.get(node.view)),
                "androidx.webkit path did not mute via WebViewCompat");
        check(SupportLibReflectionUtil.factoryCalls == 0,
                "support-lib boundary was touched when androidx.webkit already handled MUTE_AUDIO");

        // Navigation keeps mute via WebViewCompat.
        WebViewCompat.mutedByView.put(node.view, false);
        node.view.client.onPageStarted(node.view, "https://example.com/nav", null);
        check(Boolean.TRUE.equals(WebViewCompat.mutedByView.get(node.view)),
                "navigation did not keep mute via WebViewCompat");

        // Unmuting updates in place without reloading.
        int loads = node.view.loadUrlCalls;
        configure(node, unmuteSameSource);
        check(node.view.loadUrlCalls == loads && Boolean.FALSE.equals(WebViewCompat.mutedByView.get(node.view)),
                "unmuting via WebViewCompat reloaded or failed");
        node.destroy();

        // 2. Host androidx.webkit reports false (e.g. older version), but WebView provider supports MUTE_AUDIO -> falls back to support-lib boundary.
        WebNode.AudioMute.reset();
        WebViewFeature.supported = false;
        WebViewFeature.checkCalls = 0;
        WebViewCompat.calls = 0;
        WebViewCompat.mutedByView.clear();
        SupportLibReflectionUtil.reset("MUTE_AUDIO");

        WebNode fallback = new WebNode(new Context(), REPORTER);
        configure(fallback, startMuted);
        check(WebViewFeature.checkCalls == 1 && WebViewCompat.calls == 0,
                "WebViewCompat was called despite WebViewFeature returning false");
        check(SupportLibReflectionUtil.factoryCalls == 1
                && Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(fallback.view)),
                "did not fall back to Chromium support-lib boundary");
        fallback.destroy();

        // 3. Neither androidx.webkit nor WebView provider supports MUTE_AUDIO -> no-op.
        WebNode.AudioMute.reset();
        WebViewFeature.supported = false;
        WebViewCompat.calls = 0;
        SupportLibReflectionUtil.reset("VISUAL_STATE_CALLBACK");

        WebNode unsupported = new WebNode(new Context(), REPORTER);
        configure(unsupported, startMuted);
        check(WebViewCompat.calls == 0 && SupportLibReflectionUtil.mutedByView.isEmpty()
                && unsupported.view.loadUrlCalls == 1,
                "unsupported fallback called mute or broke loading");
        unsupported.destroy();
    }

    private static void configure(WebNode node, byte[] payload) throws Exception {
        node.configure(new DataInputStream(new ByteArrayInputStream(payload)), true, null, 0, 1);
    }

    private static byte[] readFrame(DataInputStream in) throws Exception {
        int n = in.readInt();
        byte[] buf = new byte[n];
        in.readFully(buf);
        return buf;
    }

    private static void check(boolean ok, String message) {
        if (!ok) throw new AssertionError(message);
    }
}
