package android.media;

import java.util.HashMap;
import java.util.Map;

public class MediaFormat {
    public static final String KEY_MIME = "mime", KEY_DURATION = "durationUs", KEY_SAMPLE_RATE = "sample-rate",
            KEY_CHANNEL_COUNT = "channel-count", KEY_PCM_ENCODING = "pcm-encoding";
    private final Map<String, Object> values = new HashMap<>();

    public boolean containsKey(String key) { return values.containsKey(key); }
    public String getString(String key) { return (String) values.get(key); }
    public int getInteger(String key) { return (Integer) values.get(key); }
    public long getLong(String key) { return (Long) values.get(key); }
    public void setString(String key, String v) { values.put(key, v); }
    public void setInteger(String key, int v) { values.put(key, v); }
    public void setLong(String key, long v) { values.put(key, v); }
}
