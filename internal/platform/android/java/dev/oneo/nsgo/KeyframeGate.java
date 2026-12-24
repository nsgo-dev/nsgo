package dev.oneo.nsgo;

/**
 * Stops a view's keyframes under reduced motion: as it turns off again an endless animation resumes, and a finite one
 * is over, at what its fill holds then, instead of playing late.
 */
final class KeyframeGate {
    private static final Keyframes NONE = new Keyframes();
    private Keyframes skipped = NONE;

    /** The keyframes to run for a style's k, without steps when there are none now. */
    Keyframes pass(Keyframes k, boolean reduced) {
        if (k.steps.length > 0 && reduced) {
            skipped = k;
            return NONE;
        }
        if (k.iterations > 0 && k.equals(skipped)) return k.shown(false, false, 0) < 0 ? NONE : k;
        skipped = NONE;
        return k;
    }

    /** Whether k, which pass returned, starts at its end: a finite one that fills forwards, skipped before. */
    boolean over(Keyframes k) {
        return k.steps.length > 0 && k.equals(skipped);
    }
}
