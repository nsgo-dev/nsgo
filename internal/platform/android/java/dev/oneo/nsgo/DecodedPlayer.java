package dev.oneo.nsgo;

import android.media.AudioAttributes;
import android.media.AudioDeviceInfo;
import android.media.AudioFormat;
import android.media.AudioTrack;
import android.media.MediaCodec;
import android.media.MediaExtractor;
import android.media.MediaFormat;
import android.media.PlaybackParams;
import android.os.Handler;

import java.io.IOException;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;

/**
 * Plays a player's source by decoding it itself (MediaExtractor, MediaCodec) into a Float32 AudioTrack, so it can
 * average the channels while mono output is on, as MediaPlayer cannot. A worker thread decodes and writes; the
 * media looper's calls only set what the worker reads, and the worker posts the callbacks back to the looper.
 */
final class DecodedPlayer implements PlayerEngine {
    /** Opens the source in the extractor, on the worker. */
    interface Opener {
        void open(MediaExtractor extractor) throws IOException;
    }

    private static final long DEQUEUE_US = 5000;
    private static final long IDLE_MS = 10;

    private final Opener opener;
    private final AudioAttributes attributes;
    private final Handler media;
    private final Listener listener;
    private final Object lock = new Object();

    // Set on the looper, read by the worker, under lock.
    private boolean playing, released, completed;
    private long seekTarget = -1;
    private float volume = 1, rate = 1;
    private AudioDeviceInfo device;
    private volatile boolean mono;

    // The prepared source, set once by the worker before prepared.
    private volatile boolean hasAudio;
    private volatile long duration;

    // The worker's position: base is where the track's frame 0 is in the source, in microseconds.
    private volatile AudioTrack track;
    private volatile int outRate;
    private volatile long base;

    DecodedPlayer(Opener opener, AudioAttributes attributes, AudioDeviceInfo device, boolean mono, Handler media, Listener listener) {
        this.opener = opener;
        this.attributes = attributes;
        this.device = device;
        this.mono = mono;
        this.media = media;
        this.listener = listener;
    }

    /**
     * Mixes frames of interleaved samples from channels into out's outChannels: with mono, every output channel
     * takes the average of the frame's channels; otherwise the first outChannels pass through.
     */
    static void mix(float[] in, int offset, int frames, int channels, int outChannels, boolean mono, float[] out, int outOffset) {
        for (int f = 0; f < frames; f++) {
            int from = offset + f * channels, to = outOffset + f * outChannels;
            if (mono && channels > 1) {
                float sum = 0;
                for (int c = 0; c < channels; c++) sum += in[from + c];
                float average = sum / channels;
                for (int c = 0; c < outChannels; c++) out[to + c] = average;
            } else {
                for (int c = 0; c < outChannels; c++) out[to + c] = in[from + Math.min(c, channels - 1)];
            }
        }
    }

    /** Reads a decoder's output buffer as float samples, from 16-bit or Float32 PCM. */
    static int samples(ByteBuffer buffer, int encoding, float[] out) {
        buffer.order(ByteOrder.nativeOrder());
        if (encoding == AudioFormat.ENCODING_PCM_FLOAT) {
            int n = buffer.remaining() / 4;
            buffer.asFloatBuffer().get(out, 0, n);
            return n;
        }
        int n = buffer.remaining() / 2;
        for (int i = 0; i < n; i++) out[i] = buffer.getShort(buffer.position() + 2 * i) / 32768f;
        return n;
    }

    @Override
    public void prepareAsync() {
        Thread worker = new Thread(this::run, "nsgo-audio-decode");
        worker.setDaemon(true);
        worker.start();
    }

    @Override
    public boolean hasAudio() {
        return hasAudio;
    }

    @Override
    public long duration() {
        return duration;
    }

    @Override
    public long position() {
        synchronized (lock) {
            if (seekTarget >= 0) return seekTarget;
            if (completed) return duration;
        }
        AudioTrack t = track;
        long at = base;
        if (t != null && outRate > 0) at += (t.getPlaybackHeadPosition() & 0xffffffffL) * 1000000L / outRate;
        return Math.min(duration, at / 1000);
    }

    @Override
    public boolean isPlaying() {
        synchronized (lock) {
            return playing;
        }
    }

    @Override
    public void start() {
        synchronized (lock) {
            if (completed && seekTarget < 0) seekTarget = 0; // Starting after the end starts over, as MediaPlayer does.
            completed = false;
            playing = true;
            lock.notifyAll();
        }
    }

    @Override
    public void pause() {
        synchronized (lock) {
            playing = false;
            AudioTrack t = track;
            if (t != null) t.pause();
        }
    }

    @Override
    public void seekTo(long position) {
        synchronized (lock) {
            seekTarget = Math.max(0, position);
            completed = false;
            lock.notifyAll();
        }
    }

