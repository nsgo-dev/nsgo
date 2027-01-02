package android.content.res;

import android.graphics.drawable.Drawable;
import android.util.DisplayMetrics;

public class Resources {
    public static class NotFoundException extends RuntimeException {}

    private static final Resources SYSTEM = new Resources(2.0f, 1.0f);
    private final DisplayMetrics metrics = new DisplayMetrics();
    private final Configuration config = new Configuration();

    public Resources(float density, float fontScale) {
        update(density, fontScale);
    }

    public static Resources getSystem() { return SYSTEM; }

    public void update(float density, float fontScale) {
        metrics.density = density;
        metrics.scaledDensity = density * fontScale;
        config.fontScale = fontScale;
    }

    public void setNight(boolean night) {
        config.uiMode = night ? Configuration.UI_MODE_NIGHT_YES : Configuration.UI_MODE_NIGHT_NO;
    }

    public DisplayMetrics getDisplayMetrics() { return metrics; }
    public Configuration getConfiguration() { return config; }
    public int getIdentifier(String name, String defType, String defPackage) { return 0; }
    public Drawable getDrawable(int id, Theme theme) { throw new NotFoundException(); }
    public static class Theme {}
}
