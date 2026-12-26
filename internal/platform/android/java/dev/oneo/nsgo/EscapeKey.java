package dev.oneo.nsgo;

/** Decides what a hardware Escape no binding and no view took does: it goes back once a press. Android turned one into Back itself until API 35's key map, but only one whose first down nobody took, so taking that down here keeps the two from both going back. UI-thread only. */
final class EscapeKey {
    private boolean taken;

    /**
     * Handles one of the key's events, returning whether the app took it: the first down goes back through back when
     * the app takes back now (takes), or does nothing while an input method composes; its repeats and its up follow it.
     * An Escape the app has no use for is left to the system, which goes back or not as its version does.
     */
    boolean key(boolean down, int repeat, boolean takes, boolean composing, Runnable back) {
        if (!down) {
            boolean was = taken;
            taken = false;
            return was;
        }
        if (repeat > 0) return taken;
        taken = takes || composing;
        if (takes && !composing) back.run();
        return taken;
    }
}
