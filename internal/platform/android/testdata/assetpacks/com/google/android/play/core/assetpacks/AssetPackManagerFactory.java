package com.google.android.play.core.assetpacks;

import android.content.Context;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

/** A stand-in for Play's factory whose manager the check drives. */
public final class AssetPackManagerFactory {
    public static final Fake manager = new Fake();

    public static AssetPackManager getInstance(Context context) {
        if (context == null) throw new NullPointerException("context");
        return manager;
    }

    public static final class Fake implements AssetPackManager {
        public final Map<String, AssetPackLocation> locations = new TreeMap<>();
        public final List<AssetPackStateUpdateListener> listeners = new ArrayList<>();
        public final List<String> fetched = new ArrayList<>();

        public Map<String, AssetPackLocation> getPackLocations() { return new TreeMap<>(locations); }
        public void registerListener(AssetPackStateUpdateListener listener) { listeners.add(listener); }
        public Object fetch(List<String> packs) { fetched.addAll(packs); return null; }
        public void update(String name, int status) {
            for (AssetPackStateUpdateListener l : listeners) l.onStateUpdate(new AssetPackState(name, status));
        }
    }
}
