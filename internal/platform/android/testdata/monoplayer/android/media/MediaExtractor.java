package android.media;

import java.nio.ByteBuffer;
import java.nio.ByteOrder;

/** Serves a source of 16-bit PCM (DecodedPlayerCheck.source) in packets of 256 frames. */
public class MediaExtractor {
    public static final int SEEK_TO_PREVIOUS_SYNC = 0;
    public static final int PACKET = 256;
    public short[] pcm;
    public int channels, rate;
    public boolean audio = true;
    private int frame;

    public int getTrackCount() { return 1; }

    public MediaFormat getTrackFormat(int i) {
        MediaFormat f = new MediaFormat();
        f.setString(MediaFormat.KEY_MIME, audio ? "audio/raw" : "video/raw");
        f.setInteger(MediaFormat.KEY_SAMPLE_RATE, rate);
        f.setInteger(MediaFormat.KEY_CHANNEL_COUNT, channels);
        f.setLong(MediaFormat.KEY_DURATION, (long) (pcm.length / channels) * 1000000L / rate);
        return f;
    }

    public void selectTrack(int i) {}

    public int readSampleData(ByteBuffer buffer, int offset) {
        int frames = Math.min(PACKET, pcm.length / channels - frame);
        if (frames <= 0) return -1;
        buffer.clear();
        buffer.order(ByteOrder.nativeOrder());
        for (int i = 0; i < frames * channels; i++) buffer.putShort(pcm[frame * channels + i]);
        buffer.flip();
        return frames * channels * 2;
    }

    public long getSampleTime() { return (long) frame * 1000000L / rate; }

    public boolean advance() { frame += PACKET; return true; }

    public void seekTo(long timeUs, int mode) {
        // The previous sync sample: a packet boundary at or before the time.
        frame = (int) (timeUs * rate / 1000000L) / PACKET * PACKET;
    }

    public void release() {}
}
