package android.content;

import android.media.AudioManager;
import java.io.File;

/** Only the application-context calls the engine makes; no Android UI. */
public class Context {
    public Context getApplicationContext() { return this; }
    public Resources getResources() { return new Resources(); }
    public File getFilesDir() { return new File("."); }
    public Intent registerReceiver(BroadcastReceiver receiver, IntentFilter filter) { return null; }
    public void unregisterReceiver(BroadcastReceiver receiver) {}
    public void registerComponentCallbacks(ComponentCallbacks2 callbacks) {}
    public void unregisterComponentCallbacks(ComponentCallbacks2 callbacks) {}

    public final AudioManager audio = new AudioManager();
    public <T> T getSystemService(Class<T> type) { return type == AudioManager.class ? type.cast(audio) : null; }

    public static final class Resources {
        public Metrics getDisplayMetrics() { return new Metrics(); }
    }

    public static final class Metrics {
        public float density = 1;
    }
}