    @Override
    public void setVolume(float volume) {
        synchronized (lock) {
            this.volume = volume;
            AudioTrack t = track;
            if (t != null) t.setVolume(volume);
        }
    }

    @Override
    public void setRate(float rate) {
        synchronized (lock) {
            this.rate = rate;
            AudioTrack t = track;
            if (t != null) applyRate(t);
        }
    }

    private void applyRate(AudioTrack t) {
        PlaybackParams params = t.getPlaybackParams();
        if (params.getSpeed() != rate) t.setPlaybackParams(params.setSpeed(rate));
    }

    @Override
    public void setPreferredDevice(AudioDeviceInfo device) {
        synchronized (lock) {
            this.device = device;
            AudioTrack t = track;
            if (t != null) t.setPreferredDevice(device);
        }
    }

    @Override
    public boolean mixes() {
        return true;
    }

    @Override
    public void setMono(boolean mono) {
        this.mono = mono;
    }

    @Override
    public void release() {
        synchronized (lock) {
            released = true;
            playing = false;
            lock.notifyAll();
        }
    }

    private void post(Runnable callback) {
        media.post(() -> {
            synchronized (lock) {
                if (released) return;
            }
            callback.run();
        });
    }

    /** The worker: opens and prepares the source, then decodes and writes it as the looper's calls ask, until released. */
    private void run() {
        MediaExtractor extractor = new MediaExtractor();
        MediaCodec codec = null;
        AudioTrack out = null;
        try {
            MediaFormat format;
            try {
                opener.open(extractor);
                format = audioTrack(extractor);
                if (format == null) {
                    post(() -> listener.failed(this, "decode", "the source has no audio track"));
                    return;
                }
                codec = MediaCodec.createDecoderByType(format.getString(MediaFormat.KEY_MIME));
                codec.configure(format, null, null, 0);
                codec.start();
            } catch (IOException | RuntimeException e) {
                post(() -> listener.failed(this, "decode", e.toString()));
                return;
            }
            hasAudio = true;
            duration = format.containsKey(MediaFormat.KEY_DURATION) ? Math.max(0, format.getLong(MediaFormat.KEY_DURATION) / 1000) : 0;
            post(() -> listener.prepared(this));
            out = decode(extractor, codec);
        } catch (RuntimeException e) {
            post(() -> listener.failed(this, "failed", e.toString()));
        } finally {
            AudioTrack t = out != null ? out : track;
            track = null;
            if (t != null) t.release();
            if (codec != null) codec.release();
            extractor.release();
        }
    }

    private static MediaFormat audioTrack(MediaExtractor extractor) {
        for (int i = 0; i < extractor.getTrackCount(); i++) {
            MediaFormat format = extractor.getTrackFormat(i);
            String mime = format.getString(MediaFormat.KEY_MIME);
            if (mime != null && mime.startsWith("audio/")) {
                extractor.selectTrack(i);
                return format;
            }
        }
        return null;
    }

