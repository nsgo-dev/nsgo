package dev.oneo.nsgo;

import android.content.Context;
import android.os.Build;
import android.view.ViewGroup;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.WebView;
import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.util.ArrayList;
import java.util.List;
import java.util.function.Consumer;
import org.chromium.support_lib_glue.SupportLibReflectionUtil;

/**
 * Exercises WebNode audio muting without androidx.webkit on the classpath,
 * decoding real Go writeWebConfigWith payloads from stdin and verifying
 * MUTE_AUDIO feature detection, in-place toggling, navigation persistence,
 * renderer-crash replacement, checkpoint restore, and graceful fallbacks.
 */
public final class WebMuteSupportLibCheck {
    private static final List<String> errors = new ArrayList<>();
    private static final WebNode.Reporter REPORTER = new WebNode.Reporter() {
        @Override public void report(int kind, String text, WebNode.Navigation navigation) {}
        @Override public void error(String text, WebNode.Navigation nav, String domain, int code) {
            errors.add(domain + ":" + code + ":" + text);
        }
        @Override public void message(String data, String url) {}
        @Override public void download(String data) {}
        @Override public void askPermissions(String[] permissions, Consumer<Boolean> answer) { answer.accept(false); }
    };

    public static void main(String[] args) throws Exception {
        DataInputStream in = new DataInputStream(System.in);
        byte[] startMuted = readFrame(in);
        byte[] unmuteSameSource = readFrame(in);
        byte[] remuteSameSource = readFrame(in);
        byte[] nextSourceMuted = readFrame(in);
        byte[] checkpointMuted = readFrame(in);

        testSupportedLifecycle(startMuted, unmuteSameSource, remuteSameSource, nextSourceMuted, checkpointMuted);
        testDevFeatureGating(startMuted);
        testUnsupportedProvider(startMuted);
        testMissingClassLoaderAndOldApi(startMuted);
        testThrowingProvider(startMuted);
    }

    private static void testSupportedLifecycle(byte[] startMuted, byte[] unmuteSameSource,
            byte[] remuteSameSource, byte[] nextSourceMuted, byte[] checkpointMuted) throws Exception {
        errors.clear();
        WebNode.AudioMute.reset();
        Build.VERSION.SDK_INT = 35;
        Build.TYPE = "user";
        WebView.webViewClassLoader = WebMuteSupportLibCheck.class.getClassLoader();
        SupportLibReflectionUtil.reset("VISUAL_STATE_CALLBACK", "MUTE_AUDIO");

        Context context = new Context();
        ViewGroup holder = new ViewGroup(context);
        WebNode node = new WebNode(context, REPORTER);
        holder.addView(node.view, new ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT));

