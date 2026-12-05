package dev.oneo.nsgo;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.graphics.Bitmap;
import android.graphics.BitmapFactory;
import android.graphics.drawable.Icon;
import android.media.MediaMetadata;
import android.media.session.MediaSession;
import android.media.session.PlaybackState;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.PowerManager;
import android.util.Log;

/**
 * Android mediaPlayback foreground service + system MediaSession + Notification.MediaStyle
 * controller for core.SetNowPlaying / core.OnMediaCommand.
 *
 * Publishes native system media controls in the notification shade, lock screen, and Bluetooth
 * headset/car controls, and keeps audio/video playback alive while the screen is locked when
 * nsgo.yaml enables android.media_playback: true.
 */
public final class MediaPlaybackService extends Service {
    private static final String TAG = "nsgo";
    private static final String CHANNEL = "nsgo.media";
    private static final int NOTIFICATION_ID = 0x6e736d;
    private static final String WAKE_LOCK_PERMISSION = "android.permission.WAKE_LOCK";
    private static final long WAKE_LOCK_TIMEOUT_MS = 6L * 60 * 60 * 1000;

    private static final String ACTION_PLAY = "dev.oneo.nsgo.media.PLAY";
    private static final String ACTION_PAUSE = "dev.oneo.nsgo.media.PAUSE";
    private static final String ACTION_NEXT = "dev.oneo.nsgo.media.NEXT";
    private static final String ACTION_PREV = "dev.oneo.nsgo.media.PREV";
    private static final String ACTION_STOP = "dev.oneo.nsgo.media.STOP";

    // Matches driver.MediaCommandKind in internal/driver/nowplaying.go.
    private static final int CMD_PLAY = 1;
    private static final int CMD_PAUSE = 2;
    private static final int CMD_TOGGLE = 3;
    private static final int CMD_STOP = 4;
    private static final int CMD_NEXT = 5;
    private static final int CMD_PREVIOUS = 6;
    private static final int CMD_SEEK = 7;

    private static final Handler main = new Handler(Looper.getMainLooper());

    // Guarded by MediaPlaybackService.class.
    private static State currentState;
    private static MediaPlaybackService service;
    private static boolean foregroundStarted;

    // Main-thread owned.
    private MediaSession session;
    private PowerManager.WakeLock wakeLock;
    private int lastStart;
    private byte[] lastArtworkBytes;
    private Bitmap lastArtworkBitmap;

