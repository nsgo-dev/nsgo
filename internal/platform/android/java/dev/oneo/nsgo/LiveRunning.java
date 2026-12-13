package dev.oneo.nsgo;

import java.util.LinkedHashMap;
import java.util.Map;
import java.util.function.Supplier;

/**
 * The Live Activities that run, by ID to kind, which LiveUpdates keeps as it posts and cancels them and as the user dismisses them, apart from Android's classes so that a JVM test runs it. The notification manager applies posts and cancels on a thread of its own, so its list can miss a start just made and still hold an end: it only recovers the activities of earlier processes, as the process starts, and, while the app may not show them, drops those the system took away with no dismissal, as it does when the user turns off the app's notifications.
 */
final class LiveRunning {
    private final Map<String, String> running = new LinkedHashMap<>();
    private boolean loaded;

    /** Takes the activities the notification manager lists, the first time, for those an earlier process started. */
    synchronized void load(Supplier<Map<String, String>> listed) {
        if (loaded) return;
        loaded = true;
        running.putAll(listed.get());
    }

    /** Records that the activity id runs as kind, as it is started or updated. */
    synchronized void started(String id, String kind) {
        running.put(id, kind);
    }

    /** Records that the activity id no longer runs, as it is ended or dismissed. */
    synchronized void ended(String id) {
        running.remove(id);
    }

    /** The activities that run; while they may not show, only those the notification manager lists. */
    synchronized Map<String, String> running(Supplier<Map<String, String>> listed, boolean enabled) {
        load(listed);
        if (!enabled) running.keySet().retainAll(listed.get().keySet());
        return new LinkedHashMap<>(running);
    }
}
