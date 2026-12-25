package android.media;

import java.nio.ByteBuffer;
import java.util.ArrayDeque;

/** Passes 16-bit PCM through, as a raw audio decoder does. */
public class MediaCodec {
    public static final int INFO_OUTPUT_FORMAT_CHANGED = -2, INFO_TRY_AGAIN_LATER = -1;
    public static final int BUFFER_FLAG_END_OF_STREAM = 4;
    public static MediaFormat lastFormat;

    public static final class BufferInfo {
        public int offset, size, flags;
        public long presentationTimeUs;
    }

    private final ByteBuffer[] buffers = new ByteBuffer[4];
    private final long[] times = new long[4];
    private final int[] sizes = new int[4], flags = new int[4];
    private final ArrayDeque<Integer> free = new ArrayDeque<>(), queued = new ArrayDeque<>();
    private MediaFormat format;
    private boolean formatSent;

    public static MediaCodec createDecoderByType(String mime) {
        if (!mime.startsWith("audio/")) throw new IllegalArgumentException(mime);
        return new MediaCodec();
    }

    public void configure(MediaFormat format, Object surface, Object crypto, int flags) {
        this.format = format;
        lastFormat = format;
        for (int i = 0; i < buffers.length; i++) buffers[i] = ByteBuffer.allocate(1 << 14);
    }

    public void start() { flush(); }

    public void flush() {
        free.clear();
        queued.clear();
        for (int i = 0; i < buffers.length; i++) free.add(i);
    }

    public int dequeueInputBuffer(long timeoutUs) { return free.isEmpty() ? -1 : free.poll(); }

    public ByteBuffer getInputBuffer(int i) { return buffers[i]; }

    public void queueInputBuffer(int i, int offset, int size, long time, int flag) {
        sizes[i] = size;
        times[i] = time;
        flags[i] = flag;
        queued.add(i);
    }

    public int dequeueOutputBuffer(BufferInfo info, long timeoutUs) {
        if (!formatSent) {
            formatSent = true;
            return INFO_OUTPUT_FORMAT_CHANGED;
        }
        Integer i = queued.poll();
        if (i == null) return INFO_TRY_AGAIN_LATER;
        info.offset = 0;
        info.size = sizes[i];
        info.flags = flags[i];
        info.presentationTimeUs = times[i];
        return i;
    }

    public MediaFormat getOutputFormat() { return format; }

    public ByteBuffer getOutputBuffer(int i) {
        ByteBuffer b = buffers[i].duplicate();
        b.position(0);
        b.limit(sizes[i]);
        return b;
    }

    public void releaseOutputBuffer(int i, boolean render) { free.add(i); }

    public void release() {}
}
