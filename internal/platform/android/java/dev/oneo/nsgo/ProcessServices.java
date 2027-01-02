package dev.oneo.nsgo;

import android.app.Activity;
import android.content.Context;
import android.media.AudioDeviceCallback;
import android.media.AudioDeviceInfo;
import android.media.AudioManager;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.View;
import java.io.ByteArrayInputStream;
import java.io.DataInputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.function.Consumer;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * The system services an engine's process uses whether a view is attached or not: notifications, Now Playing, the microphone, cameras, PCM output, video frames and Play Games. Their state is the engine's, so a service a view started goes on without it, and it holds only the application's context. A request answers once, to the surface that asked; what only an activity can do, such as asking the user for a permission, fails at once without one.
 */
final class ProcessServices {
    private static final String TAG = "nsgo";

    private final NsgoEngine engine;
    private final Context context;
    private final Handler main = new Handler(Looper.getMainLooper());
    private volatile boolean closed;

    // Made on the reader's thread as the app first uses them, under this.
    private AudioOutput audioOutputs;
    private CameraStream cameras;

    // On the UI thread.
    private final PermissionPrompts prompts = new PermissionPrompts();
    private NowPlaying nowPlaying;
    private ExecutorService artwork;
    private AudioDeviceCallback microphones;
    /** The microphones' state the app last heard. */
    private String microphoneState;

    ProcessServices(NsgoEngine engine) {
        this.engine = engine;
        context = engine.applicationContext();
    }

    /** Tells the app of the microphones from now on, as its process starts. */
    void start() {
        main.post(this::watchMicrophones);
    }

    /** Ends every service, as the app or its process ended; it is safe to call twice, from any thread. */
    void close() {
        synchronized (this) {
            if (closed) return;
            closed = true;
            if (audioOutputs != null) audioOutputs.closeAll();
            if (cameras != null) cameras.closeAll();
        }
        main.post(() -> {
            prompts.close();
            if (nowPlaying != null) nowPlaying.release();
            nowPlaying = null;
            if (artwork != null) artwork.shutdownNow();
            if (microphones != null) context.getSystemService(AudioManager.class).unregisterAudioDeviceCallback(microphones);
            microphones = null;
        });
    }

    /** Takes a message on the engine's reader thread, and reports whether it is for a service of the process. */
    boolean message(int kind, byte[] payload) {
        if (kind == Protocol.RECORDING) {
            recording(payload);
            return true;
        }
        if (kind != Protocol.EXTENDED || payload.length == 0) return false;
        DataInputStream in = new DataInputStream(new ByteArrayInputStream(payload, 1, payload.length - 1));
        try {
            return extended(payload[0] & 0xff, in, payload);
        } catch (IOException e) {
            Log.w(TAG, "invalid service message from app", e);
            return true;
        }
    }

    /** Takes a message of an extended kind, whose body in reads, after the kind in payload. */
    private boolean extended(int kind, DataInputStream in, byte[] payload) throws IOException {
        switch (kind) {
            case Protocol.EXT_VIDEO_FRAME:
                VideoFrame.handle(body(payload), reply -> engine.write(Protocol.VIDEO_FRAME_REPLY, reply));
                return true;
            case Protocol.EXT_GAME_SERVICES:
                GameServices.handle(engine.currentActivityFor(0), body(payload), report -> engine.write(Protocol.GAME_SERVICES_REPORT, report));
                return true;
            case Protocol.EXT_CLOUD_STORAGE:
                CloudStorage.handle(engine.currentActivityFor(0), body(payload), report -> engine.write(Protocol.CLOUD_STORAGE_REPORT, report));
                return true;
            case Protocol.EXT_NOW_PLAYING:
                post(() -> nowPlaying(body(payload)));
                return true;
            case Protocol.EXT_NOTIFICATION:
                showNotification(in.readInt(), in, true);
                return true;
            case Protocol.EXT_NOTIFICATION_COMMAND:
                notificationCommand(in);
                return true;
            case Protocol.EXT_AUDIO_OUTPUT:
                synchronized (this) {
                    if (closed) return true;
                    if (audioOutputs == null) audioOutputs = new AudioOutput(context, engine::write);
                }
                audioOutputs.message(in);
                return true;
            case Protocol.EXT_CAMERA:
                synchronized (this) {
                    if (closed) return true;
                    if (cameras == null) {
                        cameras = new CameraStream(context, () -> engine.currentActivityFor(0),
                                answered -> ask(CameraStream.PERMISSION_REQUEST, new String[] {Services.CAMERA_PERMISSION}, answered), engine::write);
                    }
                }
                cameras.message(in);
                return true;
            default:
                return false;
        }
    }

    private static byte[] body(byte[] payload) {
        return Arrays.copyOfRange(payload, 1, payload.length);
    }

