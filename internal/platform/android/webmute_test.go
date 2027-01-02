package android

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebNodeAudioMuteJava compiles and runs the real WebNode.java against
// Go's writeWebConfigWith wire payloads on the JVM in two classpath phases:
//  1. Without androidx.webkit (standalone APK): exercises Chromium's support-lib
//     boundary MUTE_AUDIO detection, mute-before-load, navigation persistence,
//     renderer-crash replacement, in-place unmute/remute without reload,
//     checkpoint restore, :dev build gating, and unsupported/failing providers.
//  2. With androidx.webkit on the classpath (-embed Gradle host): verifies
//     WebViewFeature/WebViewCompat preference and support-lib fallback.
func TestWebNodeAudioMuteJava(t *testing.T) {
	testhost.RequireSource(t)
	webNodeSrc, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "WebNode.java"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(webNodeSrc), "import androidx.webkit") {
		t.Fatal("WebNode.java must not import androidx.webkit directly")
	}

	javac, java := androidJDK(t)
	baseDir := t.TempDir()
	androidxDir := t.TempDir()

	collect := func(dirs ...string) []string {
		t.Helper()
		var files []string
		for _, root := range dirs {
			err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
				if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".java") {
					files = append(files, path)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		return files
	}

	sources := []string{
		filepath.Join("java", "dev", "oneo", "nsgo", "WebNode.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "WebMedia.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "WebDownload.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "NativeStateStore.java"),
	}
	sources = append(sources, collect(
		filepath.Join("testdata", "weberror"),
		filepath.Join("testdata", "webmute", "supportlib"),
	)...)
	if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-encoding", "UTF-8", "-d", baseDir}, sources...)...).CombinedOutput(); err != nil {
		t.Fatalf("javac supportlib phase: %v\n%s", err, out)
	}

	encodeConfigs := func(cfgs ...*driver.WebConfig) []byte {
		var out writer
		for _, cfg := range cfgs {
			var payload writer
			writeWebConfigWith(&payload, cfg, true)
			out.u32(uint32(len(payload.buf)))
			out.buf = append(out.buf, payload.buf...)
		}
		return out.buf
	}

	startMuted := &driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/start"}, Muted: true}
	unmuteSame := &driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/start"}, Muted: false}
	remuteSame := &driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/start"}, Muted: true}
	nextMuted := &driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/next"}, Muted: true}
	checkpointMuted := &driver.WebConfig{Source: driver.WebSource{Src: "https://example.com/checkpoint"}, PreserveState: true, Muted: true}

	t.Run("supportlib", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), java, "-cp", baseDir, "dev.oneo.nsgo.WebMuteSupportLibCheck")
		cmd.Stdin = bytes.NewReader(encodeConfigs(startMuted, unmuteSame, remuteSame, nextMuted, checkpointMuted))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("WebMuteSupportLibCheck failed: %v\n%s", err, out)
		}
	})

	t.Run("androidx", func(t *testing.T) {
		axSources := collect(filepath.Join("testdata", "webmute", "androidx"))
		if out, err := exec.CommandContext(t.Context(), javac, append([]string{"-encoding", "UTF-8", "-cp", baseDir, "-d", androidxDir}, axSources...)...).CombinedOutput(); err != nil {
			t.Fatalf("javac androidx phase: %v\n%s", err, out)
		}
		cp := baseDir + string(os.PathListSeparator) + androidxDir
		cmd := exec.CommandContext(t.Context(), java, "-cp", cp, "dev.oneo.nsgo.WebMuteAndroidXCheck")
		cmd.Stdin = bytes.NewReader(encodeConfigs(startMuted, unmuteSame))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("WebMuteAndroidXCheck failed: %v\n%s", err, out)
		}
	})
}
