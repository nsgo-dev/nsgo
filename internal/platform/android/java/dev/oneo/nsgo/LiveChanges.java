package dev.oneo.nsgo;

import java.util.HashMap;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * The Live Activities LiveUpdates started or ended in the last SETTLE_MS, which the notification manager, applying them on a thread of its own, may not list yet, apart from Android's classes so that a JVM test runs it. Without them the state reported right after a start leaves it out, and package widget, which takes the state's list for the running ones, refuses its next update as ended.
 */
final class LiveChanges {
    /** How long a change waits for the notification manager to list it. */
    static final long SETTLE_MS = 2000;

    /** A change: the kind of one that runs, null for one that ended, and when. */
    private static final class Change {
        final String kind;
        final long at;

        Change(String kind, long at) {
            this.kind = kind;
            this.at = at;
        }
    }

    private final Map<String, Change> changes = new HashMap<>();

    /** Records that the activity id runs as kind, or ended for a null kind, at now. */
    synchronized void put(String id, String kind, long now) {
        changes.put(id, new Change(kind, now));
    }

    /** The activities that run at now, by ID to kind: those listed, the notification manager's, with the changes it does not list yet; a change it lists, or one older than SETTLE_MS, is forgotten. */
    synchronized Map<String, String> running(Map<String, String> listed, long now) {
        Map<String, String> out = new LinkedHashMap<>(listed);
        for (Iterator<Map.Entry<String, Change>> it = changes.entrySet().iterator(); it.hasNext(); ) {
            Map.Entry<String, Change> e = it.next();
            Change c = e.getValue();
            boolean runs = c.kind != null;
            if (listed.containsKey(e.getKey()) == runs || now - c.at >= SETTLE_MS) {
                it.remove();
            } else if (runs) {
                out.put(e.getKey(), c.kind);
            } else {
                out.remove(e.getKey());
            }
        }
        return out;
    }
}