    /** Runs work on the UI thread unless the services end before. */
    private void post(Runnable work) {
        main.post(() -> {
            if (!closed) work.run();
        });
    }

    private void nowPlaying(byte[] body) {
        if (nowPlaying == null) {
            artwork = Executors.newSingleThreadExecutor(r -> {
                Thread t = new Thread(r, "nsgo-artwork");
                t.setDaemon(true);
                return t;
            });
            nowPlaying = new NowPlaying(context, engine, main, artwork, engine::write);
        }
        nowPlaying.handle(body);
    }

    // Permissions, on the UI thread.

    /** The attached activity that shows, else one that can show a prompt, else null. */
    private Activity activity() {
        Activity hidden = null;
        for (Activity a : engine.activities()) {
            if (!PermissionPrompts.usable(a)) continue;
            if (a.getWindow().getDecorView().getWindowVisibility() == View.VISIBLE) return a;
            if (hidden == null) hidden = a;
        }
        return hidden;
    }

    private boolean visible() {
        Activity a = activity();
        return a != null && a.getWindow().getDecorView().getWindowVisibility() == View.VISIBLE;
    }

    /** Asks the user for permissions, as PermissionPrompts.ask; false without an activity to ask from. */
    boolean ask(int request, String[] permissions, Consumer<Boolean> answered) {
        return !closed && prompts.ask(activity(), request, permissions, answered);
    }

    /** Hears an activity's prompt answered and reports whether its request code is one of the services'. */
    boolean permissionResult(int request, String[] permissions) {
        switch (request) {
            case RecordingService.PERMISSION_REQUEST:
            case VoiceSession.PERMISSION_REQUEST:
            case CameraStream.PERMISSION_REQUEST:
            case Notifications.PERMISSION_REQUEST:
                break;
            default:
                return false;
        }
        // Android asks for notifications once; a prompt another one kept from showing has no results.
        if (Arrays.asList(permissions).contains(Notifications.PERMISSION)) Notifications.markAsked(context);
        prompts.result(request);
        return true;
    }

    // Notifications.

    /** Shows or schedules the notification in reads for surface, with its pictures after it if they are sent, on any thread. */
    void showNotification(int surface, DataInputStream in, boolean pictures) throws IOException {
        int count = in.readInt();
        String id = Protocol.readString(in), title = Protocol.readString(in), body = Protocol.readString(in);
        boolean silent = in.readUnsignedByte() != 0;
        long at = in.readLong();
        int repeat = in.readUnsignedByte();
        String actions = Protocol.readString(in), sound = Protocol.readString(in);
        byte[] icon = pictures ? Protocol.readBytes(in) : null, image = pictures ? Protocol.readBytes(in) : null;
        post(() -> {
            boolean shown = at == 0
                    ? Notifications.showNow(context, engine.currentActivityFor(surface), id, title, body, silent, actions, sound, icon, image)
                    : Notifications.schedule(context, id, title, body, silent, actions, sound, at, repeat, icon, image);
            engine.write(Protocol.EVENT, Protocol.notificationAnswer(surface, count, 0, shown));
        });
    }

    private void notificationCommand(DataInputStream in) throws IOException {
        int op = in.readUnsignedByte();
        switch (op) {
            case Protocol.NOTIFICATION_PERMISSION:
            case Protocol.NOTIFICATION_ASK: {
                int surface = in.readInt(), count = in.readInt();
                post(() -> notificationPermission(surface, count, op == Protocol.NOTIFICATION_ASK));
                break;
            }
            case Protocol.NOTIFICATION_CLOSE: {
                String id = Protocol.readString(in);
                post(() -> Notifications.close(context, id));
                break;
            }
            case Protocol.NOTIFICATION_BADGE: {
                int badge = in.readInt();
                post(() -> Notifications.badge = badge);
                break;
            }
            default:
                Log.w(TAG, "unknown notification command " + op);
        }
    }

    /** Answers whether the app may show notifications, once the user answered its prompt when ask is set and it was never shown. */
    void notificationPermission(int surface, int count, boolean ask) {
        Consumer<Boolean> answer = answered -> {
            // A permission callback may start a Live Activity at once, which reads the state this reports.
            engine.write(Protocol.LIVE_REPORT, LiveUpdates.state(context));
            engine.write(Protocol.EVENT, Protocol.notificationAnswer(surface, count, Notifications.permission(context), false));
        };
        if (ask && Notifications.needsPrompt(context)
                && ask(Notifications.PERMISSION_REQUEST, new String[] {Notifications.PERMISSION}, answer)) {
            return;
        }
        answer.accept(false);
    }

    // Package microphone's recordings and live captures (RecordingService).

