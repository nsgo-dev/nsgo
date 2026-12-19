package com.google.android.play.core.assetpacks;

public final class AssetPackState {
    private final String name;
    private final int status;
    public AssetPackState(String name, int status) { this.name = name; this.status = status; }
    public String name() { return name; }
    public int status() { return status; }
}
