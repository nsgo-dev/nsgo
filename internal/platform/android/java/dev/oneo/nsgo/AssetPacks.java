package dev.oneo.nsgo;

import android.content.Context;

import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.Arrays;
import java.util.Collections;
import java.util.Map;
import java.util.TreeMap;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.function.Consumer;

/**
 * Reports the asset packs Google Play downloaded after install, fast-follow ones, to mobile.AssetPackReady and
 * mobile.OpenAssetPackFile (EXT_ASSET_PACKS, ASSET_PACKS, assetpacks_play.go). Only Play's Asset Delivery SDK
 * (com.google.android.play:asset-delivery) knows where they are; an embedding Gradle host supplies it, and this
 * reaches it by reflection, as the runtime bundles no Play bytecode. Without it, packs come only from split APKs.
 */
final class AssetPacks {
    /** AssetPackStatus.COMPLETED. */
    static final int COMPLETED = 4;
    /** AssetPackStatus.FAILED and CANCELED: Play ended a download without the pack, so the process may ask for it again. WAITING_FOR_WIFI and REQUIRES_USER_CONFIRMATION are left out: Play resumes the first itself, and asking again answers neither. */
    static final int FAILED = 5, CANCELED = 6;
    /** AssetPackStorageMethod.STORAGE_FILES: the pack's files are in a directory, not an installed split APK. */
    static final int STORAGE_FILES = 0;

    interface Writer { void write(int kind, byte[] payload); }

    /** The SDK's AssetPackManager, or a test's. */
    interface Client {
        /** The downloaded packs' assets directories by name, leaving out packs installed as split APKs. */
        Map<String, String> locations() throws Exception;
        /** Calls completed, on any thread, whenever a pack finishes downloading, and ended with a pack's name whenever Play fails or cancels its download. */
        void listen(Runnable completed, Consumer<String> ended) throws Exception;
        void fetch(String name) throws Exception;
    }

    interface Loader { Client load(Context context); }

    private static final Object lock = new Object();
    private static Loader loader = SDK::load;
    private static Client client;
    private static boolean loaded;
    private static Writer writer;
    private static byte[] last;
    /** Lists and sends the packs one report at a time, in the order they were asked for, off the threads that read messages and run Play's listeners, as listing them reads the disk. */
    private static final ExecutorService worker = Executors.newSingleThreadExecutor(r -> {
        Thread t = new Thread(r, "NsgoAssetPacks");
        t.setDaemon(true);
        return t;
    });

    private AssetPacks() {}

    /** Replaces the SDK with a test's client, or with null restores it, forgetting what the previous one reported. */
    static void setLoader(Loader l) {
        synchronized (lock) {
            loader = l != null ? l : SDK::load;
            client = null;
            loaded = false;
            writer = null;
            last = null;
        }
    }

    /** Handles one EXT_ASSET_PACKS message, the bytes after its kind, from a process whose messages writer sends. */
    static void handle(Context context, DataInputStream in, Writer w) throws IOException {
        int op = in.readUnsignedByte();
        String name = op == Protocol.ASSET_PACKS_FETCH ? Protocol.readString(in) : null;
        Client c;
        synchronized (lock) {
            if (!loaded) {
                loaded = true;
                Context app = context == null ? null : context.getApplicationContext();
                client = loader.load(app != null ? app : context);
                if (client != null) {
                    try {
                        client.listen(() -> report(null), AssetPacks::report);
                    } catch (Exception | LinkageError error) {
                        client = null;
                    }
                }
            }
            c = client;
            if (op == Protocol.ASSET_PACKS_WATCH) {
                writer = w;
                last = null;
            }
        }
        if (c == null) return;
        if (op == Protocol.ASSET_PACKS_WATCH) {
            report(null);
        } else if (name != null) {
            try {
                c.fetch(name);
            } catch (Exception | LinkageError ignored) {
                // The pack stays not ready; Play retries fast-follow downloads itself.
            }
        }
    }

    /** Sends the downloaded packs to the process watching them, unless it already has the same list and ended is null; ended names a pack whose download Play failed or canceled, which the process may then ask for again. */
    static void report(String ended) {
        worker.execute(() -> send(ended));
    }

    /** Waits until the reports asked for so far are sent; only AssetPacksCheck calls it, as nothing in the runtime waits for a report. */
    static void settle() throws Exception {
        worker.submit(() -> {}).get(1, TimeUnit.MINUTES);
    }

