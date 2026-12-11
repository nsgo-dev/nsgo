package android.content;

import android.app.job.JobScheduler;
import android.content.pm.PackageManager;

public class Context {
    public Context getApplicationContext() { return this; }
    public int checkSelfPermission(String name) { return PackageManager.PERMISSION_GRANTED; }
    public PackageManager getPackageManager() { return new PackageManager(); }
    public <T> T getSystemService(Class<T> type) { return type == JobScheduler.class ? type.cast(JobScheduler.app()) : null; }
}
