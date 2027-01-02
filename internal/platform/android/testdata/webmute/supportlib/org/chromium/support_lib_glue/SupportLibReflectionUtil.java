package org.chromium.support_lib_glue;

import android.webkit.WebView;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.IdentityHashMap;
import java.util.List;
import java.util.Map;

/**
 * Stand-in for Chromium's SupportLibReflectionUtil that enforces boundary
 * declaring-class names and records per-WebView setAudioMuted calls.
 */
public final class SupportLibReflectionUtil {
    public static String[] supportedFeatures = new String[0];
    public static boolean throwOnMute;
    public static int factoryCalls;
    public static int featureChecks;
    public static final Map<WebView, Boolean> mutedByView = new IdentityHashMap<>();
    public static final List<String> log = new ArrayList<>();

    public static void reset(String... features) {
        supportedFeatures = features != null ? features : new String[0];
        throwOnMute = false;
        factoryCalls = 0;
        featureChecks = 0;
        mutedByView.clear();
        log.clear();
    }

    public static InvocationHandler createWebViewProviderFactory() {
        factoryCalls++;
        return (proxy, method, args) -> {
            if (!"org.chromium.support_lib_boundary.WebViewProviderFactoryBoundaryInterface"
                    .equals(method.getDeclaringClass().getName())) {
                throw new IllegalStateException("unexpected factory declaring class: " + method.getDeclaringClass().getName());
            }
            switch (method.getName()) {
                case "getSupportedFeatures":
                    featureChecks++;
                    return supportedFeatures;
                case "createWebView": {
                    WebView view = (WebView) args[0];
                    return (InvocationHandler) (p, m, a) -> {
                        if (!"org.chromium.support_lib_boundary.WebViewProviderBoundaryInterface"
                                .equals(m.getDeclaringClass().getName())) {
                            throw new IllegalStateException("unexpected provider declaring class: " + m.getDeclaringClass().getName());
                        }
                        if ("setAudioMuted".equals(m.getName())) {
                            boolean mute = (Boolean) a[0];
                            if (throwOnMute) throw new UnsupportedOperationException("provider rejected mute");
                            mutedByView.put(view, mute);
                            log.add("set:" + mute + ":loads=" + view.loadUrlCalls);
                            return null;
                        }
                        if ("isAudioMuted".equals(m.getName())) {
                            return Boolean.TRUE.equals(mutedByView.get(view));
                        }
                        throw new NoSuchMethodException(m.toString());
                    };
                }
                default:
                    throw new NoSuchMethodException(method.toString());
            }
        };
    }
}
