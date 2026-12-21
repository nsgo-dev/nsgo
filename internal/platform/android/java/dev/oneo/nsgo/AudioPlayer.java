package dev.oneo.nsgo;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.media.AudioAttributes;
import android.media.AudioDeviceInfo;
import android.media.AudioFocusRequest;
import android.media.AudioManager;
import android.os.Build;
import android.os.Handler;

import java.io.FileNotFoundException;
import java.io.IOException;

/**
 * One long audio source. All calls and callbacks belong to the engine's media looper. MediaPlayer plays it unless
 * mono output is on, which needs a DecodedPlayer to mix it down: turning mono on moves a player there at its position.
 */
final class AudioPlayer implements PlayerEngine.Listener {
    private static final long LOAD_TIMEOUT = 60000;
    private static final int PLAYBACK = 1;
    private static final int VOICE_CHAT = 3;

    final int owner, id;
    private final Audio audio;
    private final Context context;
    private final Handler media;
    private final AudioAttributes attributes;
    private final int session;
    private final long interval;
    /** loopStart is where a loop starts over once a pass ends, at loopEnd or the end of the track (driver.AudioLoopEnd), in milliseconds. */
    private final long loopStart, loopEnd;
    private String source;
    private String sourceError = "", sourceMessage = "";
    private PlayerEngine player;
    private boolean prepareWanted, prepared, wanted, playing, loop, ended;
    /** mono is the engine's mono output; reopening is set while a player moves to a DecodedPlayer, which reports no second open; decodeFailed sends a source the decoder could not open to MediaPlayer, in stereo. */
    private boolean mono, reopening, decodeFailed;
    private boolean pendingSeek, seeking, listeningForRoute, transientLoss;
    private float volume, rate;
    private long position, duration;
    // One seek is in flight. The newest request waits, so its completion
    // cannot accidentally acknowledge an earlier seek's position to Go.
    private int seeks, seekingNumber, appliedSeeks, laps;
    private AudioFocusRequest focus;
    private boolean holdsCommMode;
    private AudioDeviceInfo preferredDevice;
    private final Runnable progress = this::progress;
    private final Runnable loopEndCheck = this::loopEndCheck;
    private final Runnable timeout = () -> fail(
            AudioSource.remote(source) ? "network" : "failed", "audio preparation timed out");
    private final BroadcastReceiver route = new BroadcastReceiver() {
        @Override
        public void onReceive(Context ignored, Intent intent) {
            if (playing && AudioManager.ACTION_AUDIO_BECOMING_NOISY.equals(intent.getAction())) {
                fail("failed", "the audio output went away");
            }
        }
    };

