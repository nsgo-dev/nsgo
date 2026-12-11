package dev.oneo.nsgo;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.app.job.JobService;
import android.content.ComponentName;
import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.Iterator;
import java.util.List;
import org.json.JSONException;
import org.json.JSONObject;

/**
 * Runs core's background refresh (core.OnBackgroundRefresh) as a periodic JobScheduler job that waits for a network, the platform's own scheduler, as the prebuilt runtime has no WorkManager.
 *
 * Only apps whose manifest declares this service use it: nsgo.yaml's background.refresh declares it with BIND_JOB_SERVICE and RECEIVE_BOOT_COMPLETED, which keeps the schedule across restarts of the device. A run goes to the app's running engine, a view's or an embedding host's, or, with none, to an engine this service starts without a view, whose process it ends once the run does. The Go process asks for the schedule, shows notifications and ends each run through EXT_BACKGROUND_REFRESH, and hears of runs through BACKGROUND_REFRESH, both JSON (background.go).
 */
public final class BackgroundRefreshService extends JobService {
    private static final String TAG = "nsgo";
    /** The job's ID, within the app's own JobScheduler namespace: an embedding host's jobs keep clear of it. */
    static final int JOB_ID = 0x6e736772;
    /** How long a process this service started may take to end its run after the system stops the job, before the service ends the process. */
    static long stopGraceMs = 10_000;

    private static final Handler main = new Handler(Looper.getMainLooper());

    // Guarded by BackgroundRefreshService.class.
    private static long nextRun;
    private static final HashMap<Long, Run> runs = new HashMap<>();

    /** One run the system started: the job it belongs to, the engine running it and whether this service started that engine. */
    private static final class Run {
        final long id;
        final JobService service;
        final JobParameters params;
        final NsgoEngine engine;
        final boolean headless;
        /** Set once the system stopped the job, after which it takes no jobFinished. Main-thread owned. */
        boolean stopped;

        Run(long id, JobService service, JobParameters params, NsgoEngine engine, boolean headless) {
            this.id = id;
            this.service = service;
            this.params = params;
            this.engine = engine;
            this.headless = headless;
        }
    }

    /** Reports whether the app's manifest declares BackgroundRefreshService. */
    static boolean declared(Context context) {
        try {
            context.getPackageManager().getServiceInfo(new ComponentName(context, BackgroundRefreshService.class), 0);
            return true;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        }
    }

    /** Tells the app's process it may schedule background refreshes, where the manifest declares the service. */
    static void prepare(Context context, ProcessBuilder builder) {
        if (declared(context)) builder.environment().put("NSGO_BACKGROUND_REFRESH", "1");
    }

    @Override
    public boolean onStartJob(JobParameters params) {
        NsgoEngine engine = NsgoEngine.running();
        boolean headless = false;
        if (engine == null) {
            engine = new NsgoEngine(getApplicationContext());
            try {
                engine.start(NsgoView.processBuilder(this, Collections.emptyList(), null));
            } catch (IOException | RuntimeException e) {
                Log.w(TAG, "cannot start the app for a background refresh", e);
                engine.destroy();
                return false;
            }
            engine.serveWithoutSurface();
            headless = true;
        }
        Run run;
        synchronized (BackgroundRefreshService.class) {
            run = new Run(++nextRun, this, params, engine, headless);
            runs.put(run.id, run);
        }
        if (!engine.write(Protocol.BACKGROUND_REFRESH, report(new JSONObjectBuilder().put("op", "run").put("run", run.id)))) {
            synchronized (BackgroundRefreshService.class) {
                runs.remove(run.id);
            }
            if (headless) engine.destroy();
            return false;
        }
        return true;
    }

    @Override
    public boolean onStopJob(JobParameters params) {
        Run run = null;
        synchronized (BackgroundRefreshService.class) {
            for (Run r : runs.values()) {
                if (r.params == params) run = r;
            }
        }
        if (run == null) return false;
        run.stopped = true;
        run.engine.write(Protocol.BACKGROUND_REFRESH, report(new JSONObjectBuilder().put("op", "stop").put("run", run.id)));
        if (run.headless) {
            final Run stopping = run;
            main.postDelayed(() -> {
                boolean pending;
                synchronized (BackgroundRefreshService.class) {
                    pending = runs.remove(stopping.id) != null;
                }
                if (pending) stopping.engine.destroy();
            }, stopGraceMs);
        }
        // The periodic job runs again at its next period.
        return false;
    }

