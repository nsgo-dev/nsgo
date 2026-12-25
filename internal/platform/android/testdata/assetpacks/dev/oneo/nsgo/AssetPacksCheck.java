package dev.oneo.nsgo;

import android.content.Context;
import com.google.android.play.core.assetpacks.AssetPackLocation;
import com.google.android.play.core.assetpacks.AssetPackManagerFactory;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.Collections;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.function.Consumer;

/** Drives AssetPacks against a stub of Play's Asset Delivery SDK, printing ok. */
public final class AssetPacksCheck {
    static final List<String> reports = Collections.synchronizedList(new ArrayList<>());

    static void write(int kind, byte[] payload) {
        if (kind != Protocol.ASSET_PACKS) throw new AssertionError("kind " + kind);
        try {
            DataInputStream in = new DataInputStream(new ByteArrayInputStream(payload));
            StringBuilder s = new StringBuilder();
            for (int n = in.readInt(); n > 0; n--) {
                s.append(Protocol.readString(in)).append('=').append(Protocol.readString(in)).append(';');
            }
            String ended = Protocol.readString(in);
            if (!ended.isEmpty()) s.append('!').append(ended);
            if (in.available() != 0) throw new AssertionError("trailing bytes");
            reports.add(s.toString());
        } catch (IOException e) {
            throw new AssertionError(e);
        }
    }

    static DataInputStream op(int op, String name) throws IOException {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        d.writeByte(op);
        if (name != null) Protocol.writeString(d, name);
        return new DataInputStream(new ByteArrayInputStream(bytes.toByteArray()));
    }

    static void expect(String... want) throws Exception {
        AssetPacks.settle();
        if (!reports.equals(List.of(want))) throw new AssertionError("reports " + reports + ", want " + List.of(want));
    }

    public static void main(String[] args) throws Exception {
        Context context = new Context();

        // Without the SDK, nothing is reported or fetched.
        AssetPacks.setLoader(c -> null);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_FETCH, "voices"), AssetPacksCheck::write);
        AssetPacks.report(null);
        expect();

        AssetPackManagerFactory.Fake play = AssetPackManagerFactory.manager;
        play.locations.put("voices", new AssetPackLocation(AssetPacks.STORAGE_FILES, "/data/voices/assets"));
        play.locations.put("levels", new AssetPackLocation(1, null)); // an install-time split APK
        AssetPacks.setLoader(null);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        expect("voices=/data/voices/assets;");
        if (play.listeners.size() != 1) throw new AssertionError("listeners " + play.listeners.size());

        play.update("music", 2); // DOWNLOADING
        play.locations.put("music", new AssetPackLocation(AssetPacks.STORAGE_FILES, "/data/music/assets"));
        play.update("music", AssetPacks.COMPLETED);
        play.update("music", AssetPacks.COMPLETED); // the same packs again
        expect("voices=/data/voices/assets;", "music=/data/music/assets;voices=/data/voices/assets;");

        // A download Play fails or cancels sends the same packs again with the pack's name, so the process may ask for it again; one that waits for Wi-Fi or the user sends nothing, as Play resumes it or asking again cannot.
        play.update("maps", AssetPacks.FAILED);
        play.update("maps", 7); // WAITING_FOR_WIFI
        play.update("maps", 9); // REQUIRES_USER_CONFIRMATION
        play.update("maps", AssetPacks.CANCELED);
        String both = "music=/data/music/assets;voices=/data/voices/assets;";
        expect("voices=/data/voices/assets;", both, both + "!maps", both + "!maps");
        reports.subList(2, 4).clear();

        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_FETCH, "maps"), AssetPacksCheck::write);
        if (!play.fetched.equals(List.of("maps"))) throw new AssertionError("fetched " + play.fetched);

        // A process that connects again is told the packs again; the listener is not registered twice.
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        AssetPacks.settle();
        if (reports.size() != 3 || play.listeners.size() != 1) throw new AssertionError("reconnect " + reports + " " + play.listeners.size());
        ordered(context);
        System.out.println("ok");
    }

    /** A pack that completes while an earlier list is still being read is reported after it, and the list is read off the thread that handles messages. */
    static void ordered(Context context) throws Exception {
        CountDownLatch reading = new CountDownLatch(1), release = new CountDownLatch(1);
        Runnable[] completed = new Runnable[1];
        Map<String, String> dirs = new TreeMap<>();
        AssetPacks.setLoader(c -> new AssetPacks.Client() {
            int calls;
            public Map<String, String> locations() throws Exception {
                Map<String, String> snapshot;
                synchronized (dirs) {
                    snapshot = new TreeMap<>(dirs);
                    calls++;
                }
                if (calls == 1) {
                    reading.countDown();
                    if (!release.await(1, TimeUnit.MINUTES)) throw new AssertionError("never released");
                }
                return snapshot;
            }
            public void listen(Runnable done, Consumer<String> ended) { completed[0] = done; }
            public void fetch(String name) {}
        });
        reports.clear();
        Thread handler = new Thread(() -> {
            try {
                AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
            } catch (IOException e) {
                throw new AssertionError(e);
            }
        });
        handler.start();
        handler.join(TimeUnit.MINUTES.toMillis(1));
        if (handler.isAlive()) throw new AssertionError("handle waited for the packs to be listed");
        if (!reading.await(1, TimeUnit.MINUTES)) throw new AssertionError("the packs were never listed");
        synchronized (dirs) {
            dirs.put("music", "/data/music/assets");
        }
        Thread listener = new Thread(completed[0]);
        listener.start();
        listener.join(TimeUnit.MINUTES.toMillis(1));
        release.countDown();
        expect("", "music=/data/music/assets;");
        AssetPacks.setLoader(null);
    }
}
