package com.google.android.play.core.assetpacks;

import java.util.List;
import java.util.Map;

public interface AssetPackManager {
    Map<String, AssetPackLocation> getPackLocations();
    void registerListener(AssetPackStateUpdateListener listener);
    Object fetch(List<String> packs);
}