        // 1. Initial configure with Muted=true mutes BEFORE initial loadUrl.
        configure(node, startMuted, null, 1);
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(node.view)), "initial WebView not muted");
        check(node.view.loadUrlCalls == 1 && "https://example.com/start".equals(node.view.lastLoadedUrl),
                "initial URL not loaded");
        check(SupportLibReflectionUtil.log.size() == 1 && "set:true:loads=0".equals(SupportLibReflectionUtil.log.get(0)),
                "mute was not applied before initial load: " + SupportLibReflectionUtil.log);

        // 2. Navigating to another page keeps mute enforced on onPageStarted (even if provider cleared it).
        SupportLibReflectionUtil.mutedByView.put(node.view, false);
        node.view.currentUrl = "https://example.com/linked";
        node.view.client.onPageStarted(node.view, "https://example.com/linked", null);
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(node.view)),
                "navigation did not keep WebView muted");

        // 3. Changing Source while Muted remains true reloads and re-applies mute on navigation start.
        SupportLibReflectionUtil.mutedByView.put(node.view, false);
        configure(node, nextSourceMuted, null, 1);
        check(node.view.loadUrlCalls == 2 && "https://example.com/next".equals(node.view.lastLoadedUrl),
                "next source did not load");
        node.view.client.onPageStarted(node.view, "https://example.com/next", null);
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(node.view)),
                "source change navigation did not keep mute");

        // 4. Renderer process crash replaces WebView and mutes fresh WebView BEFORE auto-reload.
        WebView dead = node.view;
        SupportLibReflectionUtil.log.clear();
        check(dead.client.onRenderProcessGone(dead, new RenderProcessGoneDetail() {
            @Override public boolean didCrash() { return true; }
            @Override public int rendererPriorityAtExit() { return 0; }
        }), "onRenderProcessGone returned false");
        WebView fresh = node.view;
        check(fresh != dead, "dead WebView was not replaced");
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(fresh)),
                "replacement WebView after renderer crash lost mute");
        check(!SupportLibReflectionUtil.log.isEmpty() && "set:true:loads=0".equals(SupportLibReflectionUtil.log.get(0)),
                "replacement WebView was not muted before reload: " + SupportLibReflectionUtil.log);
        fresh.client.onPageFinished(fresh, "https://example.com/next");

        // 5. Toggling Muted off updates in place without reloading, and subsequent navigations stay unmuted.
        int loadsBeforeToggle = fresh.loadUrlCalls;
        configure(node, startMuted, null, 1); // align source back to /start (muted=true)
        int loadsAtStart = fresh.loadUrlCalls;
        configure(node, unmuteSameSource, null, 1);
        check(fresh.loadUrlCalls == loadsAtStart, "unmuting reloaded the page");
        check(Boolean.FALSE.equals(SupportLibReflectionUtil.mutedByView.get(fresh)), "WebView was not unmuted");
        fresh.client.onPageStarted(fresh, "https://example.com/after-unmute", null);
        check(Boolean.FALSE.equals(SupportLibReflectionUtil.mutedByView.get(fresh)),
                "navigation re-muted an unmuted WebView");

        // 6. Toggling Muted back on updates in place without reloading.
        configure(node, remuteSameSource, null, 1);
        check(fresh.loadUrlCalls == loadsAtStart && loadsAtStart > loadsBeforeToggle,
                "re-muting reloaded the page");
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(fresh)), "WebView was not re-muted");

        // Provider capability resolution is cached (resolved once across all calls).
        check(SupportLibReflectionUtil.factoryCalls == 1 && SupportLibReflectionUtil.featureChecks == 1,
                "support-lib factory resolved repeatedly: factory=" + SupportLibReflectionUtil.factoryCalls
                        + " features=" + SupportLibReflectionUtil.featureChecks);
        node.destroy();

        // 7. PreserveState checkpoint restore keeps the recreated WebNode muted.
        NativeStateStore store = new NativeStateStore();
        WebNode first = new WebNode(context, REPORTER);
        configure(first, checkpointMuted, store, 42);
        first.view.currentUrl = "https://example.com/checkpoint/step2";
        first.view.historySize = 2;
        NativeStateStore.WebCheckpoint cp = first.checkpoint(true);
        check(cp != null && store.putWeb(0, 42, cp), "failed to save checkpoint");
        first.destroy();

        WebNode restored = new WebNode(context, REPORTER);
        configure(restored, checkpointMuted, store, 42);
        check(restored.view.restoreStateCalls == 1 && restored.view.loadUrlCalls == 0,
                "checkpoint was not restored without reload");
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(restored.view)),
                "restored WebView lost mute state");
        restored.destroy();
    }

    private static void testDevFeatureGating(byte[] startMuted) throws Exception {
        // MUTE_AUDIO:dev is rejected on user builds...
        WebNode.AudioMute.reset();
        Build.TYPE = "user";
        WebView.webViewClassLoader = WebMuteSupportLibCheck.class.getClassLoader();
        SupportLibReflectionUtil.reset("MUTE_AUDIO:dev");
        WebNode userNode = new WebNode(new Context(), REPORTER);
        configure(userNode, startMuted, null, 2);
        check(SupportLibReflectionUtil.mutedByView.isEmpty(), "MUTE_AUDIO:dev accepted on user build");
        userNode.destroy();

        // ...and accepted on userdebug builds.
        WebNode.AudioMute.reset();
        Build.TYPE = "userdebug";
        SupportLibReflectionUtil.reset("MUTE_AUDIO:dev");
        WebNode debugNode = new WebNode(new Context(), REPORTER);
        configure(debugNode, startMuted, null, 3);
        check(Boolean.TRUE.equals(SupportLibReflectionUtil.mutedByView.get(debugNode.view)),
                "MUTE_AUDIO:dev rejected on userdebug build");
        debugNode.destroy();
        Build.TYPE = "user";
    }

    private static void testUnsupportedProvider(byte[] startMuted) throws Exception {
        errors.clear();
        WebNode.AudioMute.reset();
        WebView.webViewClassLoader = WebMuteSupportLibCheck.class.getClassLoader();
        SupportLibReflectionUtil.reset("VISUAL_STATE_CALLBACK", "SAFE_BROWSING_ENABLE");

        WebNode node = new WebNode(new Context(), REPORTER);
        configure(node, startMuted, null, 4);
        node.view.client.onPageStarted(node.view, "https://example.com/start", null);
        check(SupportLibReflectionUtil.mutedByView.isEmpty() && SupportLibReflectionUtil.log.isEmpty(),
                "setAudioMuted called on unsupported provider");
        check(node.view.loadUrlCalls == 1 && errors.isEmpty(),
                "unsupported provider broke loading or reported errors: " + errors);
        node.destroy();
    }

    private static void testMissingClassLoaderAndOldApi(byte[] startMuted) throws Exception {
        errors.clear();
        WebNode.AudioMute.reset();
        WebView.webViewClassLoader = null;
        WebNode noLoader = new WebNode(new Context(), REPORTER);
        configure(noLoader, startMuted, null, 5);
        check(noLoader.view.loadUrlCalls == 1 && errors.isEmpty(), "null classLoader broke loading");
        noLoader.destroy();

        // ClassLoader that hides org.chromium.*
        WebNode.AudioMute.reset();
        WebView.webViewClassLoader = new ClassLoader(null) {};
        WebNode noGlue = new WebNode(new Context(), REPORTER);
        configure(noGlue, startMuted, null, 6);
        check(noGlue.view.loadUrlCalls == 1 && errors.isEmpty(), "missing support_lib_glue broke loading");
        noGlue.destroy();

        // Pre-API 28 guard
        WebNode.AudioMute.reset();
        Build.VERSION.SDK_INT = 27;
        WebView.webViewClassLoader = WebMuteSupportLibCheck.class.getClassLoader();
        SupportLibReflectionUtil.reset("MUTE_AUDIO");
        WebNode oldApi = new WebNode(new Context(), REPORTER);
        configure(oldApi, startMuted, null, 7);
        check(SupportLibReflectionUtil.factoryCalls == 0 && oldApi.view.loadUrlCalls == 1,
                "pre-API 28 invoked support-lib boundary");
        oldApi.destroy();
        Build.VERSION.SDK_INT = 35;
    }

    private static void testThrowingProvider(byte[] startMuted) throws Exception {
        errors.clear();
        WebNode.AudioMute.reset();
        WebView.webViewClassLoader = WebMuteSupportLibCheck.class.getClassLoader();
        SupportLibReflectionUtil.reset("MUTE_AUDIO");
        SupportLibReflectionUtil.throwOnMute = true;

        WebNode node = new WebNode(new Context(), REPORTER);
        configure(node, startMuted, null, 8);
        check(node.view.loadUrlCalls == 1 && errors.isEmpty(),
                "throwing setAudioMuted crashed or emitted errors: " + errors);
        node.destroy();
    }

    private static void configure(WebNode node, byte[] payload, NativeStateStore store, int id) throws Exception {
        node.configure(new DataInputStream(new ByteArrayInputStream(payload)), true, store, 0, id);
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
