package dev.oneo.nsgo;

import android.app.job.JobInfo;
import android.app.job.JobParameters;
import android.app.job.JobScheduler;
import android.content.ComponentName;
import android.content.Context;
import android.content.pm.PackageManager;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import java.nio.charset.StandardCharsets;
import java.util.List;
import org.json.JSONObject;

/** Runs the real BackgroundRefreshService against stubbed JobScheduler, engines and main thread: the answers to Go's schedules, and the engine it starts without a view, which a view takes over or ends rather than run a second process of the app. */
public final class BackgroundRefreshCheck {
    public static void main(String[] args) throws Exception {
        schedules();
        adoption();
        System.out.println("ok");
    }

    private static void schedules() throws Exception {
        Context context = new Context();
        NsgoEngine owner = new NsgoEngine(context);
        JobScheduler app = JobScheduler.app();
        // A job an older release left in the app's namespace gives way; a host's job with another service keeps its ID's place there.
        app.jobs.put(BackgroundRefreshService.JOB_ID, new JobInfo.Builder(BackgroundRefreshService.JOB_ID, new ComponentName(context, BackgroundRefreshService.class)).setPeriodic(1).build());
        message(context, owner, "{\"op\":\"schedule\",\"seq\":1,\"interval\":1800000}");
        expect(answer(owner, "scheduled", 1).optString("error").isEmpty(), "a schedule failed: " + owner.written);
        JobInfo job = new JobScheduler().forNamespace(BackgroundRefreshService.NAMESPACE).getPendingJob(BackgroundRefreshService.JOB_ID);
        expect(job != null && job.getIntervalMillis() == 1800000, "no job in NSGo's namespace");
        expect(app.getPendingJob(BackgroundRefreshService.JOB_ID) == null, "the app namespace's old job stayed");
        app.jobs.put(BackgroundRefreshService.JOB_ID, new JobInfo.Builder(BackgroundRefreshService.JOB_ID, new ComponentName("host.Job")).build());
        message(context, owner, "{\"op\":\"cancel\"}");
        expect(new JobScheduler().forNamespace(BackgroundRefreshService.NAMESPACE).getPendingJob(BackgroundRefreshService.JOB_ID) == null, "cancel left the job");
        expect(app.getPendingJob(BackgroundRefreshService.JOB_ID) != null, "cancel took the host's job");
        app.jobs.clear();

        JobScheduler.refuse = true;
        message(context, owner, "{\"op\":\"schedule\",\"seq\":2,\"interval\":1800000}");
        String refused = answer(owner, "scheduled", 2).optString("error");
        expect(!refused.isEmpty() && !refused.equals("unavailable"), "a refused schedule answered " + refused);
        JobScheduler.refuse = false;

        PackageManager.declared = false;
        message(context, owner, "{\"op\":\"schedule\",\"seq\":3,\"interval\":1800000}");
        expect(answer(owner, "scheduled", 3).optString("error").equals("unavailable"), "an undeclared service's schedule answered " + owner.written);
        PackageManager.declared = true;

        // Before Android 14 the job is in the app's namespace.
        Build.VERSION.SDK_INT = 33;
        message(context, owner, "{\"op\":\"schedule\",\"seq\":4,\"interval\":60000}");
        expect(answer(owner, "scheduled", 4).optString("error").isEmpty(), "a schedule failed on Android 13");
        expect(app.getPendingJob(BackgroundRefreshService.JOB_ID).getIntervalMillis() == JobInfo.getMinPeriodMillis(), "Android 13's job is not in the app's namespace at the shortest period");
        app.jobs.clear();
        Build.VERSION.SDK_INT = 34;

        // Background processing requires processing meta-data and schedules a one-shot constrained job.
        message(context, owner, "{\"op\":\"schedule_processing\",\"seq\":5,\"earliest\":60000,\"needs_network\":true,\"needs_power\":true}");
        expect(answer(owner, "scheduled", 5).optString("error").equals("unavailable"), "processing without meta-data answered " + owner.written);
        Bundle meta = new Bundle();
        meta.putString(BackgroundRefreshService.META_REFRESH, "true");
        meta.putString(BackgroundRefreshService.META_PROCESSING, "true");
        PackageManager.metaData = meta;
        message(context, owner, "{\"op\":\"schedule_processing\",\"seq\":6,\"earliest\":60000,\"needs_network\":true,\"needs_power\":true}");
        expect(answer(owner, "scheduled", 6).optString("error").isEmpty(), "schedule_processing failed: " + owner.written);
        JobInfo procJob = new JobScheduler().forNamespace(BackgroundRefreshService.NAMESPACE).getPendingJob(BackgroundRefreshService.PROCESSING_JOB_ID);
        expect(procJob != null && !procJob.isPeriodic() && procJob.getMinLatencyMillis() == 60000 && procJob.getNetworkType() == JobInfo.NETWORK_TYPE_ANY && procJob.isRequireCharging(), "processing job constraints mismatch");
        message(context, owner, "{\"op\":\"cancel_processing\"}");
        expect(new JobScheduler().forNamespace(BackgroundRefreshService.NAMESPACE).getPendingJob(BackgroundRefreshService.PROCESSING_JOB_ID) == null, "cancel_processing left job");
        PackageManager.metaData = null;
    }