    /** Decodes until released and returns the track it made, for run to release. */
    private AudioTrack decode(MediaExtractor extractor, MediaCodec codec) {
        MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
        boolean inputDone = false, outputDone = false, padded = false;
        long written = 0; // Frames of the source written to the track since base.
        long skipUntil = 0; // Microseconds of decoded output a seek drops.
        int channels = 0, outChannels = 0, encoding = AudioFormat.ENCODING_PCM_16BIT;
        float[] decoded = new float[0], pending = new float[0];
        int pendingAt = 0, pendingEnd = 0;
        AudioTrack t = null;
        while (true) {
            long seek;
            boolean play;
            synchronized (lock) {
                if (released) return t;
                seek = seekTarget;
                play = playing;
                if (seek < 0 && (!play || (outputDone && (t == null || padded && head(t) >= written)))) {
                    if (play && !completed) {
                        // Every frame has played: the source ended.
                        completed = true;
                        playing = false;
                        if (t != null) t.pause();
                        post(() -> listener.completed(this));
                    }
                    try {
                        lock.wait(IDLE_MS);
                    } catch (InterruptedException e) {
                        return t;
                    }
                    continue;
                }
            }
            if (seek >= 0) {
                if (t != null) {
                    t.pause();
                    t.flush();
                }
                codec.flush();
                extractor.seekTo(seek * 1000, MediaExtractor.SEEK_TO_PREVIOUS_SYNC);
                inputDone = outputDone = padded = false;
                pendingAt = pendingEnd = 0;
                written = 0;
                skipUntil = seek * 1000;
                base = skipUntil;
                synchronized (lock) {
                    if (seekTarget == seek) seekTarget = -1;
                    if (released) return t;
                    if (playing && t != null) t.play();
                }
                post(() -> listener.sought(this));
                continue;
            }
            if (t != null && t.getPlayState() != AudioTrack.PLAYSTATE_PLAYING) {
                synchronized (lock) {
                    if (playing) t.play();
                }
            }
            if (pendingAt < pendingEnd) {
                int n = t.write(pending, pendingAt, pendingEnd - pendingAt, AudioTrack.WRITE_NON_BLOCKING);
                if (n < 0) throw new IllegalStateException("AudioTrack.write failed: " + n);
                pendingAt += n;
                written += n / outChannels;
                if (n == 0) sleep();
                continue;
            }
            if (outputDone) {
                if (!padded && t != null) {
                    // A streaming track starts playing only once its buffer fills, so silence past the end lets a short source's last frames play.
                    float[] silence = new float[t.getBufferSizeInFrames() * outChannels];
                    t.write(silence, 0, silence.length, AudioTrack.WRITE_NON_BLOCKING);
                    padded = true;
                }
                sleep();
                continue;
            }
            if (!inputDone) {
                int in = codec.dequeueInputBuffer(0);
                if (in >= 0) {
                    ByteBuffer buffer = codec.getInputBuffer(in);
                    int size = extractor.readSampleData(buffer, 0);
                    if (size < 0) {
                        codec.queueInputBuffer(in, 0, 0, 0, MediaCodec.BUFFER_FLAG_END_OF_STREAM);
                        inputDone = true;
                    } else {
                        codec.queueInputBuffer(in, 0, size, extractor.getSampleTime(), 0);
                        extractor.advance();
                    }
                }
            }
            int index = codec.dequeueOutputBuffer(info, DEQUEUE_US);
            if (index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                MediaFormat format = codec.getOutputFormat();
                int newChannels = format.getInteger(MediaFormat.KEY_CHANNEL_COUNT);
                int newRate = format.getInteger(MediaFormat.KEY_SAMPLE_RATE);
                encoding = format.containsKey(MediaFormat.KEY_PCM_ENCODING)
                        ? format.getInteger(MediaFormat.KEY_PCM_ENCODING) : AudioFormat.ENCODING_PCM_16BIT;
                if (t == null || newChannels != channels || newRate != outRate) {
                    if (t != null) {
                        // A new layout mid-stream needs a new track: carry the frames already played into base.
                        base += head(t) * 1000000L / outRate;
                        written = 0;
                        t.release();
                    }
                    channels = newChannels;
                    outChannels = Math.min(channels, 2);
                    t = newTrack(newRate, outChannels);
                }
                continue;
            }
            if (index < 0) continue;
            if (t == null) throw new IllegalStateException("the decoder gave no output format");
            ByteBuffer buffer = codec.getOutputBuffer(index);
            buffer.position(info.offset);
            buffer.limit(info.offset + info.size);
            if (decoded.length < info.size / 2) decoded = new float[info.size / 2];
            int frames = samples(buffer, encoding, decoded) / channels;
            int skip = 0;
            if (info.presentationTimeUs < skipUntil) {
                skip = (int) Math.min(frames, (skipUntil - info.presentationTimeUs) * outRate / 1000000L);
            }
            int keep = frames - skip;
            if (pending.length < keep * outChannels) pending = new float[keep * outChannels];
            mix(decoded, skip * channels, keep, channels, outChannels, mono, pending, 0);
            pendingAt = 0;
            pendingEnd = keep * outChannels;
            if ((info.flags & MediaCodec.BUFFER_FLAG_END_OF_STREAM) != 0) outputDone = true;
            codec.releaseOutputBuffer(index, false);
        }
    }

    private static long head(AudioTrack t) {
        return t.getPlaybackHeadPosition() & 0xffffffffL;
    }

    private AudioTrack newTrack(int sampleRate, int outChannels) {
        AudioFormat format = new AudioFormat.Builder()
                .setEncoding(AudioFormat.ENCODING_PCM_FLOAT)
                .setSampleRate(sampleRate)
                .setChannelMask(outChannels == 1 ? AudioFormat.CHANNEL_OUT_MONO : AudioFormat.CHANNEL_OUT_STEREO)
                .build();
        int minimum = AudioTrack.getMinBufferSize(sampleRate, format.getChannelMask(), AudioFormat.ENCODING_PCM_FLOAT);
        // About 200 ms, so a busy worker does not run the track dry.
        int bytes = Math.max(minimum, sampleRate / 5 * outChannels * 4);
        AudioTrack t = new AudioTrack.Builder()
                .setAudioAttributes(attributes)
                .setAudioFormat(format)
                .setBufferSizeInBytes(bytes)
                .setTransferMode(AudioTrack.MODE_STREAM)
                .build();
        if (t.getState() != AudioTrack.STATE_INITIALIZED) {
            t.release();
            throw new IllegalStateException("AudioTrack failed to initialize");
        }
        synchronized (lock) {
            outRate = sampleRate;
            track = t;
            t.setVolume(volume);
            applyRate(t);
            if (device != null) t.setPreferredDevice(device);
            if (playing) t.play();
        }
        return t;
    }

    private static void sleep() {
        try {
            Thread.sleep(5);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
    }
}
