package dev.oneo.nsgo;

import android.media.AudioDeviceInfo;

import java.io.IOException;

/** What plays an AudioPlayer's source: MediaPlayer (MediaEngine), or DecodedPlayer while mono output is on. Calls and callbacks belong to the media looper. */
interface PlayerEngine {
    /** Callbacks an engine posts to the media looper. Each names the engine, so a replaced engine's late callbacks can be told apart. */
    interface Listener {
        void prepared(PlayerEngine engine);

        void completed(PlayerEngine engine);

        void sought(PlayerEngine engine);

        void buffering(PlayerEngine engine, boolean buffering);

        /** code is one of the audio package's failure codes, such as "decode" or "network". */
        void failed(PlayerEngine engine, String code, String message);
    }

    /** Starts preparing the source; prepared or failed follows. */
    void prepareAsync() throws IOException;

    /** Reports whether the prepared source has an audio track. */
    boolean hasAudio();

    /** Returns the prepared source's duration in milliseconds. */
    long duration();

    long position();

    boolean isPlaying();

    void start();

    void pause();

    /** Seeks to position, in milliseconds, to the closest frame; sought follows. */
    void seekTo(long position);

    void setVolume(float volume);

    void setRate(float rate);

    void setPreferredDevice(AudioDeviceInfo device);

    /** Reports whether setMono can mix this engine down to mono. */
    boolean mixes();

    void setMono(boolean mono);

    void release();
}