    /** Takes a RECORDING message: a stop and the app's taking of an earlier recording go to the service at once, a start and an authorize to the UI thread. */
    private void recording(byte[] payload) {
        JSONObject m;
        try {
            m = new JSONObject(new String(payload, StandardCharsets.UTF_8));
        } catch (JSONException e) {
            Log.w(TAG, "invalid recording message from app");
            return;
        }
        long id = m.optLong("id");
        switch (m.optString("op")) {
            case "stop":
                RecordingService.stop(engine, id);
                break;
            case "start":
                post(() -> startRecording(m));
                break;
            case "capture_start":
                post(() -> startCapture(m));
                break;
            case "capture_stop":
                RecordingService.stopCapture(engine, id);
                break;
            case "authorize":
                post(() -> authorize(id));
                break;
            case "taken":
                RecordingService.taken(m.optString("path"));
                break;
            default:
        }
    }

    private void refuse(String type, long id, String code, String detail) {
        engine.write(Protocol.RECORDING_REPORT, RecordingService.refusal(type, id, code, detail));
    }

    /**
     * Starts a recording: only for an app that declares the service, while an activity of the app is visible, as Android lets only a foreground app start using the microphone, and once RECORD_AUDIO is granted, which it asks for first. From Android 13 it asks for POST_NOTIFICATIONS with it, or alone the first time, as without it the service's notification does not show; a refusal still records.
     */
    private void startRecording(JSONObject m) {
        long id = m.optLong("id");
        String refusal = recordingRefusal();
        if (refusal != null) {
            refuse("ended", id, "unavailable", refusal);
            return;
        }
        askMicrophone(true, "ended", id, () -> {
            // The activity may have gone while the prompt showed.
            String late = recordingRefusal();
            if (late != null) {
                refuse("ended", id, "unavailable", late);
            } else {
                RecordingService.start(context, engine, m);
            }
        });
    }

    /** Starts a live capture, which needs no service, and so no notification. */
    private void startCapture(JSONObject m) {
        askMicrophone(false, "capture_ended", m.optLong("id"), () -> RecordingService.startCapture(context, engine, m));
    }

    /** Answers an authorize: at once if the app holds RECORD_AUDIO or cannot ask, else once the user answers. */
    private void authorize(long id) {
        Runnable granted = () -> refuse("authorized", id, "", "");
        if (RecordingService.granted(context)) {
            granted.run();
            return;
        }
        String refusal = recordingRefusal();
        if (refusal != null) {
            refuse("authorized", id, "unavailable", refusal);
            return;
        }
        askMicrophone(true, "authorized", id, granted);
    }

    /** Runs granted once the app may use the microphone, asking the user where it may not yet, and for the notifications of the service if set and never asked; answers id with type and why otherwise. */
    private void askMicrophone(boolean notifications, String type, long id, Runnable granted) {
        ArrayList<String> asked = new ArrayList<>();
        if (!RecordingService.granted(context)) asked.add(RecordingService.PERMISSION);
        if (notifications && Notifications.needsPrompt(context)) asked.add(Notifications.PERMISSION);
        if (asked.isEmpty()) {
            granted.run();
            return;
        }
        boolean asking = visible() && ask(RecordingService.PERMISSION_REQUEST, asked.toArray(new String[0]), answered -> {
            reportMicrophones();
            if (RecordingService.granted(context)) {
                granted.run();
            } else if (answered) {
                refuse(type, id, "denied", "");
            } else {
                refuse(type, id, "unavailable", "the activity went before the user answered");
            }
        });
        if (!asking) refuse(type, id, "unavailable", "no activity of the app is visible");
    }

    /** Why the app cannot start recording now, or null. */
    private String recordingRefusal() {
        if (!RecordingService.declared(context)) return "the app declares no recording service (nsgo.yaml's android.recording)";
        return visible() ? null : "no activity of the app is visible";
    }

    private void watchMicrophones() {
        AudioManager audio = context.getSystemService(AudioManager.class);
        if (closed || audio == null || microphones != null) return;
        microphones = new AudioDeviceCallback() {
            @Override
            public void onAudioDevicesAdded(AudioDeviceInfo[] added) {
                changed(added);
            }

            @Override
            public void onAudioDevicesRemoved(AudioDeviceInfo[] removed) {
                changed(removed);
            }

            private void changed(AudioDeviceInfo[] devices) {
                for (AudioDeviceInfo d : devices) {
                    if (d != null && d.isSource()) {
                        reportMicrophones();
                        return;
                    }
                }
            }
        };
        audio.registerAudioDeviceCallback(microphones, main);
        reportMicrophones();
    }

    /** Tells the app its recording service support, permission state and input devices where they changed, on the UI thread: a device comes or goes, and the user may change the permission in the system's settings. */
    void reportMicrophones() {
        if (closed) return;
        byte[] state = RecordingService.state(context);
        String now = new String(state, StandardCharsets.UTF_8);
        if (!now.equals(microphoneState) && engine.write(Protocol.RECORDING_REPORT, state)) microphoneState = now;
    }
}
