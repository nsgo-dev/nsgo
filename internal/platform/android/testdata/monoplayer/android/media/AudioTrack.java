package android.media;

import java.util.ArrayList;
import java.util.List;

/** Plays what it is given at once while playing, and records it. */
public class AudioTrack {
    public static final int MODE_STREAM = 1, STATE_INITIALIZED = 1, PLAYSTATE_PAUSED = 2, PLAYSTATE_PLAYING = 3;
    public static final int WRITE_NON_BLOCKING = 1;
    public static final List<AudioTrack> made = new ArrayList<>();
    public final AudioFormat format;
    public final List<Float> samples = new ArrayList<>();
    private volatile int state = PLAYSTATE_PAUSED;
    private volatile long head, sinceFlush;
    private PlaybackParams params = new PlaybackParams();
    public volatile float volume = 1;

    AudioTrack(AudioFormat format) {
        this.format = format;
        synchronized (made) { made.add(this); }
    }

    public static int getMinBufferSize(int rate, int mask, int encoding) { return 1024; }

    public int getState() { return STATE_INITIALIZED; }
    public int getPlayState() { return state; }
    public int getBufferSizeInFrames() { return 512; }
    public void play() { state = PLAYSTATE_PLAYING; head = sinceFlush; }
    public void pause() { state = PLAYSTATE_PAUSED; }
    public synchronized void flush() { head = sinceFlush = 0; }
    public void release() {}
    public void setVolume(float v) { volume = v; }
    public PlaybackParams getPlaybackParams() { return params; }
    public void setPlaybackParams(PlaybackParams p) { params = p; }
    public boolean setPreferredDevice(AudioDeviceInfo d) { return true; }

    public synchronized int getPlaybackHeadPosition() { return (int) head; }

    public synchronized int write(float[] data, int offset, int size, int mode) {
        if (state != PLAYSTATE_PLAYING) return 0;
        for (int i = 0; i < size; i++) samples.add(data[offset + i]);
        sinceFlush += size / format.getChannelCount();
        head = sinceFlush;
        return size;
    }

    public static class Builder {
        private AudioFormat format;
        public Builder setAudioAttributes(AudioAttributes a) { return this; }
        public Builder setAudioFormat(AudioFormat f) { format = f; return this; }
        public Builder setBufferSizeInBytes(int n) { return this; }
        public Builder setTransferMode(int m) { return this; }
        public AudioTrack build() { return new AudioTrack(format); }
    }
}
