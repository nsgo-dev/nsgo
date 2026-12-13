package android

import "testing"

// TestLiveRunningJava runs on a JVM the runtime's list of the Live
// Activities that run, which it keeps itself as the notification manager
// lists a start or an end only some time after it is made.
func TestLiveRunningJava(t *testing.T) {
	const harness = `package dev.oneo.nsgo;

import java.util.LinkedHashMap;
import java.util.Map;

public final class VerifyLiveRunning {
    public static void main(String[] args) {
        Map<String, String> listed = new LinkedHashMap<>();
        listed.put("old", "focus");
        LiveRunning r = new LiveRunning();
        // The first state recovers an earlier process's activities.
        check(r.running(() -> listed, true), "{old=focus}");
        // A start runs before the manager lists it, and an end ends
        // while the manager still lists it.
        r.started("a", "focus");
        r.ended("old");
        check(r.running(() -> listed, true), "{a=focus}");
        // The manager's list is read only once while notifications show.
        listed.put("stale", "timer");
        check(r.running(() -> listed, true), "{a=focus}");
        // A dismissal ends one.
        r.ended("a");
        check(r.running(() -> listed, true), "{}");
        // While notifications may not show, the system's removals end
        // them.
        r.started("b", "focus");
        r.started("c", "timer");
        listed.clear();
        listed.put("c", "timer");
        check(r.running(() -> listed, false), "{c=timer}");
        // load takes the list only before anything else.
        LiveRunning fresh = new LiveRunning();
        fresh.load(() -> listed);
        fresh.load(() -> { throw new AssertionError("loaded twice"); });
        check(fresh.running(() -> listed, true), "{c=timer}");
        System.out.println("ok");
    }

    static void check(Map<String, String> got, String want) {
        if (!got.toString().equals(want)) throw new AssertionError(got + ", want " + want);
    }
}
`
	runJava(t, "VerifyLiveRunning", harness, "LiveRunning.java")
}
