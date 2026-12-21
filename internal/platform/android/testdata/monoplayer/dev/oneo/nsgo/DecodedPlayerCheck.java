package dev.oneo.nsgo;

import android.media.AudioAttributes;
import android.media.AudioTrack;
import android.os.Handler;

import java.util.concurrent.TimeUnit;

/** Runs DecodedPlayer, the engine of mono players, on PCM sources through fake codecs and checks what reaches the track. */
public final class DecodedPlayerCheck {
    static final int RATE = 8000;
    static final float LEFT = 0.5f, RIGHT = -0.25f;

    static final class Events implements PlayerEngine.Listener {
        final Handler media = new Handler();
        final StringBuilder log = new StringBuilder();
        String code = "";

        public void prepared(PlayerEngine e) { log.append("prepared;"); }
        public void completed(PlayerEngine e) { log.append("completed;"); }
        public void sought(PlayerEngine e) { log.append("sought;"); }
        public void buffering(PlayerEngine e, boolean b) { log.append("buffering;"); }
        public void failed(PlayerEngine e, String code, String message) { this.code = code; log.append("failed;"); }

        /** Runs the looper's callbacks until one names what. */
        void await(String what) throws InterruptedException {
            long deadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(10);
            while (!log.toString().contains(what + ";")) {
                Runnable r = media.queue.poll(deadline - System.nanoTime(), TimeUnit.NANOSECONDS);
                if (r == null) throw new AssertionError("no " + what + " after " + log);
                r.run();
            }
        }
    }

    static short[] source(int frames, int channels) {
        short[] pcm = new short[frames * channels];
        for (int f = 0; f < frames; f++) {
            for (int c = 0; c < channels; c++) pcm[f * channels + c] = (short) ((c == 0 ? LEFT : RIGHT) * 32768);
        }
        return pcm;
    }

    static DecodedPlayer open(Events events, short[] pcm, int channels, boolean mono, boolean audio) {
        return new DecodedPlayer(extractor -> {
            extractor.pcm = pcm;
            extractor.channels = channels;
            extractor.rate = RATE;
            extractor.audio = audio;
        }, new AudioAttributes(), null, mono, events.media, events);
    }

    static AudioTrack lastTrack() {
        synchronized (AudioTrack.made) {
            return AudioTrack.made.get(AudioTrack.made.size() - 1);
        }
    }

    /** Plays the source through and returns the frames written before the silence that lets a short source finish. */
    static float[] played(short[] pcm, int channels, boolean mono, long seek) throws Exception {
        Events events = new Events();
        DecodedPlayer p = open(events, pcm, channels, mono, true);
        p.prepareAsync();
        events.await("prepared");
        check(p.hasAudio(), "hasAudio");
        long duration = (long) (pcm.length / channels) * 1000 / RATE;
        check(p.duration() == duration, "duration " + p.duration() + ", want " + duration);
        if (seek > 0) {
            p.seekTo(seek);
            check(p.position() == seek, "position during the seek " + p.position());
            events.await("sought");
            check(p.position() == seek, "position after the seek " + p.position());
        }
        p.setVolume(0.5f);
        p.start();
        check(p.isPlaying(), "isPlaying after start");
        events.await("completed");
        check(!p.isPlaying(), "isPlaying after the end");
        check(p.position() == duration, "position at the end " + p.position());
        AudioTrack track = lastTrack();
        check(track.volume == 0.5f, "track volume " + track.volume);
        p.release();
        int real = 0;
        while (real < track.samples.size() && track.samples.get(real) != 0) real++;
        float[] out = new float[real];
        for (int i = 0; i < real; i++) out[i] = track.samples.get(i);
        return out;
    }

    public static void main(String[] args) throws Exception {
        float[] in = {1, 0, 0.5f, -0.5f, 0, 0, 0, 0.6f, 0.3f, 0, 0, 0};
        float[] out = new float[4];
        DecodedPlayer.mix(in, 0, 2, 6, 2, true, out, 0);
        checkNear(out, new float[] {1f / 6, 1f / 6, 0.15f, 0.15f}, "six channels averaged");
        DecodedPlayer.mix(in, 0, 2, 6, 2, false, out, 0);
        checkNear(out, new float[] {1, 0, 0, 0.6f}, "six channels' first two");

        int frames = RATE; // One second, in many packets.
        float average = (LEFT + RIGHT) / 2;
        float[] mono = played(source(frames, 2), 2, true, 0);
        check(lastTrack().format.getChannelCount() == 2, "a stereo source plays on a stereo track");
        check(mono.length == frames * 2, "mono frames " + mono.length / 2 + ", want " + frames);
        for (float s : mono) check(Math.abs(s - average) < 1e-4, "a mono sample " + s + ", want " + average);

        float[] stereo = played(source(frames, 2), 2, false, 0);
        check(stereo.length == frames * 2, "stereo frames " + stereo.length / 2);
        for (int i = 0; i < stereo.length; i += 2) {
            check(Math.abs(stereo[i] - LEFT) < 1e-4 && Math.abs(stereo[i + 1] - RIGHT) < 1e-4,
                    "a stereo frame " + stereo[i] + ", " + stereo[i + 1]);
        }

        // A seek to 300 ms, inside a packet, drops the frames before it.
        float[] sought = played(source(frames, 2), 2, true, 300);
        int left = frames - RATE * 300 / 1000;
        check(sought.length == left * 2, "frames after the seek " + sought.length / 2 + ", want " + left);

        float[] single = played(source(frames / 2, 1), 1, true, 0);
        check(lastTrack().format.getChannelCount() == 1, "a mono source plays on a mono track");
        check(single.length == frames / 2, "mono source frames " + single.length);

        // Starting after the end starts over from the beginning, as MediaPlayer does.
        Events events = new Events();
        DecodedPlayer p = open(events, source(frames / 4, 2), 2, true, true);
        p.prepareAsync();
        events.await("prepared");
        p.start();
        events.await("completed");
        events.log.setLength(0);
        AudioTrack track = lastTrack();
        int first = track.samples.size();
        p.start();
        events.await("completed");
        int again = 0;
        for (int i = first; i < track.samples.size() && track.samples.get(i) != 0; i++) again++;
        check(again == frames / 4 * 2, "replayed frames " + again / 2);
        p.release();

        Events none = new Events();
        open(none, source(16, 2), 2, true, false).prepareAsync();
        none.await("failed");
        check(none.code.equals("decode"), "a source without audio fails with " + none.code);

        System.out.println("ok");
    }

    static void checkNear(float[] got, float[] want, String what) {
        for (int i = 0; i < want.length; i++) check(Math.abs(got[i] - want[i]) < 1e-6, what + ": " + java.util.Arrays.toString(got));
    }

    static void check(boolean ok, String what) {
        if (!ok) throw new AssertionError(what);
    }
}