    AudioPlayer(Audio audio, Context context, Handler media, int owner, int id, String source,
            float volume, float rate, boolean loop, long loopStart, long loopEnd, int session, long interval, long position,
            boolean mono) {
        this.audio = audio;
        this.mono = mono;
        this.context = context;
        this.media = media;
        this.owner = owner;
        this.id = id;
        this.source = source;
        this.volume = volume;
        this.rate = rate;
        this.loop = loop;
        this.loopStart = Math.max(0, loopStart);
        this.loopEnd = Math.max(0, loopEnd);
        this.session = session;
        this.interval = Math.max(16, interval);
        this.position = position;
        this.pendingSeek = position > 0;
        if (session == VOICE_CHAT) {
            attributes = new AudioAttributes.Builder()
                    .setUsage(AudioAttributes.USAGE_VOICE_COMMUNICATION)
                    .setContentType(AudioAttributes.CONTENT_TYPE_SPEECH)
                    .build();
        } else {
            attributes = new AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA)
                    .setContentType(session == 0 ? AudioAttributes.CONTENT_TYPE_MUSIC : AudioAttributes.CONTENT_TYPE_SPEECH)
                    .build();
        }
    }

    void setPreferredDevice(AudioDeviceInfo device) {
        preferredDevice = device;
        if (player != null) {
            try {
                player.setPreferredDevice(device);
            } catch (RuntimeException ignored) {
            }
        }
    }

    void file(String path, String code, String message) {
        source = path;
        sourceError = code;
        sourceMessage = message;
        if (prepareWanted) prepare();
    }

    void preload() {
        prepareWanted = true;
        prepare();
    }

    void play(boolean playbackAllowed) {
        if (!playbackAllowed) {
            if (wanted || playing) pause(Audio.PAUSE_SYSTEM);
            else report(Audio.PAUSED, false, Audio.PAUSE_SYSTEM);
            return;
        }
        transientLoss = false;
        wanted = true;
        preload();
        if (prepared) start();
    }

    private void prepare() {
        if (player != null || source == null) return;
        prepareWanted = false;
        if (!sourceError.isEmpty()) {
            fail(sourceError, sourceMessage);
            return;
        }
        try {
            if (mono && !decodeFailed) {
                String from = source;
                player = new DecodedPlayer(extractor -> AudioSource.extractor(context, extractor, from),
                        attributes, preferredDevice, true, media, this);
            } else {
                player = new MediaEngine(context, source, attributes, preferredDevice, this);
            }
            player.prepareAsync();
            media.postDelayed(timeout, LOAD_TIMEOUT);
        } catch (FileNotFoundException | SecurityException e) {
            fail(AudioSource.remote(source) ? "network" : "not-supported", e.toString());
        } catch (IOException | IllegalArgumentException e) {
            fail(AudioSource.remote(source) ? "network" : "decode", e.toString());
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    /** setMono follows audio.SetMonoOutput: turning it on moves a MediaPlayer's source to a DecodedPlayer at its position. */
    void setMono(boolean on) {
        mono = on;
        if (player == null) return;
        player.setMono(on);
        if (!on || player.mixes() || decodeFailed) return;
        media.removeCallbacks(timeout);
        media.removeCallbacks(loopEndCheck);
        if (prepared && !ended && !seeking && !pendingSeek) {
            try {
                position = player.position();
            } catch (RuntimeException ignored) {
            }
        }
        pendingSeek = !ended && (pendingSeek || seeking || position > 0);
        boolean wasPrepared = prepared;
        PlayerEngine old = player;
        player = null;
        old.release();
        prepared = seeking = false;
        reopening = wasPrepared;
        prepare();
    }

    @Override
    public void buffering(PlayerEngine engine, boolean buffering) {
        if (engine == player) report(Audio.BUFFER, buffering);
    }

    @Override
    public void failed(PlayerEngine engine, String code, String message) {
        if (engine != player) return;
        if (engine.mixes() && !prepared) {
            // A source the decoder cannot open plays through MediaPlayer, in stereo.
            decodeFailed = true;
            media.removeCallbacks(timeout);
            player = null;
            engine.release();
            prepare();
            return;
        }
        fail(code, message);
    }

    @Override
    public void prepared(PlayerEngine p) {
        if (p != player) return;
        media.removeCallbacks(timeout);
        try {
            if (!p.hasAudio()) {
                fail("decode", "the source has no audio track");
                return;
            }
            prepared = true;
            duration = p.duration();
            p.setVolume(volume);
            if (reopening) reopening = false;
            else report(Audio.OPENED, false);
            if (pendingSeek) applySeek();
            else start();
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    private void start() {
        if (!wanted || !prepared || seeking || pendingSeek) return;
        try {
            if (!holdFocus()) {
                fail("not-allowed", "Android refused audio focus");
                return;
            }
            if (session == VOICE_CHAT && !holdsCommMode) {
                Audio.acquireCommunicationMode(context);
                holdsCommMode = true;
            }
            if (ended) position = 0;
            ended = false;
            if (!player.isPlaying()) player.start();
            applyRate();
            if (!playing) {
                setPlaying(true);
                watchRoute();
                report(Audio.PLAYING, false);
                scheduleProgress();
            }
            scheduleLoopEnd();
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    private void setPlaying(boolean active) {
        if (playing == active) return;
        playing = active;
        audio.playerPlayingChanged(active ? 1 : -1);
    }

    void pause() {
        pause(Audio.PAUSE_APP, true);
    }

    void pause(int reason) {
        pause(reason, true);
    }

    private void pause(int reason, boolean abandonFocus) {
        if (!wanted && !playing) return;
        wanted = false;
        if (abandonFocus) transientLoss = false;
        if (playing) {
            try {
                player.pause();
                if (!seeking && !pendingSeek) position = player.position();
            } catch (RuntimeException e) {
                fail("failed", e.toString());
                return;
            }
        }
        setPlaying(false);
        releaseOutput(abandonFocus);
        report(Audio.PAUSED, false, reason);
    }

    void seek(long target) {
        position = Math.max(0, target);
        pendingSeek = true;
        seeks++;
        applySeek();
    }

    private void applySeek() {
        if (!prepared || seeking) return;
        try {
            if (ended) player.pause(); // Start from the seek after PlaybackCompleted.
            ended = false;
            pendingSeek = false;
            seeking = true;
            seekingNumber = seeks;
            player.seekTo(duration > 0 ? Math.min(position, duration) : position);
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    @Override
    public void sought(PlayerEngine p) {
        if (p != player || !seeking) return;
        seeking = false;
        appliedSeeks = seekingNumber;
        if (pendingSeek) {
            applySeek();
            return;
        }
        try {
            position = p.position();
            report(Audio.PROGRESS, false);
            start();
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    void set(float volume, float rate, boolean loop) {
        this.volume = volume;
        this.rate = rate;
        this.loop = loop;
        if (!prepared) return;
        try {
            player.setVolume(volume);
            if (playing) applyRate();
            scheduleLoopEnd();
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    private void applyRate() {
        player.setRate(rate);
    }

    @Override
    public void completed(PlayerEngine p) {
        if (p != player || !playing || seeking || pendingSeek) return;
        if (loop) {
            try {
                // A loop starts over at its LoopStart, within the track (driver.AudioLoopStart), with the short gap of a seek.
                position = loopFrom();
                laps++;
                if (position > 0) p.seekTo(position);
                p.start();
                applyRate();
                report(Audio.PROGRESS, false);
                scheduleProgress();
                scheduleLoopEnd();
            } catch (RuntimeException e) {
                fail("failed", e.toString());
            }
            return;
        }
        ended = true;
        wanted = false;
        setPlaying(false);
        position = duration;
        releaseOutput(true);
        report(Audio.ENDED, false);
    }

    private void scheduleProgress() {
        media.removeCallbacks(progress);
        media.postDelayed(progress, interval);
    }

    /** loopFrom is where a loop starts over: loopStart inside the track, else 0 (driver.AudioLoopStart). */
    private long loopFrom() {
        return loopStart < duration ? loopStart : 0;
    }

    /** loopTo is where a loop's pass ends: loopEnd after loopFrom inside the track, else the track's end (driver.AudioLoopEnd). */
    private long loopTo() {
        return loopEnd <= loopFrom() || loopEnd >= duration ? duration : loopEnd;
    }

    /** scheduleLoopEnd wakes a playing loop as it should reach a loop end before the track's end, which MediaPlayer plays past, at its rate. */
    private void scheduleLoopEnd() {
        media.removeCallbacks(loopEndCheck);
        if (!playing || !loop || !prepared || seeking || pendingSeek || loopTo() >= duration) return;
        long left = loopTo() - player.position();
        media.postDelayed(loopEndCheck, Math.max(1, (long) (left / Math.max(rate, 0.5f))));
    }

    /** loopEndCheck starts a loop over at its loop end before the track's end, with the short gap of a seek, as at the track's end. */
    private void loopEndCheck() {
        if (!playing || !loop || !prepared || seeking || pendingSeek || loopTo() >= duration) return;
        try {
            if (player.position() < loopTo() - 1) {
                scheduleLoopEnd();
                return;
            }
            laps++;
            position = loopFrom();
            pendingSeek = true;
            applySeek();
            report(Audio.PROGRESS, false);
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    private void progress() {
        if (!playing) return;
        try {
            if (prepared && !seeking && !pendingSeek) {
                position = player.position();
                report(Audio.PROGRESS, false);
            }
            scheduleProgress();
        } catch (RuntimeException e) {
            fail("failed", e.toString());
        }
    }

    private boolean holdFocus() {
        if ((session != PLAYBACK && session != VOICE_CHAT) || focus != null) return true;
        AudioManager manager = context.getSystemService(AudioManager.class);
        if (manager == null) return false;
        AudioFocusRequest request = new AudioFocusRequest.Builder(AudioManager.AUDIOFOCUS_GAIN_TRANSIENT)
                .setAudioAttributes(attributes)
                .setWillPauseWhenDucked(true)
                .setOnAudioFocusChangeListener(change -> {
                    if (focus == null) return;
                    if (change == AudioManager.AUDIOFOCUS_LOSS) {
                        pause(Audio.PAUSE_SYSTEM, true);
                        audio.reportInterruption(owner, Audio.INTERRUPTION_BEGAN, false);
                    } else if (change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT
                            || change == AudioManager.AUDIOFOCUS_LOSS_TRANSIENT_CAN_DUCK) {
                        transientLoss = true;
                        pause(Audio.PAUSE_SYSTEM, false);
                        audio.reportInterruption(owner, Audio.INTERRUPTION_BEGAN, false);
                    } else if (change == AudioManager.AUDIOFOCUS_GAIN && transientLoss) {
                        transientLoss = false;
                        audio.reportInterruption(owner, Audio.INTERRUPTION_ENDED, true);
                    }
                }, media)
                .build();
        if (manager.requestAudioFocus(request) != AudioManager.AUDIOFOCUS_REQUEST_GRANTED) return false;
        focus = request;
        return true;
    }

    private void watchRoute() {
        if (listeningForRoute) return;
        IntentFilter filter = new IntentFilter(AudioManager.ACTION_AUDIO_BECOMING_NOISY);
        if (Build.VERSION.SDK_INT >= 33) {
            context.registerReceiver(route, filter, null, media, Context.RECEIVER_NOT_EXPORTED);
        } else {
            context.registerReceiver(route, filter, null, media);
        }
        listeningForRoute = true;
    }

    private void releaseOutput(boolean abandonFocus) {
        media.removeCallbacks(progress);
        media.removeCallbacks(loopEndCheck);
        if (abandonFocus && focus != null) {
            AudioManager manager = context.getSystemService(AudioManager.class);
            if (manager != null) manager.abandonAudioFocusRequest(focus);
            focus = null;
        }
        if (abandonFocus && holdsCommMode) {
            holdsCommMode = false;
            Audio.releaseCommunicationMode(context);
        }
        if (listeningForRoute) {
            context.unregisterReceiver(route);
            listeningForRoute = false;
        }
    }

    void close() {
        media.removeCallbacks(timeout);
        transientLoss = false;
        releaseOutput(true);
        if (player != null) {
            PlayerEngine p = player;
            player = null;
            p.release();
        }
        setPlaying(false);
        wanted = prepared = seeking = prepareWanted = false;
    }

    private void fail(String code, String message) {
        if (ended) position = 0;
        ended = false;
        pendingSeek = pendingSeek || seeking || position > 0;
        close();
        audio.failure(owner, id, code, message);
    }

    private void report(int phase, boolean buffering) {
        report(phase, buffering, 0);
    }

    private void report(int phase, boolean buffering, int extra) {
        audio.report(owner, id, phase, duration * 1000, position * 1000, 0,
                appliedSeeks, laps, buffering, "", "", 0, extra);
    }
}