    /** Takes an EXT_BACKGROUND_REFRESH JSON command from Go on NsgoEngine's reader thread. */
    static void message(Context context, NsgoEngine owner, byte[] payload) {
        JSONObject cmd;
        try {
            cmd = new JSONObject(new String(payload, StandardCharsets.UTF_8));
        } catch (JSONException e) {
            Log.w(TAG, "invalid background refresh message from app");
            return;
        }
        switch (cmd.optString("op")) {
            case "schedule":
                schedule(context, cmd.optLong("interval"));
                break;
            case "cancel": {
                JobScheduler scheduler = context.getSystemService(JobScheduler.class);
                if (scheduler != null) scheduler.cancel(JOB_ID);
                break;
            }
            case "notify":
                notify(context, owner, cmd);
                break;
            case "done":
                finish(cmd.optLong("run"), cmd.optBoolean("ok"));
                break;
            default:
        }
    }

    /** Schedules the periodic job, unless it is already scheduled with this interval, as rescheduling starts its period anew. */
    private static void schedule(Context context, long interval) {
        JobScheduler scheduler = context.getSystemService(JobScheduler.class);
        if (scheduler == null || !declared(context)) return;
        long period = Math.max(interval, JobInfo.getMinPeriodMillis());
        JobInfo pending = scheduler.getPendingJob(JOB_ID);
        if (pending != null && pending.isPeriodic() && pending.getIntervalMillis() == period) return;
        JobInfo.Builder job = new JobInfo.Builder(JOB_ID, new ComponentName(context, BackgroundRefreshService.class))
                .setPeriodic(period)
                .setRequiredNetworkType(JobInfo.NETWORK_TYPE_ANY);
        // A persisted job needs the permission, which the manifest nsgo build writes has; a host's may not.
        if (context.checkSelfPermission("android.permission.RECEIVE_BOOT_COMPLETED") == PackageManager.PERMISSION_GRANTED) {
            job.setPersisted(true);
        }
        try {
            if (scheduler.schedule(job.build()) != JobScheduler.RESULT_SUCCESS) {
                Log.w(TAG, "the system refused the background refresh job");
            }
        } catch (RuntimeException e) {
            Log.w(TAG, "cannot schedule the background refresh job", e);
        }
    }

    /** Shows or schedules a notification without a view, and answers whether the system took it. */
    private static void notify(Context context, NsgoEngine owner, JSONObject cmd) {
        String id = cmd.optString("id"), title = cmd.optString("title"), body = cmd.optString("body");
        String actions = cmd.optString("actions"), sound = cmd.optString("sound");
        boolean silent = cmd.optBoolean("silent");
        long at = cmd.optLong("at");
        boolean shown = at == 0 ? Notifications.showNow(context, null, id, title, body, silent, actions, sound)
                : Notifications.schedule(context, id, title, body, silent, actions, sound, at, cmd.optInt("repeat"));
        owner.write(Protocol.BACKGROUND_REFRESH, report(new JSONObjectBuilder()
                .put("op", "notified").put("seq", cmd.optLong("seq")).put("shown", shown)));
    }

    /** Ends a run as its handler returned: the job finishes, retried sooner after a failure, and an engine this service started ends. */
    private static void finish(long id, boolean ok) {
        Run run;
        synchronized (BackgroundRefreshService.class) {
            run = runs.remove(id);
        }
        if (run == null) return;
        main.post(() -> {
            if (!run.stopped) run.service.jobFinished(run.params, !ok);
            if (run.headless) run.engine.destroy();
        });
    }

    /** Finishes the runs owner held, as its process ended before their handlers returned. */
    static void ownerEnded(NsgoEngine owner) {
        List<Run> ended = new ArrayList<>();
        synchronized (BackgroundRefreshService.class) {
            for (Iterator<Run> it = runs.values().iterator(); it.hasNext(); ) {
                Run run = it.next();
                if (run.engine == owner) {
                    ended.add(run);
                    it.remove();
                }
            }
        }
        if (ended.isEmpty()) return;
        main.post(() -> {
            for (Run run : ended) {
                if (!run.stopped) run.service.jobFinished(run.params, true);
            }
        });
    }

    private static byte[] report(JSONObjectBuilder b) {
        return b.json.toString().getBytes(StandardCharsets.UTF_8);
    }

    /** A JSONObject whose puts cannot fail, as their keys are literals. */
    private static final class JSONObjectBuilder {
        final JSONObject json = new JSONObject();

        JSONObjectBuilder put(String key, Object value) {
            try {
                json.put(key, value);
            } catch (JSONException impossible) {
                throw new AssertionError(impossible);
            }
            return this;
        }
    }
}
