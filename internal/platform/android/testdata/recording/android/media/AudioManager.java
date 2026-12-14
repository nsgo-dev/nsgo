package android.media;
import java.util.List;
public final class AudioManager {
    public static final int GET_DEVICES_INPUTS = 1;
    public static final AudioManager instance = new AudioManager();
    public static volatile AudioDeviceInfo[] inputs = new AudioDeviceInfo[0];
    public AudioDeviceInfo[] getDevices(int flags) { return inputs; }
    public abstract static class AudioRecordingCallback { public abstract void onRecordingConfigChanged(List<AudioRecordingConfiguration> configs); }
}
