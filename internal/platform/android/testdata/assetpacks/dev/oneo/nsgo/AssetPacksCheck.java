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
import java.util.List;

/** Drives AssetPacks against a stub of Play's Asset Delivery SDK, printing ok. */
public final class AssetPacksCheck {
    static final List<String> reports = new ArrayList<>();

    static void write(int kind, byte[] payload) {
        if (kind != Protocol.ASSET_PACKS) throw new AssertionError("kind " + kind);
        try {
            DataInputStream in = new DataInputStream(new ByteArrayInputStream(payload));
            StringBuilder s = new StringBuilder();
            for (int n = in.readInt(); n > 0; n--) {
                s.append(Protocol.readString(in)).append('=').append(Protocol.readString(in)).append(';');
            }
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

    static void expect(String... want) {
        if (!reports.equals(List.of(want))) throw new AssertionError("reports " + reports + ", want " + List.of(want));
    }

    public static void main(String[] args) throws Exception {
        Context context = new Context();

        // Without the SDK, nothing is reported or fetched.
        AssetPacks.setLoader(c -> null);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_FETCH, "voices"), AssetPacksCheck::write);
        AssetPacks.report();
        expect();

        AssetPackManagerFactory.Fake play = AssetPackManagerFactory.manager;
        play.locations.put("voices", new AssetPackLocation(AssetPacks.STORAGE_FILES, "/data/voices/assets"));
        play.locations.put("levels", new AssetPackLocation(1, null)); // an install-time split APK
        AssetPacks.setLoader(null);
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        expect("voices=/data/voices/assets;");
        if (play.listeners.size() != 1) throw new AssertionError("listeners " + play.listeners.size());

        play.update(2); // DOWNLOADING
        play.locations.put("music", new AssetPackLocation(AssetPacks.STORAGE_FILES, "/data/music/assets"));
        play.update(AssetPacks.COMPLETED);
        play.update(AssetPacks.COMPLETED); // the same packs again
        expect("voices=/data/voices/assets;", "music=/data/music/assets;voices=/data/voices/assets;");

        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_FETCH, "maps"), AssetPacksCheck::write);
        if (!play.fetched.equals(List.of("maps"))) throw new AssertionError("fetched " + play.fetched);

        // A process that connects again is told the packs again; the listener is not registered twice.
        AssetPacks.handle(context, op(Protocol.ASSET_PACKS_WATCH, null), AssetPacksCheck::write);
        if (reports.size() != 3 || play.listeners.size() != 1) throw new AssertionError("reconnect " + reports + " " + play.listeners.size());
        System.out.println("ok");
    }
}
