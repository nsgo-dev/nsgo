package android.app.job;

public class JobParameters {
    private final int jobId;
    public JobParameters() { this(0x6e736772); }
    public JobParameters(int jobId) { this.jobId = jobId; }
    public int getJobId() { return jobId; }
}
