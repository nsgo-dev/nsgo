package dev.oneo.nsgo;

import android.app.Activity;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.content.Intent;
import android.graphics.drawable.Icon;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.service.notification.StatusBarNotification;
import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import org.json.JSONArray;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Package widget's Live Activities as notifications, which Go starts, updates and ends with LIVE_UPDATE's JSON (widget/activity_android.go): Live Updates from Android 16, promoted to the top of the shade, the Lock Screen and a chip of the status bar with Status, a ProgressStyle bar and a chronometer, and ongoing notifications with a bar before. Each is tagged with its activity's ID, so the runtime finds those of earlier runs, and reports LIVE_REPORT's state, whether they show and which run, as it starts, after each change, as the user dismisses one and as the app's notifications are allowed or refused, and the presses of their actions, which reach the running Go process without bringing the app's activity back.
 */
final class LiveUpdates {
    private LiveUpdates() {}

    private static final String CHANNEL = "nsgo.live";
    private static final String TAG = "nsgo.live:";
    private static final String KIND = "dev.oneo.nsgo.live.kind";
    private static final String PROMOTE = "android.requestPromotedOngoing";
    /** The extras of the intent an action's press or a dismissal sends to LiveUpdateReceiver. */
    static final String EXTRA_ENGINE = "dev.oneo.nsgo.live.engine";
    static final String EXTRA_ID = "dev.oneo.nsgo.live.id", EXTRA_ACTION = "dev.oneo.nsgo.live.action";
    static final String EXTRA_DISMISSED = "dev.oneo.nsgo.live.dismissed";
    /** The activities that run, which the runtime keeps itself, as the notification manager lists a start or an end only some time after it is made. */
    private static final LiveRunning running = new LiveRunning();

    /** Carries out a LIVE_UPDATE's message, on the UI thread. */
    static void apply(Context context, Activity activity, String engine, byte[] message) {
        NotificationManager manager = context.getSystemService(NotificationManager.class);
        if (manager == null) return;
        try {
            JSONObject m = new JSONObject(new String(message, StandardCharsets.UTF_8));
            String id = m.getString("id"), tag = TAG + id;
            boolean end = m.getString("op").equals("end");
            long dismiss = m.optLong("dismiss"), now = System.currentTimeMillis();
            running.load(() -> listed(manager));
            if (end) running.ended(id);
            else running.started(id, m.getString("kind"));
            if (end && (dismiss <= now || !m.has("title"))) {
                manager.cancel(tag, 0);
                return;
            }
            Notification.Builder b = builder(context, activity, engine, manager, m, !end);
            if (end) b.setTimeoutAfter(dismiss - now);
            manager.notify(tag, 0, b.build());
        } catch (JSONException | RuntimeException e) {
            android.util.Log.w("nsgo", "Live Activity: " + e);
        }
    }

    private static Notification.Builder builder(Context context, Activity activity, String engine, NotificationManager manager,
            JSONObject m, boolean ongoing) throws JSONException {
        if (manager.getNotificationChannel(CHANNEL) == null) {
            // Live Updates need an importance of default or more; they
            // alert only as Alert asks.
            NotificationChannel c = new NotificationChannel(CHANNEL, "Live Activities", NotificationManager.IMPORTANCE_DEFAULT);
            c.setSound(null, null);
            c.enableVibration(false);
            manager.createNotificationChannel(c);
        }
        String id = m.getString("id");
        int icon = context.getApplicationInfo().icon;
        if (icon == 0) icon = android.R.drawable.ic_dialog_info;
        Bundle extras = new Bundle();
        extras.putString(KIND, m.getString("kind"));
        Notification.Builder b = new Notification.Builder(context, CHANNEL)
                .setSmallIcon(icon)
                .setContentTitle(m.optString("title"))
                .setOngoing(ongoing)
                .setAutoCancel(false)
                .setOnlyAlertOnce(!m.optBoolean("alert"))
                .setCategory(Notification.CATEGORY_PROGRESS)
                .addExtras(extras)
                .setContentIntent(press(context, activity, engine, id, null, m.optString("url")))
                .setDeleteIntent(dismissal(context, engine, id));
        String body = m.optString("body");
        if (!body.isEmpty()) b.setContentText(body);
        long tint = m.optLong("tint");
        if (tint != 0) b.setColor((int) tint);
        long timer = m.optLong("timer");
        if (timer != 0) {
            b.setWhen(timer).setShowWhen(true).setUsesChronometer(true);
            b.setChronometerCountDown(timer > System.currentTimeMillis());
        }
        double progress = m.optDouble("progress", -1);
        String status = m.optString("status");
        if (Build.VERSION.SDK_INT >= 36) {
            // Notification.Builder.setRequestPromotedOngoing from 36.1,
            // which reads this extra.
            if (ongoing) extras.putBoolean(PROMOTE, true);
            if (!status.isEmpty()) b.setShortCriticalText(status);
            if (progress >= 0) {
                Notification.ProgressStyle.Segment segment = new Notification.ProgressStyle.Segment(100);
                if (tint != 0) segment.setColor((int) tint);
                b.setStyle(new Notification.ProgressStyle()
                        .setProgressSegments(Collections.singletonList(segment))
                        .setProgress((int) Math.round(progress * 100)));
            }
        } else {
            if (progress >= 0) b.setProgress(100, (int) Math.round(progress * 100), false);
            if (!status.isEmpty()) b.setSubText(status);
        }
        b.addExtras(extras);
        JSONArray actions = m.optJSONArray("actions");
        for (int i = 0; actions != null && i < actions.length(); i++) {
            JSONObject a = actions.getJSONObject(i);
            b.addAction(new Notification.Action.Builder(Icon.createWithResource(context, icon), a.getString("title"),
                    press(context, activity, engine, id, a.getString("id"), null)).build());
        }
        return b;
    }

