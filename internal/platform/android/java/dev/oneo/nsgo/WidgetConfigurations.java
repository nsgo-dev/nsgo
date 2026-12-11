package dev.oneo.nsgo;

import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.util.ArrayList;
import java.util.Collections;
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
}
