package android.media;
public final class AudioDeviceInfo {
    public static final int TYPE_BUILTIN_MIC = 15;
    public static final int TYPE_WIRED_HEADSET = 3;
    public static final int TYPE_BLUETOOTH_SCO = 7;
    public static final int TYPE_TELEPHONY = 18;
    public static final int TYPE_FM_TUNER = 16;
    public static final int TYPE_REMOTE_SUBMIX = 25;
    public static final int TYPE_BUS = 21;
    public static final int TYPE_USB_DEVICE = 11;
    public static final int TYPE_USB_HEADSET = 22;
    public static final int TYPE_BLE_HEADSET = 26;

    private final int id;
    private final int type;
    private final String name;
    private final boolean source;

    public AudioDeviceInfo(int id, int type, String name, boolean source) {
        this.id = id;
        this.type = type;
        this.name = name;
        this.source = source;
    }

    public int getId() { return id; }
    public int getType() { return type; }
    public CharSequence getProductName() { return name; }
    public boolean isSource() { return source; }
}
