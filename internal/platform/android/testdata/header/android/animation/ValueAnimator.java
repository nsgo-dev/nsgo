package android.animation;

import java.util.ArrayList;
import java.util.List;

public class ValueAnimator extends Animator {
    public interface AnimatorUpdateListener {
        void onAnimationUpdate(ValueAnimator animation);
    }

    private static boolean animatorsEnabled = true;
    private final int endValue;
    private int currentValue;
    private final List<AnimatorUpdateListener> updates = new ArrayList<>();
    private final List<AnimatorListener> listeners = new ArrayList<>();

    private ValueAnimator(int start, int end) {
        this.currentValue = start;
        this.endValue = end;
    }

    public static boolean areAnimatorsEnabled() { return animatorsEnabled; }
    public static void setAnimatorsEnabled(boolean on) { animatorsEnabled = on; }

    public static ValueAnimator ofArgb(int... values) {
        int s = values.length > 0 ? values[0] : 0;
        int e = values.length > 0 ? values[values.length - 1] : 0;
        return new ValueAnimator(s, e);
    }

    public ValueAnimator setDuration(long duration) { return this; }
    public void addUpdateListener(AnimatorUpdateListener l) { updates.add(l); }
    public void addListener(AnimatorListener l) { listeners.add(l); }
    public Object getAnimatedValue() { return currentValue; }
    public void cancel() {}
    public void start() {
        currentValue = endValue;
        for (AnimatorUpdateListener l : updates) l.onAnimationUpdate(this);
        for (AnimatorListener l : listeners) l.onAnimationEnd(this);
    }
}
