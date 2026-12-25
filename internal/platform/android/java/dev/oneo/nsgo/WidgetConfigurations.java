package dev.oneo.nsgo;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;

/** Names configured widgets' timelines as package widget does, apart from Android's classes so that a JVM test runs it. */
final class WidgetConfigurations {
    private WidgetConfigurations() {}

    /** The directory of a configuration's timeline in its kind's: "" for no parameter picked, else c- and the first half of the SHA-256 of each picked parameter by name, in byte order, as its name and ID, each its length in UTF-8 bytes, ':' and its bytes. Names are ASCII, so String order is byte order. */
    static String directory(Map<String, String> configuration) {
        ArrayList<String> names = new ArrayList<>();
        for (Map.Entry<String, String> e : configuration.entrySet()) {
            if (e.getValue() != null && !e.getValue().isEmpty()) names.add(e.getKey());
        }
        if (names.isEmpty()) return "";
        Collections.sort(names);
        MessageDigest digest;
        try {
            digest = MessageDigest.getInstance("SHA-256");
        } catch (NoSuchAlgorithmException impossible) {
            throw new IllegalStateException(impossible);
        }
        for (String name : names) {
            for (String part : new String[] {name, configuration.get(name)}) {
                byte[] bytes = part.getBytes(StandardCharsets.UTF_8);
                digest.update((bytes.length + ":").getBytes(StandardCharsets.UTF_8));
                digest.update(bytes);
            }
        }
        byte[] sum = digest.digest();
        StringBuilder out = new StringBuilder("c-");
        for (int i = 0; i < 16; i++) out.append(String.format("%02x", sum[i] & 0xff));
        return out.toString();
    }

    /** The edits that move saved configurations ("config." and the widget ID) from restored widgets' old IDs to their new ones, given every saved value: a null value removes its key, any other stores it. One edit per key, so an Editor applies them in any order, even when a new ID is another widget's old one. */
    static Map<String, String> restored(Map<String, ?> saved, int[] oldIds, int[] newIds) {
        LinkedHashMap<String, String> edits = new LinkedHashMap<>();
        if (oldIds == null || newIds == null) return edits;
        int n = Math.min(oldIds.length, newIds.length);
        for (int i = 0; i < n; i++) {
            if (saved.get("config." + oldIds[i]) instanceof String) edits.put("config." + oldIds[i], null);
        }
        for (int i = 0; i < n; i++) {
            Object value = saved.get("config." + oldIds[i]);
            if (value instanceof String) edits.put("config." + newIds[i], (String) value);
        }
        return edits;
    }
}
