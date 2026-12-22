package android.media;

public class AudioFormat {
    public static final int ENCODING_PCM_16BIT = 2, ENCODING_PCM_FLOAT = 4;
    public static final int CHANNEL_OUT_MONO = 4, CHANNEL_OUT_STEREO = 12;
    int encoding, rate, mask;

    public int getChannelMask() { return mask; }
    public int getChannelCount() { return mask == CHANNEL_OUT_MONO ? 1 : 2; }

    public static class Builder {
        private final AudioFormat f = new AudioFormat();
        public Builder setEncoding(int e) { f.encoding = e; return this; }
        public Builder setSampleRate(int r) { f.rate = r; return this; }
        public Builder setChannelMask(int m) { f.mask = m; return this; }
        public AudioFormat build() { return f; }
    }
}
