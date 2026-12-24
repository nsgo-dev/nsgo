package android.animation;

public abstract class Animator {
    public interface AnimatorListener {
        void onAnimationEnd(Animator animation);
    }
}
