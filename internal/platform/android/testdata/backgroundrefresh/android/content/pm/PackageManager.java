package android.content.pm;

import android.content.ComponentName;
import android.os.Bundle;

public class PackageManager {
    public static final int PERMISSION_GRANTED = 0;
    public static final int GET_META_DATA = 128;
    public static boolean declared = true;
    public static Bundle metaData = null;
    public static class NameNotFoundException extends Exception {}
    public ServiceInfo getServiceInfo(ComponentName c, int flags) throws NameNotFoundException {
        if (!declared) throw new NameNotFoundException();
        ServiceInfo info = new ServiceInfo();
        info.metaData = metaData;
        return info;
    }
}
