package dev.oneo.nsgo;

import android.content.Context;
import android.content.Intent;
import android.content.pm.ShortcutInfo;
import android.content.pm.ShortcutManager;
import android.graphics.drawable.Icon;
import android.net.Uri;
import android.util.Log;

import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * Manages dynamic Android launcher shortcuts through ShortcutManager
 * (core.SetShortcuts) and validates incoming shortcut launch intents for both
 * static manifest shortcuts (res/xml/shortcuts.xml) and dynamic shortcuts.
 */
final class Shortcuts {
    private static final String TAG = "NSGoShortcuts";

    /** Intent action shared by static shortcuts.xml entries and dynamic ShortcutInfo intents. */
    static final String ACTION = "dev.oneo.nsgo.ACTION_SHORTCUT";
    /** Intent extra carrying the shortcut's unique identifier. */
    static final String EXTRA_ID = "dev.oneo.nsgo.shortcut_id";

    private Shortcuts() {}

    /** Handles an EXT_APP_SHORTCUTS JSON command on NsgoEngine's reader thread. */
    static void message(Context context, NsgoEngine owner, byte[] payload) {
        long seq = 0;
        String error = "";
        try {
            JSONObject cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
            seq = cmd.optLong("seq");
            error = apply(context, cmd.optJSONArray("shortcuts"));
        } catch (JSONException e) {
            error = "invalid shortcuts command: " + e.getMessage();
        }
        sendReply(owner, seq, error);
    }

    /** Replaces the app's dynamic shortcuts through ShortcutManager. Returns "" on success. */
    static String apply(Context context, JSONArray items) {
        ShortcutManager manager = context.getSystemService(ShortcutManager.class);
        if (manager == null) {
            return "unavailable";
        }
        List<ShortcutInfo> dynamic = new ArrayList<>();
        int count = items == null ? 0 : items.length();
        int maxCount = manager.getMaxShortcutCountPerActivity();
        if (maxCount > 0 && count > maxCount) {
            count = maxCount;
        }
        for (int i = 0; i < count; i++) {
            JSONObject item = items.optJSONObject(i);
            if (item == null) continue;
            String id = item.optString("id", "");
            String title = item.optString("title", "");
            String subtitle = item.optString("subtitle", "");
            String iconName = item.optString("icon", "");
            String link = item.optString("link", "");
            if (id.isEmpty() || title.isEmpty() || link.isEmpty()) continue;

            Intent intent = new Intent(ACTION, Uri.parse(link), context, NsgoActivity.class);
            intent.putExtra(EXTRA_ID, id);

            ShortcutInfo.Builder builder = new ShortcutInfo.Builder(context, id)
                    .setShortLabel(title)
                    .setIntent(intent)
                    .setRank(i);
            if (!subtitle.isEmpty()) {
                builder.setLongLabel(subtitle);
            }
            Icon icon = resolveIcon(context, iconName);
            if (icon != null) {
                builder.setIcon(icon);
            }
            dynamic.add(builder.build());
        }
        try {
            if (!manager.setDynamicShortcuts(dynamic)) {
                return "rate limited by system";
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "setDynamicShortcuts failed", e);
            return e.getMessage() != null ? e.getMessage() : "failed to set dynamic shortcuts";
        }
        return "";
    }

    /**
     * Validates an incoming ACTION_SHORTCUT intent against the app's registered
     * manifest, dynamic and pinned shortcuts so third-party apps cannot forge
     * arbitrary links through the exported launcher activity. Reports shortcut
     * usage to ShortcutManager when accepted and returns the link, or null.
     */
    static String resolveLink(Context context, Intent intent) {
        if (intent == null || !ACTION.equals(intent.getAction())) {
            return null;
        }
        Uri uri = intent.getData();
        if (uri == null || uri.getScheme() == null) {
            return null;
        }
        String shortcutId = intent.getStringExtra(EXTRA_ID);
        ShortcutManager manager = context.getSystemService(ShortcutManager.class);
        if (manager == null) {
            return null;
        }
        String matchedId = findMatchingShortcut(manager.getManifestShortcuts(), shortcutId, uri);
        if (matchedId == null) {
            matchedId = findMatchingShortcut(manager.getDynamicShortcuts(), shortcutId, uri);
        }
        if (matchedId == null) {
            matchedId = findMatchingShortcut(manager.getPinnedShortcuts(), shortcutId, uri);
        }
        if (matchedId == null) {
            return null;
        }
        try {
            manager.reportShortcutUsed(matchedId);
        } catch (RuntimeException ignored) {
        }
        return uri.toString();
    }

    private static String findMatchingShortcut(List<ShortcutInfo> shortcuts, String wantedId, Uri wantedUri) {
        if (shortcuts == null) return null;
        for (int i = 0; i < shortcuts.size(); i++) {
            ShortcutInfo info = shortcuts.get(i);
            if (info == null) continue;
            String id = info.getId();
            if (wantedId != null && !wantedId.isEmpty() && !wantedId.equals(id)) {
                continue;
            }
            if (intentMatchesUri(info, wantedUri)) {
                return id;
            }
        }
        return null;
    }

    private static boolean intentMatchesUri(ShortcutInfo info, Uri wantedUri) {
        Intent primary = info.getIntent();
        if (primary != null && wantedUri.equals(primary.getData())) {
            return true;
        }
        Intent[] intents = info.getIntents();
        if (intents != null) {
            for (int i = 0; i < intents.length; i++) {
                if (intents[i] != null && wantedUri.equals(intents[i].getData())) {
                    return true;
                }
            }
        }
        return false;
    }

    private static Icon resolveIcon(Context context, String iconName) {
        int resId = 0;
        if (iconName != null && !iconName.isEmpty()) {
            resId = context.getResources().getIdentifier(iconName, "drawable", context.getPackageName());
            if (resId == 0) {
                resId = context.getResources().getIdentifier(iconName, "mipmap", context.getPackageName());
            }
        }
        if (resId == 0) {
            resId = context.getApplicationInfo().icon;
        }
        if (resId == 0) {
            return null;
        }
        return Icon.createWithResource(context, resId);
    }

    private static void sendReply(NsgoEngine owner, long seq, String error) {
        try {
            JSONObject reply = new JSONObject();
            reply.put("seq", seq);
            if (error != null && !error.isEmpty()) {
                reply.put("error", error);
            }
            owner.write(Protocol.APP_SHORTCUTS_REPLY, reply.toString().getBytes(StandardCharsets.UTF_8));
        } catch (JSONException e) {
            Log.w(TAG, "encoding shortcut reply failed", e);
        }
    }
}
