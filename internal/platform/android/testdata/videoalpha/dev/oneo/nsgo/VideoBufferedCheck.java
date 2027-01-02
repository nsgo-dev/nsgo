package dev.oneo.nsgo;

import android.content.Context;
import android.graphics.SurfaceTexture;
import android.media.MediaPlayer;
import android.os.Handler;
import java.io.ByteArrayInputStream;
import java.io.ByteArrayOutputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/**
 * Verifies VideoNode buffered progress reporting via MediaPlayer.OnBufferingUpdateListener:
 * preloading while paused, duration derivation once prepared, 0% vs unknown distinction,
 * deduplication, seek refresh, source-change reset, and failure/dispose suppression.
 */
public final class VideoBufferedCheck {
    private static final class BufferedEvent {
        final long bufferedMs;
        final long durationMs;
        final float fraction;
        final boolean known;

        BufferedEvent(long bufferedMs, long durationMs, float fraction, boolean known) {
            this.bufferedMs = bufferedMs;
            this.durationMs = durationMs;
            this.fraction = fraction;
            this.known = known;
        }

        @Override
        public String toString() {
            return "{buffered=" + bufferedMs + ",dur=" + durationMs + ",frac=" + fraction + ",known=" + known + "}";
        }
    }

    private static void require(boolean ok, String why) {
        if (!ok) throw new AssertionError(why);
    }

    private static byte[] config(String source, boolean paused) throws Exception {
        ByteArrayOutputStream raw = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(raw);
        byte[] src = source.getBytes(StandardCharsets.UTF_8);
        out.writeInt(src.length);
        out.write(src);
        out.writeByte((paused ? 1 : 0) | (1 << 1)); // paused, muted
        out.writeFloat(1.0f);
        out.writeFloat(1.0f);
        out.writeByte(Protocol.RESIZE_CONTAIN);
        out.writeInt(250);
        out.writeByte(0);
        out.writeInt(0);
        out.flush();
        return raw.toByteArray();
    }

