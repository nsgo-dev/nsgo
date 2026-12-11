package android.os;

import java.util.ArrayList;
import java.util.List;

/** The main thread, which the check runs by hand: posts and delayed posts wait in one queue until it drains them. */
public class Handler {
    public static final List<Runnable> queue = new ArrayList<>();
    public Handler(Looper looper) {}
    public boolean post(Runnable r) { queue.add(r); return true; }
    public boolean postDelayed(Runnable r, long delay) { queue.add(r); return true; }
    public static void drain() {
        while (!queue.isEmpty()) queue.remove(0).run();
    }
}
