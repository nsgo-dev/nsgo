package dev.oneo.nsgo;

import android.content.Context;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** An engine whose process is a list of what Java wrote it, as BackgroundRefreshService reaches the real one. */
final class NsgoEngine {
    static final List<NsgoEngine> live = new ArrayList<>();
    static int started;
    /** Has every write fail, as a process that ended before its run reached it. */
    static boolean refuseWrites;
    final List<String> written = new ArrayList<>();
    boolean alive, destroyed, served;

    NsgoEngine(Context context) {}

    static NsgoEngine running() {
        for (NsgoEngine e : live) {
            if (e.isAlive()) return e;
        }
        return null;
    }

    synchronized void start(ProcessBuilder builder) throws IOException {
        started++;
        alive = true;
        live.add(this);
    }

    void serveWithoutSurface() { served = true; }

    synchronized boolean isAlive() { return alive && !destroyed; }

    boolean write(int kind, byte[] payload) {
        if (kind != Protocol.BACKGROUND_REFRESH) throw new AssertionError("kind " + kind);
        if (refuseWrites) return false;
        written.add(new String(payload, StandardCharsets.UTF_8));
        return true;
    }

    void destroy() {
        BackgroundRefreshService.ownerEnded(this);
        synchronized (this) {
            destroyed = true;
        }
        live.remove(this);
    }
}
