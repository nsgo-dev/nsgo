package androidx.webkit;

import android.webkit.WebView;
import java.util.IdentityHashMap;
import java.util.Map;

public final class WebViewCompat {
    public static final Map<WebView, Boolean> mutedByView = new IdentityHashMap<>();
    public static int calls;

    public static void setAudioMuted(WebView webView, boolean mute) {
        calls++;
        mutedByView.put(webView, mute);
    }

    public static boolean isAudioMuted(WebView webView) {
        return Boolean.TRUE.equals(mutedByView.get(webView));
    }
}