    /**
     * The intent a press sends. An action is a broadcast to the runtime so a running Go process receives it without starting an Activity. A content press remains an Activity intent and may open the app with its URL.
     */
    static PendingIntent press(Context context, Activity activity, String engine, String id, String action, String url) {
        if (action != null) {
            Intent intent = new Intent(context, LiveUpdateReceiver.class);
            intent.putExtra(EXTRA_ENGINE, engine);
            intent.putExtra(EXTRA_ID, id);
            intent.putExtra(EXTRA_ACTION, action);
            // Extras and request-code hashes alone do not distinguish colliding IDs.
            intent.setData(new Uri.Builder().scheme("nsgo-live-action").authority(engine)
                    .appendPath(id).appendPath(action).build());
            return PendingIntent.getBroadcast(context, 0, intent,
                    PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
        }
        Intent intent = activity != null ? new Intent(context, activity.getClass())
                : context.getPackageManager().getLaunchIntentForPackage(context.getPackageName());
        if (intent == null) intent = new Intent();
        intent.setPackage(context.getPackageName());
        if (url != null && !url.isEmpty()) intent.setData(Uri.parse(url));
        intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        String key = id + "\u0000";
        return PendingIntent.getActivity(context, key.hashCode(), intent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    /** The intent the user's dismissal of the activity id sends, which tells the engine that posted it. */
    private static PendingIntent dismissal(Context context, String engine, String id) {
        Intent intent = new Intent(context, LiveUpdateReceiver.class);
        intent.putExtra(EXTRA_ENGINE, engine);
        intent.putExtra(EXTRA_ID, id);
        intent.putExtra(EXTRA_DISMISSED, true);
        intent.setData(new Uri.Builder().scheme("nsgo-live-dismissal").authority(engine).appendPath(id).build());
        return PendingIntent.getBroadcast(context, 0, intent, PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);
    }

    /** Hears the user dismiss an activity from an intent of dismissal, and returns whether it was one. */
    static boolean dismissed(Intent intent) {
        if (!intent.getBooleanExtra(EXTRA_DISMISSED, false)) return false;
        String id = intent.getStringExtra(EXTRA_ID);
        if (id != null) running.ended(id);
        return true;
    }

    /** The activities the notification manager lists, ongoing ones tagged as the runtime's, by ID to kind. */
    private static Map<String, String> listed(NotificationManager manager) {
        Map<String, String> listed = new LinkedHashMap<>();
        if (manager == null) return listed;
        for (StatusBarNotification n : manager.getActiveNotifications()) {
            String tag = n.getTag();
            if (tag == null || !tag.startsWith(TAG) || (n.getNotification().flags & Notification.FLAG_ONGOING_EVENT) == 0) continue;
            listed.put(tag.substring(TAG.length()), n.getNotification().extras.getString(KIND, ""));
        }
        return listed;
    }

    /** Whether activities show: the app may show notifications, and the user has not turned off its Live Activities' channel. */
    static boolean enabled(Context context) {
        if (Notifications.permission(context) != Protocol.NOTIFICATIONS_GRANTED) return false;
        NotificationManager manager = context.getSystemService(NotificationManager.class);
        NotificationChannel channel = manager == null ? null : manager.getNotificationChannel(CHANNEL);
        return channel == null || channel.getImportance() != NotificationManager.IMPORTANCE_NONE;
    }

    /** LIVE_REPORT's state: whether activities show and which run. */
    static byte[] state(Context context) {
        JSONObject r = new JSONObject();
        try {
            NotificationManager manager = context.getSystemService(NotificationManager.class);
            boolean enabled = enabled(context);
            JSONArray list = new JSONArray();
            for (Map.Entry<String, String> e : running.running(() -> listed(manager), enabled).entrySet()) {
                list.put(new JSONObject().put("id", e.getKey()).put("kind", e.getValue()));
            }
            r.put("type", "state")
                    .put("enabled", enabled)
                    .put("running", list);
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
        return r.toString().getBytes(StandardCharsets.UTF_8);
    }

    /** LIVE_REPORT's press of an action, or null for an intent of none. */
    static byte[] press(Intent intent) {
        String id = intent.getStringExtra(EXTRA_ID), action = intent.getStringExtra(EXTRA_ACTION);
        if (id == null || action == null) return null;
        try {
            return new JSONObject().put("type", "press").put("id", id).put("action", action).toString()
                    .getBytes(StandardCharsets.UTF_8);
        } catch (JSONException e) {
            throw new IllegalStateException(e);
        }
    }
}
