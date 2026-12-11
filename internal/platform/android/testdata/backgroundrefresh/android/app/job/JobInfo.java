package android.app.job;

import android.content.ComponentName;

public class JobInfo {
    public static final int NETWORK_TYPE_ANY = 1;
    public final int id;
    public final ComponentName service;
    long interval;
    boolean persisted;

    JobInfo(int id, ComponentName service) {
        this.id = id;
        this.service = service;
    }

    public static long getMinPeriodMillis() { return 15 * 60 * 1000L; }
    public boolean isPeriodic() { return interval > 0; }
    public long getIntervalMillis() { return interval; }
    public ComponentName getService() { return service; }

    public static final class Builder {
        private final JobInfo job;
        public Builder(int id, ComponentName service) { job = new JobInfo(id, service); }
        public Builder setPeriodic(long interval) { job.interval = interval; return this; }
        public Builder setRequiredNetworkType(int type) { return this; }
        public Builder setPersisted(boolean persisted) { job.persisted = persisted; return this; }
        public JobInfo build() { return job; }
    }
}
