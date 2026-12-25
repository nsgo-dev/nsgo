package android

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAndroidSharedEGLContextLossFanOut compiles and executes the real ShaderNode.java,
// GpuView.java, and Protocol.java against a strict EGL14/GLES30 test harness that enforces
// EGL display/surface lifetime rules (returning EGL_BAD_SURFACE for stale surfaces and
// flagging any surface left undestroyed across eglTerminate). It verifies that EGL_CONTEXT_LOST
// on one GpuView tears down all live GpuView and ShaderNode surfaces before eglTerminate,
// resets ShaderNode.programs / pictureSurface / emptyPicture / shared blitter state,
// notifies every sibling GpuView with EVENT_DEVICE_LOST -> EVENT_DEVICE_READY on the bumped
// shared context generation, and allows all views and ShaderNode to resume rendering cleanly.
func TestAndroidSharedEGLContextLossFanOut(t *testing.T) {
	runGPUJavaCheck(t, "dev.oneo.nsgo.GpuContextLossCheck")
}

// TestAndroidGPUFrameDoneWaitsForFence runs GpuView.java against the same harness, whose fence syncs signal only when the check says the GPU finished, to verify that a frame's done token is answered only after the fence placed after it signals, in order, and at once for a frame that never runs or whose surface goes (#6017).
func TestAndroidGPUFrameDoneWaitsForFence(t *testing.T) {
	runGPUJavaCheck(t, "dev.oneo.nsgo.GpuFrameDoneCheck")
}

// TestAndroidGPUImageLevelProbe runs GpuView.java against OpenGL drivers that bind the mip level of a storage texture and one that keeps the first, as ANGLE did up to Android 14 (#6023).
func TestAndroidGPUImageLevelProbe(t *testing.T) {
	runGPUJavaCheck(t, "dev.oneo.nsgo.GpuImageLevelCheck")
}

// runGPUJavaCheck compiles ShaderNode.java, GpuView.java and Protocol.java with the testdata/gpuloss harness and runs class's main.
func runGPUJavaCheck(t *testing.T, class string) {
	javac, java := androidJDK(t)
	classes := t.TempDir()
	args := []string{
		"-d", classes,
		"java/dev/oneo/nsgo/ShaderNode.java",
		"java/dev/oneo/nsgo/GpuView.java",
		"java/dev/oneo/nsgo/Protocol.java",
	}
	if err := filepath.WalkDir("testdata/gpuloss", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".java") {
			args = append(args, path)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	if out, err := exec.CommandContext(t.Context(), java, "-Xmx64m", "-cp", classes, class).CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", class, err, out)
	}
}
