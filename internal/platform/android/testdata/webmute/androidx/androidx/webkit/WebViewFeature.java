package androidx.webkit;

public final class WebViewFeature {
    public static final String MUTE_AUDIO = "MUTE_AUDIO";

    public static boolean supported;
    public static int checkCalls;

    public static boolean isFeatureSupported(String feature) {
        checkCalls++;
        return supported && MUTE_AUDIO.equals(feature);
    }
}
