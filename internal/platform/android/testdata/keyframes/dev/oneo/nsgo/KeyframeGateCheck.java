package dev.oneo.nsgo;

/** Checks what turning reduced motion on and off does to a view's keyframes. */
public final class KeyframeGateCheck {
    private static Keyframes keyframes(int iterations) {
        Keyframes k = new Keyframes();
        k.duration = 1000;
        k.iterations = iterations;
        k.steps = new float[2][10];
        return k;
    }

    private static void runs(String what, boolean want, Keyframes got) {
        if (got.steps.length > 0 != want) throw new AssertionError(what + (want ? " does not run" : " runs"));
    }

    public static void main(String[] args) {
        KeyframeGate gate = new KeyframeGate();
        runs("an endless animation", true, gate.pass(keyframes(0), false));
        runs("an endless animation under reduced motion", false, gate.pass(keyframes(0), true));
        runs("an endless animation after it", true, gate.pass(keyframes(0), false));

        runs("a finite animation under reduced motion", false, gate.pass(keyframes(2), true));
        runs("the same finite animation after it", false, gate.pass(keyframes(2), false));
        runs("another finite animation after it", true, gate.pass(keyframes(3), false));
        runs("no animation", false, gate.pass(new Keyframes(), false));
        runs("a finite animation set again", true, gate.pass(keyframes(2), false));
        if (gate.over(keyframes(2))) throw new AssertionError("a finite animation that played starts at its end");

        Keyframes held = keyframes(2);
        held.fill = Keyframes.FILL_FORWARDS;
        runs("a finite animation that fills forwards under reduced motion", false, gate.pass(held, true));
        runs("the same animation after it", true, gate.pass(held, false));
        if (!gate.over(held)) throw new AssertionError("an animation that fills forwards plays after reduced motion");
    }
}