    static boolean declared(Context context) {
        try {
            context.getPackageManager().getServiceInfo(new ComponentName(context, MediaPlaybackService.class), 0);
            return true;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    static synchronized boolean active() {
        return currentState != null;
    }

    static void update(Context context, NsgoView host, long revision, boolean handlesCommands,
            String title, String artist, String album, long durationMs, long positionMs, float rate,
            byte[] commands, byte[] artwork) {
        State next = new State(host, revision, handlesCommands, title, artist, album,
                durationMs, positionMs, rate, commands, artwork);
        MediaPlaybackService running;
        boolean needStart;
        synchronized (MediaPlaybackService.class) {
            currentState = next;
            running = service;
            needStart = running == null || !foregroundStarted;
        }
        Context app = context.getApplicationContext();
        if (!declared(app)) {
            return;
        }
        if (running != null && !needStart) {
            final MediaPlaybackService svc = running;
            main.post(svc::refresh);
            return;
        }
        try {
            Intent intent = new Intent(app, MediaPlaybackService.class);
            if (rate > 0) {
                app.startForegroundService(intent);
            } else if (running != null) {
                final MediaPlaybackService svc = running;
                main.post(svc::refresh);
            } else {
                app.startForegroundService(intent);
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "mediaPlayback: cannot start foreground service: " + e.getMessage());
        }
    }

    static void clear(NsgoView host) {
        MediaPlaybackService running;
        synchronized (MediaPlaybackService.class) {
            if (currentState == null || (host != null && currentState.host != host)) return;
            currentState = null;
            running = service;
        }
        if (running != null) {
            final MediaPlaybackService svc = running;
            main.post(svc::idle);
        }
    }

    static void ownerEnded(NsgoView host) {
        clear(host);
    }

    @Override
    public void onCreate() {
        super.onCreate();
        synchronized (MediaPlaybackService.class) {
            service = this;
            foregroundStarted = false;
        }
        ensureSession();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        synchronized (MediaPlaybackService.class) {
            lastStart = startId;
        }
        String action = intent != null ? intent.getAction() : null;
        if (action != null) {
            switch (action) {
                case ACTION_PLAY:
                    dispatchCommand(CMD_PLAY, 0);
                    break;
                case ACTION_PAUSE:
                    dispatchCommand(CMD_PAUSE, 0);
                    break;
                case ACTION_NEXT:
                    dispatchCommand(CMD_NEXT, 0);
                    break;
                case ACTION_PREV:
                    dispatchCommand(CMD_PREVIOUS, 0);
                    break;
                case ACTION_STOP:
                    dispatchCommand(CMD_STOP, 0);
                    break;
                default:
            }
        }
        State snap;
        synchronized (MediaPlaybackService.class) {
            snap = currentState;
        }
        if (snap == null) {
            // Satisfy Android's startForeground contract before stopping if cleared in flight.
            try {
                Notification empty = buildEmptyNotification();
                if (Build.VERSION.SDK_INT >= 29) {
                    startForeground(NOTIFICATION_ID, empty, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
                } else {
                    startForeground(NOTIFICATION_ID, empty);
                }
            } catch (RuntimeException ignored) {
            }
            idle();
            return START_NOT_STICKY;
        }
        ensureSession();
        updateSession(snap);
        Notification notif = buildMediaNotification(snap);
        try {
            if (Build.VERSION.SDK_INT >= 29) {
                startForeground(NOTIFICATION_ID, notif, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK);
            } else {
                startForeground(NOTIFICATION_ID, notif);
            }
            synchronized (MediaPlaybackService.class) {
                foregroundStarted = true;
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "mediaPlayback: startForeground failed: " + e.getMessage());
            NotificationManager nm = getSystemService(NotificationManager.class);
            if (nm != null) nm.notify(NOTIFICATION_ID, notif);
        }
        syncWakeLock(snap.rate > 0);
        return START_NOT_STICKY;
    }

    @Override
    public void onDestroy() {
        releaseWakeLock();
        if (session != null) {
            try {
                session.setActive(false);
                session.release();
            } catch (RuntimeException ignored) {
            }
            session = null;
        }
        synchronized (MediaPlaybackService.class) {
            if (service == this) {
                service = null;
                foregroundStarted = false;
            }
        }
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    private void ensureSession() {
        if (session != null) return;
        session = new MediaSession(this, "NsgoMediaSession");
        session.setCallback(new MediaSession.Callback() {
            @Override public void onPlay() { dispatchCommand(CMD_PLAY, 0); }
            @Override public void onPause() { dispatchCommand(CMD_PAUSE, 0); }
            @Override public void onStop() { dispatchCommand(CMD_STOP, 0); }
            @Override public void onSkipToNext() { dispatchCommand(CMD_NEXT, 0); }
            @Override public void onSkipToPrevious() { dispatchCommand(CMD_PREVIOUS, 0); }
            @Override public void onSeekTo(long pos) { dispatchCommand(CMD_SEEK, Math.max(0L, pos)); }
        }, main);
        session.setActive(true);
    }

    private void refresh() {
        State snap;
        synchronized (MediaPlaybackService.class) {
            if (service != this) return;
            snap = currentState;
        }
        if (snap == null) {
            idle();
            return;
        }
        ensureSession();
        updateSession(snap);
        syncWakeLock(snap.rate > 0);
        try {
            NotificationManager nm = getSystemService(NotificationManager.class);
            if (nm != null) nm.notify(NOTIFICATION_ID, buildMediaNotification(snap));
        } catch (RuntimeException ignored) {
        }
    }

    private void idle() {
        int start;
        synchronized (MediaPlaybackService.class) {
            if (currentState != null) return;
            start = lastStart;
            foregroundStarted = false;
        }
        releaseWakeLock();
        if (session != null) {
            try {
                session.setActive(false);
            } catch (RuntimeException ignored) {
            }
        }
        try {
            stopForeground(STOP_FOREGROUND_REMOVE);
        } catch (RuntimeException ignored) {
        }
        NotificationManager nm = getSystemService(NotificationManager.class);
        if (nm != null) nm.cancel(NOTIFICATION_ID);
        stopSelf(start);
    }

    private void dispatchCommand(int cmdKind, long positionMs) {
        State snap;
        synchronized (MediaPlaybackService.class) {
            snap = currentState;
        }
        if (snap == null || snap.host == null || !snap.handlesCommands) return;
        final NsgoView host = snap.host;
        final long rev = snap.revision;
        main.post(() -> host.mediaCommand(rev, cmdKind, positionMs));
    }

    private Bitmap resolveArtwork(byte[] data) {
        if (data == null || data.length == 0) {
            lastArtworkBytes = null;
            lastArtworkBitmap = null;
            return null;
        }
        if (lastArtworkBytes != null && lastArtworkBytes.length == data.length && lastArtworkBitmap != null) {
            boolean same = true;
            int step = Math.max(1, data.length / 32);
            for (int i = 0; i < data.length; i += step) {
                if (lastArtworkBytes[i] != data[i]) {
                    same = false;
                    break;
                }
            }
            if (same) return lastArtworkBitmap;
        }
        try {
            Bitmap bmp = BitmapFactory.decodeByteArray(data, 0, data.length);
            lastArtworkBytes = data;
            lastArtworkBitmap = bmp;
            return bmp;
        } catch (RuntimeException e) {
            return null;
        }
    }

    private void updateSession(State snap) {
        if (session == null) return;
        Bitmap art = resolveArtwork(snap.artwork);
        MediaMetadata.Builder meta = new MediaMetadata.Builder()
                .putString(MediaMetadata.METADATA_KEY_TITLE, snap.title)
                .putString(MediaMetadata.METADATA_KEY_ARTIST, snap.artist)
                .putString(MediaMetadata.METADATA_KEY_ALBUM, snap.album);
        if (snap.durationMs > 0) {
            meta.putLong(MediaMetadata.METADATA_KEY_DURATION, snap.durationMs);
        }
        if (art != null) {
            meta.putBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART, art);
            meta.putBitmap(MediaMetadata.METADATA_KEY_ART, art);
        }
        session.setMetadata(meta.build());

        long actions = PlaybackState.ACTION_PLAY | PlaybackState.ACTION_PAUSE | PlaybackState.ACTION_PLAY_PAUSE;
        if (snap.hasCommand(CMD_STOP)) actions |= PlaybackState.ACTION_STOP;
        if (snap.hasCommand(CMD_NEXT)) actions |= PlaybackState.ACTION_SKIP_TO_NEXT;
        if (snap.hasCommand(CMD_PREVIOUS)) actions |= PlaybackState.ACTION_SKIP_TO_PREVIOUS;
        if (snap.hasCommand(CMD_SEEK)) actions |= PlaybackState.ACTION_SEEK_TO;

        int state = snap.rate > 0 ? PlaybackState.STATE_PLAYING : PlaybackState.STATE_PAUSED;
        float speed = snap.rate > 0 ? snap.rate : 0f;
        PlaybackState pb = new PlaybackState.Builder()
                .setActions(actions)
                .setState(state, Math.max(0L, snap.positionMs), speed)
                .build();
        session.setPlaybackState(pb);
        if (!session.isActive()) {
            session.setActive(true);
        }
    }

    private void ensureChannel() {
        NotificationManager nm = getSystemService(NotificationManager.class);
        if (nm != null && nm.getNotificationChannel(CHANNEL) == null) {
            NotificationChannel ch = new NotificationChannel(CHANNEL, "媒体播放控制", NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            ch.setLockscreenVisibility(Notification.VISIBILITY_PUBLIC);
            nm.createNotificationChannel(ch);
        }
    }

    private PendingIntent actionIntent(String action, int reqCode) {
        Intent i = new Intent(this, MediaPlaybackService.class);
        i.setAction(action);
        return PendingIntent.getService(this, reqCode, i,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    private Notification buildMediaNotification(State snap) {
        ensureChannel();
        int smallIcon = getApplicationInfo().icon;
        if (smallIcon == 0) smallIcon = android.R.drawable.ic_media_play;
        CharSequence title = snap.title.isEmpty()
                ? getApplicationInfo().loadLabel(getPackageManager())
                : snap.title;

        Notification.Builder b = new Notification.Builder(this, CHANNEL)
                .setSmallIcon(smallIcon)
                .setContentTitle(title)
                .setContentText(snap.artist.isEmpty() ? (snap.rate > 0 ? "正在播放" : "已暂停") : snap.artist)
                .setVisibility(Notification.VISIBILITY_PUBLIC)
                .setOnlyAlertOnce(true)
                .setOngoing(snap.rate > 0)
                .setCategory(Notification.CATEGORY_TRANSPORT);

        if (!snap.album.isEmpty()) {
            b.setSubText(snap.album);
        }
        Bitmap art = resolveArtwork(snap.artwork);
        if (art != null) {
            b.setLargeIcon(art);
        }

        Intent launch = getPackageManager().getLaunchIntentForPackage(getPackageName());
        if (launch != null) {
            launch.addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
            b.setContentIntent(PendingIntent.getActivity(this, 10, launch,
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE));
        }

        int actionCount = 0;
        int prevIdx = -1;
        int playIdx;
        int nextIdx = -1;
        if (snap.hasCommand(CMD_PREVIOUS)) {
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_media_previous),
                    "上一曲", actionIntent(ACTION_PREV, 1)).build());
            prevIdx = actionCount++;
        }
        if (snap.rate > 0) {
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_media_pause),
                    "暂停", actionIntent(ACTION_PAUSE, 2)).build());
        } else {
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_media_play),
                    "播放", actionIntent(ACTION_PLAY, 3)).build());
        }
        playIdx = actionCount++;
        if (snap.hasCommand(CMD_NEXT)) {
            b.addAction(new Notification.Action.Builder(
                    Icon.createWithResource(this, android.R.drawable.ic_media_next),
                    "下一曲", actionIntent(ACTION_NEXT, 4)).build());
            nextIdx = actionCount++;
        }

        Notification.MediaStyle style = new Notification.MediaStyle();
        if (session != null) {
            style.setMediaSession(session.getSessionToken());
        }
        if (prevIdx >= 0 && nextIdx >= 0) {
            style.setShowActionsInCompactView(prevIdx, playIdx, nextIdx);
        } else if (nextIdx >= 0) {
            style.setShowActionsInCompactView(playIdx, nextIdx);
        } else {
            style.setShowActionsInCompactView(playIdx);
        }
        b.setStyle(style);

        if (Build.VERSION.SDK_INT >= 31) {
            b.setForegroundServiceBehavior(Notification.FOREGROUND_SERVICE_IMMEDIATE);
        }
        return b.build();
    }

    private Notification buildEmptyNotification() {
        ensureChannel();
        int smallIcon = getApplicationInfo().icon;
        if (smallIcon == 0) smallIcon = android.R.drawable.ic_media_play;
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(smallIcon)
                .setContentTitle(getApplicationInfo().loadLabel(getPackageManager()))
                .setOnlyAlertOnce(true)
                .build();
    }

    private void syncWakeLock(boolean want) {
        if (want) {
            if (wakeLock != null && wakeLock.isHeld()) return;
            if (checkSelfPermission(WAKE_LOCK_PERMISSION) != PackageManager.PERMISSION_GRANTED) return;
            try {
                PowerManager pm = getSystemService(PowerManager.class);
                if (pm == null) return;
                PowerManager.WakeLock lock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK,
                        getPackageName() + ":nsgo-media");
                lock.setReferenceCounted(false);
                lock.acquire(WAKE_LOCK_TIMEOUT_MS);
                wakeLock = lock;
            } catch (RuntimeException ignored) {
            }
        } else {
            releaseWakeLock();
        }
    }

    private void releaseWakeLock() {
        if (wakeLock != null) {
            try {
                if (wakeLock.isHeld()) wakeLock.release();
            } catch (RuntimeException ignored) {
            }
            wakeLock = null;
        }
    }

    private static final class State {
        final NsgoView host;
        final long revision;
        final boolean handlesCommands;
        final String title, artist, album;
        final long durationMs, positionMs;
        final float rate;
        final byte[] commands;
        final byte[] artwork;

        State(NsgoView host, long revision, boolean handlesCommands, String title, String artist,
                String album, long durationMs, long positionMs, float rate, byte[] commands, byte[] artwork) {
            this.host = host;
            this.revision = revision;
            this.handlesCommands = handlesCommands;
            this.title = title == null ? "" : title;
            this.artist = artist == null ? "" : artist;
            this.album = album == null ? "" : album;
            this.durationMs = durationMs;
            this.positionMs = positionMs;
            this.rate = rate;
            this.commands = commands == null ? new byte[0] : commands;
            this.artwork = artwork;
        }

        boolean hasCommand(int kind) {
            for (byte c : commands) {
                if ((c & 0xff) == kind) return true;
            }
            return false;
        }
    }
}