    private static void send(String ended) {
        Client c;
        synchronized (lock) {
            c = client;
            if (c == null || writer == null) return;
        }
        Map<String, String> locations;
        try {
            locations = c.locations();
        } catch (Exception | LinkageError error) {
            return;
        }
        byte[] list = encode(locations);
        Writer w;
        synchronized (lock) {
            if (writer == null || (ended == null && Arrays.equals(list, last))) return;
            last = list;
            w = writer;
        }
        ByteArrayOutputStream payload = new ByteArrayOutputStream();
        payload.write(list, 0, list.length);
        DataOutputStream d = new DataOutputStream(payload);
        try {
            Protocol.writeString(d, ended == null ? "" : ended);
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        w.write(Protocol.ASSET_PACKS, payload.toByteArray());
    }

    /** ASSET_PACKS's list: a count, then each pack's name and assets directory, in name order; the payload follows it with the name of the pack whose download ended, or an empty string. */
    static byte[] encode(Map<String, String> locations) {
        TreeMap<String, String> sorted = new TreeMap<>();
        if (locations != null) {
            for (Map.Entry<String, String> e : locations.entrySet()) {
                if (e.getKey() != null && e.getValue() != null) sorted.put(e.getKey(), e.getValue());
            }
        }
        ByteArrayOutputStream bytes = new ByteArrayOutputStream();
        DataOutputStream d = new DataOutputStream(bytes);
        try {
            d.writeInt(sorted.size());
            for (Map.Entry<String, String> e : sorted.entrySet()) {
                Protocol.writeString(d, e.getKey());
                Protocol.writeString(d, e.getValue());
            }
        } catch (IOException impossible) {
            throw new AssertionError(impossible);
        }
        return bytes.toByteArray();
    }

    /** Play's Asset Delivery SDK, reached by reflection. */
    private static final class SDK implements Client {
        final Object manager;
        final Method packLocations, storage, assetsPath, register, fetch, status, packName;
        final Class<?> listener;

        SDK(Context context) throws ReflectiveOperationException {
            Class<?> factory = Class.forName("com.google.android.play.core.assetpacks.AssetPackManagerFactory");
            Class<?> managerClass = Class.forName("com.google.android.play.core.assetpacks.AssetPackManager");
            Class<?> location = Class.forName("com.google.android.play.core.assetpacks.AssetPackLocation");
            Class<?> state = Class.forName("com.google.android.play.core.assetpacks.AssetPackState");
            listener = Class.forName("com.google.android.play.core.assetpacks.AssetPackStateUpdateListener");
            packLocations = managerClass.getMethod("getPackLocations");
            storage = location.getMethod("packStorageMethod");
            assetsPath = location.getMethod("assetsPath");
            register = managerClass.getMethod("registerListener", listener);
            fetch = managerClass.getMethod("fetch", java.util.List.class);
            status = state.getMethod("status");
            packName = state.getMethod("name");
            manager = factory.getMethod("getInstance", Context.class).invoke(null, context);
            if (manager == null) throw new ReflectiveOperationException("no AssetPackManager");
        }

        static Client load(Context context) {
            if (context == null) return null;
            try { return new SDK(context); }
            catch (ReflectiveOperationException | LinkageError error) { return null; }
        }

        public Map<String, String> locations() throws Exception {
            Map<?, ?> all = (Map<?, ?>) packLocations.invoke(manager);
            TreeMap<String, String> dirs = new TreeMap<>();
            if (all == null) return dirs;
            for (Map.Entry<?, ?> e : all.entrySet()) {
                Object at = e.getValue();
                if (!(e.getKey() instanceof String) || at == null) continue;
                if (((Integer) storage.invoke(at)) != STORAGE_FILES) continue;
                Object path = assetsPath.invoke(at);
                if (path instanceof String) dirs.put((String) e.getKey(), (String) path);
            }
            return dirs;
        }

        public void listen(Runnable completed, Consumer<String> ended) throws Exception {
            Object callback = Proxy.newProxyInstance(listener.getClassLoader(), new Class<?>[]{listener}, (proxy, method, args) -> {
                switch (method.getName()) {
                    case "hashCode": return System.identityHashCode(proxy);
                    case "equals": return proxy == args[0];
                    case "toString": return "NsgoAssetPackListener";
                    case "onStateUpdate":
                        try {
                            if (args != null && args.length == 1 && args[0] != null) {
                                switch ((Integer) status.invoke(args[0])) {
                                    case COMPLETED: completed.run(); break;
                                    case FAILED: case CANCELED:
                                        Object pack = packName.invoke(args[0]);
                                        if (pack instanceof String) ended.accept((String) pack);
                                        break;
                                    default: break;
                                }
                            }
                        } catch (ReflectiveOperationException | LinkageError | ClassCastException ignored) {
                            // A state the SDK cannot describe changes nothing.
                        }
                        return null;
                    default: return null;
                }
            });
            register.invoke(manager, callback);
        }

        public void fetch(String name) throws Exception {
            fetch.invoke(manager, Collections.singletonList(name));
        }
    }
}
