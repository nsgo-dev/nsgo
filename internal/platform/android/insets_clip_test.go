package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWindowInsetsClipJava verifies that WindowInsetsClip clips raw Android
// window insets and IME height against the view's bounds within its root
// window, cancelling out window pan and avoiding a gesture-bar gap when
// embedded or resized above the keyboard, and that NsgoView wires it into
// insets(), layout, and environment release without breaking rotation holds.
func TestWindowInsetsClipJava(t *testing.T) {
	runJava(t, "WindowInsetsClipCheck", `package dev.oneo.nsgo;

import java.util.Arrays;

public final class WindowInsetsClipCheck {
    private static void check(String name, int[] got, int... want) {
        if (!Arrays.equals(got, want)) {
            throw new AssertionError(name + ": got " + Arrays.toString(got) + ", want " + Arrays.toString(want));
        }
    }

    public static void main(String[] args) {
        int[] zero = {0, 0};

        // 1. Edge-to-edge view keeps full system-bar insets and IME height.
        check("edge-to-edge",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, zero, 1080, 2400, zero, 1080, 2400),
                100, 0, 72, 0, 800);

        // 2. View resized above keyboard by adjustResize zeros safeBottom and keyboard.
        check("adjustResize above keyboard",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, zero, 1080, 1600, zero, 1080, 2400),
                100, 0, 0, 0, 0);

        // 3. Embedded view in a non-edge-to-edge host (below status bar, above nav bar).
        check("non-edge-to-edge closed keyboard",
                WindowInsetsClip.clip(100, 0, 72, 0, 0, new int[] {0, 100}, 1080, 2228, zero, 1080, 2400),
                0, 0, 0, 0, 0);

        // 4. Non-edge-to-edge host with adjustNothing: keyboard reduced by the bottom gap.
        check("non-edge-to-edge open keyboard",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, new int[] {0, 100}, 1080, 2228, zero, 1080, 2400),
                0, 0, 0, 0, 728);

        // 5. Partial bottom gap reduces both safeBottom and keyboard by the gap.
        check("partial bottom gap",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, zero, 1080, 2360, zero, 1080, 2400),
                100, 0, 32, 0, 760);

        // 6. Landscape cutout on left and right clipped by horizontal gaps.
        check("landscape cutout",
                WindowInsetsClip.clip(0, 48, 72, 110, 0, new int[] {40, 0}, 2300, 1080, zero, 2400, 1080),
                0, 0, 72, 70, 0);

        // 7. Window pan (SOFT_INPUT_ADJUST_PAN) shifts both viewAt and rootAt equally and cancels out.
        check("window pan cancels out",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, new int[] {0, -400}, 1080, 2228, new int[] {0, -500}, 1080, 2400),
                0, 0, 0, 0, 728);

        // 8. Short embedded view clamps keyboard overlap to the view's own height.
        check("short embedded view clamps keyboard",
                WindowInsetsClip.clip(0, 0, 72, 0, 800, new int[] {0, 1800}, 1080, 400, zero, 1080, 2400),
                0, 0, 0, 0, 400);

        // 9. Before first layout (0x0 view or root), keep raw insets intact without zeroing keyboard.
        check("unlaid-out view",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, zero, 0, 0, zero, 1080, 2400),
                100, 0, 72, 0, 800);
        check("unlaid-out root",
                WindowInsetsClip.clip(100, 0, 72, 0, 800, zero, 1080, 2400, zero, 0, 0),
                100, 0, 72, 0, 800);

        // 10. Negative gaps never invent fake insets when raw insets are 0.
        check("negative gap does not invent insets",
                WindowInsetsClip.clip(0, 0, 0, 0, 0, new int[] {-10, -20}, 1100, 2440, zero, 1080, 2400),
                0, 0, 0, 0, 0);

        System.out.println("ok");
    }
}
`, "WindowInsetsClip.java")

	view, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(view)
	for _, want := range []string{
		"WindowInsetsClip.clip(",
		"private boolean updateInsets()",
		"if (!environmentHeld && !startHeld) environment();",
		"holdEnvironment();",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("NsgoView.java missing expected inset-clipping wiring %q", want)
		}
	}
}
