package dev.oneo.nsgo;

import android.content.Context;
import android.media.AudioAttributes;
import android.media.AudioDeviceInfo;
import android.media.MediaPlayer;
import android.media.PlaybackParams;

import java.io.IOException;

/** Plays a player's source through MediaPlayer, which streams and buffers any source Android plays but has no way to mix channels down to mono. */
final class MediaEngine implements PlayerEngine {
    private final Context context;
    private final String source;
    private final Listener listener;
    private final MediaPlayer player = new MediaPlayer();
    private boolean prepared;

    MediaEngine(Context context, String source, AudioAttributes attributes, AudioDeviceInfo device, Listener listener) {
        this.context = context;
        this.source = source;
        this.listener = listener;
        player.setAudioAttributes(attributes);
        if (device != null) player.setPreferredDevice(device);
        player.setOnPreparedListener(p -> {
            prepared = true;
            listener.prepared(this);
        });
        player.setOnCompletionListener(p -> listener.completed(this));
        player.setOnSeekCompleteListener(p -> listener.sought(this));
        player.setOnInfoListener((p, what, extra) -> {
            if (what == MediaPlayer.MEDIA_INFO_BUFFERING_START || what == MediaPlayer.MEDIA_INFO_BUFFERING_END) {
                listener.buffering(this, what == MediaPlayer.MEDIA_INFO_BUFFERING_START);
                return true;
            }
            return false;
        });
        player.setOnErrorListener((p, what, extra) -> {
            listener.failed(this, error(what, extra), "media error " + what + " (" + extra + ")");
            return true;
        });
    }

    private String error(int what, int extra) {
        if (what == MediaPlayer.MEDIA_ERROR_SERVER_DIED) return "failed";
        if (extra == MediaPlayer.MEDIA_ERROR_MALFORMED || extra == MediaPlayer.MEDIA_ERROR_UNSUPPORTED) return "decode";
        if (AudioSource.remote(source)
                && (extra == MediaPlayer.MEDIA_ERROR_IO || extra == MediaPlayer.MEDIA_ERROR_TIMED_OUT)) return "network";
        return prepared ? "failed" : "decode";
    }

    @Override
    public void prepareAsync() throws IOException {
        AudioSource.player(context, player, source);
        player.prepareAsync();
    }

    @Override
    public boolean hasAudio() {
        for (MediaPlayer.TrackInfo track : player.getTrackInfo()) {
            if (track.getTrackType() == MediaPlayer.TrackInfo.MEDIA_TRACK_TYPE_AUDIO) return true;
        }
        return false;
    }

    @Override
    public long duration() {
        return Math.max(0, player.getDuration());
    }

    @Override
    public long position() {
        return Math.max(0, player.getCurrentPosition());
    }

    @Override
    public boolean isPlaying() {
        return player.isPlaying();
    }

    @Override
    public void start() {
        player.start();
    }

    @Override
    public void pause() {
        player.pause();
    }

    @Override
    public void seekTo(long position) {
        player.seekTo(position, MediaPlayer.SEEK_CLOSEST);
    }

    @Override
    public void setVolume(float volume) {
        player.setVolume(volume, volume);
    }

    @Override
    public void setRate(float rate) {
        PlaybackParams params = player.getPlaybackParams();
        if (params.getSpeed() != rate) player.setPlaybackParams(params.setSpeed(rate));
    }

    @Override
    public void setPreferredDevice(AudioDeviceInfo device) {
        player.setPreferredDevice(device);
    }

    @Override
    public boolean mixes() {
        return false;
    }

    @Override
    public void setMono(boolean mono) {
    }

    @Override
    public void release() {
        player.release();
    }
}
