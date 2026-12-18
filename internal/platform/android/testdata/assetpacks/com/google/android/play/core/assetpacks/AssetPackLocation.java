package com.google.android.play.core.assetpacks;

public final class AssetPackLocation {
    private final int storage;
    private final String assets;
    public AssetPackLocation(int storage, String assets) { this.storage = storage; this.assets = assets; }
    public int packStorageMethod() { return storage; }
    public String assetsPath() { return assets; }
}
