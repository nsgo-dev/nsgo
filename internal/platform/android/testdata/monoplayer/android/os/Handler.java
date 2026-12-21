package android.os;

import java.util.concurrent.LinkedBlockingQueue;

/** Queues what is posted for the check to run, as the media looper would. */
public class Handler {
    public final LinkedBlockingQueue<Runnable> queue = new LinkedBlockingQueue<>();

    public boolean post(Runnable r) { return queue.add(r); }
    public boolean postDelayed(Runnable r, long delayMillis) { return true; }
    public void removeCallbacks(Runnable r) {}
}
