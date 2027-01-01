package android.view;

import android.FakeSystem;
import android.util.DisplayMetrics;

public class Display {
    public static final int DEFAULT_DISPLAY = 0;
    public int getRotation() { return 0; }
    public void getRealMetrics(DisplayMetrics out) {
        out.widthPixels = FakeSystem.bounds.width();
        out.heightPixels = FakeSystem.bounds.height();
    }
}
