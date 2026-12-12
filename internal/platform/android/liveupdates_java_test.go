package android

import "testing"

// TestLiveChangesJava runs on a JVM the runtime's amending of the Live
// Activities the notification manager lists with the starts and ends it
// may not list yet, so that the state reported right after a start keeps
// package widget from refusing its next update as ended.
func TestLiveChangesJava(t *testing.T) {
	const harness = `package dev.oneo.nsgo;

import java.util.LinkedHashMap;
import java.util.Map;

public final class VerifyLiveChanges {
    public static void main(String[] args) {
        LiveChanges c = new LiveChanges();
        Map<String, String> none = new LinkedHashMap<>(), old = new LinkedHashMap<>();
        old.put("old", "focus");
        check(c.running(old, 0), "{old=focus}");
        // A start the manager does not list yet runs.
        c.put("a", "focus", 1000);
        check(c.running(old, 1001), "{old=focus, a=focus}");
        // An end it still lists does not.
        c.put("old", null, 1002);
        check(c.running(old, 1003), "{a=focus}");
        // Once it lists them, its list decides: a dismissed one ends.
        Map<String, String> listed = new LinkedHashMap<>();
        listed.put("a", "focus");
        check(c.running(listed, 1100), "{a=focus}");
        check(c.running(none, 1200), "{}");
        // A start it never lists runs only for SETTLE_MS.
        c.put("b", "timer", 2000);
        check(c.running(none, 2000 + LiveChanges.SETTLE_MS - 1), "{b=timer}");
        check(c.running(none, 2000 + LiveChanges.SETTLE_MS), "{}");
        check(c.running(none, 2001), "{}");
        System.out.println("ok");
    }

    static void check(Map<String, String> got, String want) {
        if (!got.toString().equals(want)) throw new AssertionError(got + ", want " + want);
    }
}
`
	runJava(t, "VerifyLiveChanges", harness, "LiveChanges.java")
}
