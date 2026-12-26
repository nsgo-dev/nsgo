package dev.oneo.nsgo;

/** Escape in EscapeKey, delivered as Android's input dispatcher does: from before API 35 with its fallback, a Back pressed for a first down nobody took and invoked as the key comes up. */
public final class EscapeKeyCheck {
    static int backs;

    static void check(int want, String what) {
        if (backs != want) throw new AssertionError(what + " went back " + backs + " times, want " + want);
        backs = 0;
    }

    static void press(EscapeKey escape, boolean older, int repeats, boolean takes, boolean composing) {
        Runnable back = () -> backs++;
        boolean fallback = !escape.key(true, 0, takes, composing, back) && older;
        // What the first down closed was the last thing taking back.
        for (int i = 1; i <= repeats; i++) escape.key(true, i, takes && i % 2 == 0, false, back);
        escape.key(false, 0, takes, false, back);
        if (fallback) back.run();
    }

    public static void main(String[] args) {
        EscapeKey escape = new EscapeKey();
        for (boolean older : new boolean[] {false, true}) {
            String on = older ? " with the system's own Back" : " without it";
            press(escape, older, 0, true, false);
            check(1, "a press" + on);
            press(escape, older, 5, true, false);
            check(1, "a held press" + on);
            press(escape, older, 3, true, true);
            check(0, "a press while composing" + on);
            press(escape, older, 3, false, true);
            check(0, "a press while composing with nothing to close" + on);
            press(escape, older, 3, false, false);
            check(older ? 1 : 0, "a press the app has no use for" + on);
        }
        // Its release went elsewhere, with the focus: the next press goes back all the same.
        escape.key(true, 0, true, false, () -> backs++);
        escape.key(true, 0, true, false, () -> backs++);
        check(2, "two presses");
        if (!escape.key(false, 0, true, false, () -> backs++)) throw new AssertionError("the taken press's release went on");
        if (escape.key(false, 0, true, false, () -> backs++)) throw new AssertionError("a release without its press was taken");
        check(0, "releases");
        System.out.println("escape goes back once a press");
    }
}