    public static void main(String[] args) throws Exception {
        Context context = new Context();
        Handler ui = new Handler();
        List<BufferedEvent> buffered = new ArrayList<>();
        List<Integer> otherEvents = new ArrayList<>();
        VideoNode.Reporter reporter = new VideoNode.Reporter() {
            @Override public boolean wants(int kind) { return true; }
            @Override public void report(int kind, String text, long time, long duration,
                    int width, int height, int index, boolean buffering) {
                otherEvents.add(kind);
            }
            @Override public void reportBuffered(long bufferedMs, long durationMs, float fraction, boolean known) {
                buffered.add(new BufferedEvent(bufferedMs, durationMs, fraction, known));
            }
        };

        VideoNode node = new VideoNode(context, ui, reporter);
        SurfaceTexture texture = new SurfaceTexture();
        node.texture = texture;
        node.onSurfaceTextureAvailable(texture, 1, 1);

        // 1. Preloading while paused before onPrepared: fraction-only update works when duration is 0.
        MediaPlayer.nextDuration = 120_000;
        node.configure(new DataInputStream(new ByteArrayInputStream(config("https://example.com/a.mp4", true))));
        MediaPlayer mp1 = MediaPlayer.lastInstance;
        require(node.getBufferPercentage() == 0, "initial getBufferPercentage must be 0");
        mp1.triggerBufferingUpdate(25);
        require(buffered.size() == 1, "expected 1 preload buffered event, got " + buffered);
        require(buffered.get(0).known && buffered.get(0).bufferedMs == 0 && buffered.get(0).durationMs == 0
                && buffered.get(0).fraction == 0.25f, "unexpected preload event: " + buffered.get(0));
        require(node.getBufferPercentage() == 25, "getBufferPercentage = " + node.getBufferPercentage());

        // Duplicate 25% before prepared is deduplicated.
        mp1.triggerBufferingUpdate(25);
        require(buffered.size() == 1, "duplicate preload percent must be deduplicated: " + buffered);

        // 2. Once prepared, duration becomes known and bufferedMs is derived from percentage.
        mp1.triggerPrepared();
        require(buffered.size() == 2, "expected refreshed buffered event after prepared, got " + buffered);
        require(buffered.get(1).known && buffered.get(1).bufferedMs == 30_000
                && buffered.get(1).durationMs == 120_000 && buffered.get(1).fraction == 0.25f,
                "unexpected post-prepared event: " + buffered.get(1));

        // 3. 0% buffered is reported with known=true (distinct from unknown).
        mp1.triggerBufferingUpdate(0);
        require(buffered.size() == 3, "expected 0% buffered event, got " + buffered);
        require(buffered.get(2).known && buffered.get(2).bufferedMs == 0
                && buffered.get(2).durationMs == 120_000 && buffered.get(2).fraction == 0f,
                "unexpected 0% event: " + buffered.get(2));

        // 4. Seek updates & >100% clamping.
        node.seek(60_000);
        mp1.triggerBufferingUpdate(75);
        mp1.triggerSeekComplete();
        mp1.triggerBufferingUpdate(150);
        mp1.triggerBufferingUpdate(100); // duplicate of clamped 100
        require(buffered.size() == 5, "expected 75% and clamped 100%, got " + buffered);
        require(buffered.get(3).bufferedMs == 90_000 && buffered.get(3).fraction == 0.75f,
                "unexpected 75% event: " + buffered.get(3));
        require(buffered.get(4).bufferedMs == 120_000 && buffered.get(4).fraction == 1f,
                "unexpected 100% event: " + buffered.get(4));
        require(!otherEvents.contains(Protocol.EVENT_BUFFER), "OnBuffered updates must stay separate from EVENT_BUFFER");

        // 5. Negative percent resets to unknown once.
        mp1.triggerBufferingUpdate(-1);
        mp1.triggerBufferingUpdate(-1);
        require(buffered.size() == 6 && !buffered.get(5).known, "negative percent must reset to unknown once: " + buffered);

        // Restore a known percent before switching source.
        mp1.triggerBufferingUpdate(50);
        require(buffered.size() == 7 && buffered.get(6).known, "expected 50% event, got " + buffered);

        // 6. Source change resets buffered progress to unknown once and ignores late updates from released mp1.
        node.configure(new DataInputStream(new ByteArrayInputStream(config("https://example.com/b.mp4", false))));
        MediaPlayer mp2 = MediaPlayer.lastInstance;
        require(buffered.size() == 8 && !buffered.get(7).known && buffered.get(7).bufferedMs == 0
                && buffered.get(7).durationMs == 0 && buffered.get(7).fraction == 0f,
                "source change must reset buffered progress to unknown: " + buffered);
        mp1.triggerBufferingUpdate(90); // stale player must be ignored
        require(buffered.size() == 8, "released player must not emit buffered updates: " + buffered);

        // Source change while already unknown emits no duplicate unknown event.
        node.configure(new DataInputStream(new ByteArrayInputStream(config("https://example.com/c.mp4", false))));
        MediaPlayer mp3 = MediaPlayer.lastInstance;
        require(buffered.size() == 8, "source change while unknown must not duplicate unknown: " + buffered);

        // 7. Failed source suppresses further buffered updates.
        mp3.triggerPrepared();
        mp3.triggerBufferingUpdate(40);
        require(buffered.size() == 9 && buffered.get(8).known, "expected 40% before error, got " + buffered);
        mp3.triggerError(1, -1004);
        mp3.triggerBufferingUpdate(60);
        require(buffered.size() == 9, "failed source must suppress buffered updates: " + buffered);

        // 8. Destroyed node suppresses buffered updates and emits no reset on teardown.
        node.configure(new DataInputStream(new ByteArrayInputStream(config("https://example.com/d.mp4", false))));
        MediaPlayer mp4 = MediaPlayer.lastInstance;
        require(buffered.size() == 10 && !buffered.get(9).known, "new source after failure must reset unknown: " + buffered);
        mp4.triggerPrepared();
        mp4.triggerBufferingUpdate(30);
        require(buffered.size() == 11 && buffered.get(10).known, "expected 30% on mp4, got " + buffered);
        node.destroy();
        mp4.triggerBufferingUpdate(80);
        require(buffered.size() == 11, "destroyed node must not emit buffered events: " + buffered);
    }
}