    private static void adoption() throws Exception {
        // A view takes over the engine a run started: the run ends without ending it.
        BackgroundRefreshService service = new BackgroundRefreshService();
        NsgoEngine engine = start(service);
        expect(engine.exclusive, "background refresh did not start its headless engine exclusively");
        expect(engine.served, "the engine serves no messages without a view");
        expect(engine.hasProcessHandler(), "the headless engine has no ProcessHandler for Secrets");
        expect(BackgroundRefreshService.adopt() == engine, "the view did not get the running engine");
        expect(BackgroundRefreshService.adopt() == null, "an engine was handed over twice");
        done(service, engine, true);
        expect(engine.isAlive(), "the adopted engine ended with its run");
        expect(service.finished.equals(List.of(false)), "jobFinished " + service.finished);
        engine.destroy();

        // A run's end ends the engine nobody took over.
        service = new BackgroundRefreshService();
        engine = start(service);
        done(service, engine, false);
        expect(!engine.isAlive(), "the engine outlived its run");
        expect(service.finished.equals(List.of(true)), "a failed run's jobFinished " + service.finished);

        // An engine whose last run ended is not handed over: the view ends it before starting its own.
        service = new BackgroundRefreshService();
        engine = start(service);
        message(service, engine, "{\"op\":\"done\",\"run\":" + run(engine) + ",\"ok\":true}");
        expect(BackgroundRefreshService.adopt() == null, "an ending engine was handed over");
        BackgroundRefreshService.endHeadless();
        expect(!engine.isAlive(), "endHeadless left the ending engine");
        Handler.drain();
        expect(service.finished.equals(List.of(false)), "jobFinished " + service.finished);

        // A view that cannot take the engine over ends it: the run is retried.
        service = new BackgroundRefreshService();
        engine = start(service);
        BackgroundRefreshService.endHeadless();
        expect(!engine.isAlive(), "endHeadless left the engine");
        Handler.drain();
        expect(service.finished.equals(List.of(true)), "an ended run's jobFinished " + service.finished);

        // The system's stop ends the engine after the grace, unless a view took it over.
        service = new BackgroundRefreshService();
        engine = start(service);
        // Android delivers the stop in a separate parcel, even when the job ID is unchanged.
        int writes = engine.written.size();
        service.onStopJob(new JobParameters(BackgroundRefreshService.PROCESSING_JOB_ID));
        expect(engine.written.size() == writes, "stopping processing also stopped refresh");
        service.onStopJob(new JobParameters(lastParams.getJobId()));
        expect(engine.written.get(engine.written.size() - 1).contains("\"stop\""), "no stop reached the app");
        service.onStopJob(new JobParameters(lastParams.getJobId()));
        expect(engine.written.size() == writes + 1, "the stopped run received another stop");
        Handler.drain();
        expect(!engine.isAlive() && service.finished.isEmpty(), "a stopped run's engine lived on, or the stopped job finished");
        service = new BackgroundRefreshService();
        engine = start(service);
        service.onStopJob(lastParams);
        expect(BackgroundRefreshService.adopt() == engine, "the view did not get the stopping engine");
        Handler.drain();
        expect(engine.isAlive(), "the stop's grace ended the adopted engine");
        engine.destroy();

        // A run the started process never hears of ends it at once.
        NsgoEngine.refuseWrites = true;
        service = new BackgroundRefreshService();
        int before = NsgoEngine.started;
        expect(!service.onStartJob(new JobParameters()), "a run the app never heard of started");
        NsgoEngine.refuseWrites = false;
        expect(NsgoEngine.started == before + 1 && NsgoEngine.running() == null, "the engine of a run the app never heard of lived on");
        expect(BackgroundRefreshService.adopt() == null, "the engine of a run the app never heard of was handed over");

        // A view's running engine takes the run; nothing is started.
        NsgoEngine view = new NsgoEngine(new Context());
        view.start(new ProcessBuilder("libnsgo.so"));
        int started = NsgoEngine.started;
        service = new BackgroundRefreshService();
        service.onStartJob(new JobParameters());
        expect(NsgoEngine.started == started && BackgroundRefreshService.adopt() == null, "a run started a second engine beside the view's");
        done(service, view, true);
        expect(view.isAlive(), "a run ended the view's engine");
        view.destroy();
    }

    private static JobParameters lastParams;

    private static NsgoEngine start(BackgroundRefreshService service) {
        int started = NsgoEngine.started;
        lastParams = new JobParameters();
        expect(service.onStartJob(lastParams), "the job did not start");
        expect(NsgoEngine.started == started + 1, "no engine started for the run");
        return NsgoEngine.running();
    }

    private static long run(NsgoEngine engine) throws Exception {
        for (String w : engine.written) {
            JSONObject o = new JSONObject(w);
            if (o.optString("op").equals("run")) return o.optLong("run");
        }
        throw new AssertionError("no run reached the app: " + engine.written);
    }

    private static void done(BackgroundRefreshService service, NsgoEngine engine, boolean ok) throws Exception {
        message(service, engine, "{\"op\":\"done\",\"run\":" + run(engine) + ",\"ok\":" + ok + "}");
        Handler.drain();
    }

    private static void message(Context context, NsgoEngine owner, String json) {
        BackgroundRefreshService.message(context, owner, json.getBytes(StandardCharsets.UTF_8));
    }

    private static JSONObject answer(NsgoEngine owner, String op, long seq) throws Exception {
        for (String w : owner.written) {
            JSONObject o = new JSONObject(w);
            if (o.optString("op").equals(op) && o.optLong("seq") == seq) return o;
        }
        throw new AssertionError("no " + op + " " + seq + ": " + owner.written);
    }

    private static void expect(boolean ok, String what) {
        if (!ok) throw new AssertionError(what);
    }
}
