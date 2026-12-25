package android.view;

public class WindowInsetsController {
    public static final int BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE = 2;

    public int behavior;
    public int hiddenMask;
    public int shownMask;

    public int getSystemBarsBehavior() { return behavior; }
    public void setSystemBarsBehavior(int behavior) { this.behavior = behavior; }
    public void hide(int types) { hiddenMask |= types; }
    public void show(int types) { shownMask |= types; hiddenMask &= ~types; }
}
