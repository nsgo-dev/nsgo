package android

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestBackProgressProtocolConstantsMatchJava(t *testing.T) {
	testhost.RequireSource(t)
	java, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(java)
	for _, want := range []string{
		"static final int EVENT_BACK_PROGRESS = 145;",
		"static final int BACK_EDGE_LEFT = 0;",
		"static final int BACK_EDGE_RIGHT = 1;",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("Protocol.java missing %q", want)
		}
	}
	if driver.EventBackProgress != 145 {
		t.Errorf("driver.EventBackProgress = %d, want 145", driver.EventBackProgress)
	}
	if driver.BackEdgeLeft != 0 || driver.BackEdgeRight != 1 {
		t.Errorf("driver back edges = (%d, %d), want (0, 1)", driver.BackEdgeLeft, driver.BackEdgeRight)
	}
}

func TestReadBackProgressWireEvents(t *testing.T) {
	encode := func(kind driver.EventKind, edge int, phase driver.GesturePhase, value float32) driver.Event {
		t.Helper()
		var w writer
		w.u32(0)           // surface
		w.byte(byte(kind)) // kind
		w.u32(0)           // id
		w.u32(0)           // count
		w.floats(0, 0)     // point
		w.str("")          // text
		w.floats(0, 0)     // size
		w.u32(uint32(edge))
		w.byte(byte(phase))
		w.floats(0, 0) // velocity
		w.floats(value)
		w.byte(0) // nav
		w.u64(0)  // time
		w.u64(0)  // duration
		w.byte(0) // buffering
		w.str("") // data
		w.byte(0) // finished
		w.floats(0, 0)
		w.floats(0, 0)
		w.byte(0) // mods
		w.byte(0) // button
		from, ev, data, _ := readEvent(&reader{buf: w.buf}, nil)
		if from != 0 || data != "" {
			t.Fatalf("unexpected surface=%d data=%q", from, data)
		}
		return ev
	}

	ev := encode(driver.EventBackStarted, driver.BackEdgeRight, driver.GestureBegan, 0.125)
	if ev.Kind != driver.EventBackStarted || ev.Index != driver.BackEdgeRight || ev.Phase != driver.GestureBegan || ev.Value != 0.125 {
		t.Fatalf("decoded start = %+v", ev)
	}
	ev = encode(driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 0.5)
	if ev.Kind != driver.EventBackProgress || ev.Index != driver.BackEdgeRight || ev.Phase != driver.GestureChanged || ev.Value != 0.5 {
		t.Fatalf("decoded move = %+v", ev)
	}
	ev = encode(driver.EventBackCancelled, driver.BackEdgeRight, driver.GestureCancelled, 0)
	if ev.Kind != driver.EventBackCancelled || ev.Index != driver.BackEdgeRight || ev.Phase != driver.GestureCancelled || ev.Value != 0 {
		t.Fatalf("decoded cancel = %+v", ev)
	}
	ev = encode(driver.EventBack, driver.BackEdgeLeft, driver.GestureEnded, 1)
	if ev.Kind != driver.EventBack || ev.Index != driver.BackEdgeLeft || ev.Phase != driver.GestureEnded || ev.Value != 1 {
		t.Fatalf("decoded finish = %+v", ev)
	}
	ev = encode(driver.EventBack, 0, 0, 0)
	if ev.Kind != driver.EventBack || ev.Phase != 0 {
		t.Fatalf("decoded plain back = %+v", ev)
	}
}

// TestBackProgressJava exercises BackProgress.java and BackGesture.java on the
// host JVM against minimal Android 14 BackEvent / OnBackAnimationCallback stubs,
// and decodes the exact wire bytes emitted by Java with Go's readEvent.
func TestBackProgressJava(t *testing.T) {
	javac, java := androidJDK(t)
	src, classes := t.TempDir(), t.TempDir()

	write := func(rel, content string) string {
		t.Helper()
		p := filepath.Join(src, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}

	stubBackEvent := write("android/window/BackEvent.java", `package android.window;
public final class BackEvent {
    public static final int EDGE_LEFT = 0;
    public static final int EDGE_RIGHT = 1;
    private final float progress;
    private final int edge;
    public BackEvent(float progress, int edge) { this.progress = progress; this.edge = edge; }
    public float getProgress() { return progress; }
    public int getSwipeEdge() { return edge; }
}
`)
	stubCallback := write("android/window/OnBackAnimationCallback.java", `package android.window;
public interface OnBackAnimationCallback {
    default void onBackStarted(BackEvent event) {}
    default void onBackProgressed(BackEvent event) {}
    default void onBackCancelled() {}
    void onBackInvoked();
}
`)
	stubView := write("dev/oneo/nsgo/NsgoView.java", `package dev.oneo.nsgo;
import java.io.ByteArrayOutputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.util.ArrayList;
import java.util.List;

final class NsgoView {
    final BackProgress backState = new BackProgress();
    boolean hasNativePreview;
    int nativeSettlePopCalls;
    int nativeSettleCancelCalls;
    int plainBackCalls;
    final List<byte[]> frames = new ArrayList<>();

    private void emitFrame(int kind, int edge, int phase, float progress) {
        ByteArrayOutputStream bytes = new ByteArrayOutputStream(96);
        DataOutputStream d = new DataOutputStream(bytes);
        try {
            d.writeInt(0);
            d.writeByte(kind);
            d.writeInt(0);
            d.writeInt(0);
            d.writeFloat(0);
            d.writeFloat(0);
            Protocol.writeString(d, "");
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeInt(edge);
            d.writeByte(phase);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(progress);
            d.writeByte(0);
            d.writeLong(0);
            d.writeLong(0);
            d.writeByte(0);
            Protocol.writeString(d, "");
            d.writeByte(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeFloat(0);
            d.writeByte(0);
            d.writeByte(0);
        } catch (IOException e) {
            throw new AssertionError(e);
        }
        frames.add(bytes.toByteArray());
    }

    void backStarted(float progress, boolean fromRight) {
        backState.start(progress, fromRight, this::emitFrame);
    }

    void backProgressed(float progress) {
        backState.move(progress, hasNativePreview, this::emitFrame);
    }

    void backCancelled() {
        if (!backState.cancel(this::emitFrame)) return;
        if (hasNativePreview) nativeSettleCancelCalls++;
    }

    void backInvoked() {
        boolean preview = hasNativePreview;
        boolean fromGesture = backState.invoke(preview, this::emitFrame);
        if (preview) {
            nativeSettlePopCalls++;
        } else if (!fromGesture) {
            plainBackCalls++;
            emitFrame(Protocol.EVENT_BACK, 0, 0, 0f);
        }
    }
}
`)
	harness := write("dev/oneo/nsgo/BackProgressCheck.java", `package dev.oneo.nsgo;
import android.window.BackEvent;
import java.io.DataOutputStream;

public final class BackProgressCheck {
    public static void main(String[] args) throws Exception {
        NsgoView v = new NsgoView();
        BackGesture g = new BackGesture(v);

        // 1. Custom progress gesture from right edge: forward, backward, clamp, cancel.
        g.onBackStarted(new BackEvent(0.05f, BackEvent.EDGE_RIGHT));
        g.onBackProgressed(new BackEvent(0.6f, BackEvent.EDGE_RIGHT));
        g.onBackProgressed(new BackEvent(0.2f, BackEvent.EDGE_LEFT)); // original right edge must stay
        g.onBackProgressed(new BackEvent(-0.5f, BackEvent.EDGE_RIGHT));
        g.onBackProgressed(new BackEvent(1.5f, BackEvent.EDGE_RIGHT));
        g.onBackProgressed(new BackEvent(Float.NaN, BackEvent.EDGE_RIGHT));
        g.onBackCancelled();
        // Stray progress/cancel after cancel must emit nothing.
        g.onBackProgressed(new BackEvent(0.3f, BackEvent.EDGE_RIGHT));
        g.onBackCancelled();

        // 2. Custom progress gesture from left edge that finishes.
        g.onBackStarted(new BackEvent(0f, BackEvent.EDGE_LEFT));
        g.onBackProgressed(new BackEvent(0.45f, BackEvent.EDGE_LEFT));
        g.onBackInvoked();

        // 3. Built-in native preview suppresses EVENT_BACK_PROGRESS and gesture-finished EVENT_BACK.
        v.hasNativePreview = true;
        g.onBackStarted(new BackEvent(0.1f, BackEvent.EDGE_LEFT));
        g.onBackProgressed(new BackEvent(0.5f, BackEvent.EDGE_LEFT));
        g.onBackInvoked();
        if (v.nativeSettlePopCalls != 1) throw new AssertionError("nativeSettlePopCalls=" + v.nativeSettlePopCalls);

        // 4. Plain back button (no onBackStarted) dispatches one-step back.
        v.hasNativePreview = false;
        g.onBackInvoked();
        if (v.plainBackCalls != 1) throw new AssertionError("plainBackCalls=" + v.plainBackCalls);

        DataOutputStream out = new DataOutputStream(System.out);
        out.writeInt(v.frames.size());
        for (byte[] f : v.frames) {
            out.writeInt(f.length);
            out.write(f);
        }
        out.flush();
    }
}
`)

	compileArgs := []string{
		"-encoding", "UTF-8", "-d", classes,
		stubBackEvent, stubCallback, stubView, harness,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "BackProgress.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "BackGesture.java"),
	}
	if out, err := exec.CommandContext(t.Context(), javac, compileArgs...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	out, err := exec.CommandContext(t.Context(), java, "-cp", classes, "dev.oneo.nsgo.BackProgressCheck").Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			t.Fatalf("java: %v\n%s", err, ee.Stderr)
		}
		t.Fatalf("java: %v", err)
	}

	r := reader{buf: out}
	n := int(r.u32())
	got := make([]driver.Event, 0, n)
	for range n {
		length := int(r.u32())
		if len(r.buf) < length {
			t.Fatalf("truncated frame: need %d, have %d", length, len(r.buf))
		}
		fr := reader{buf: r.buf[:length]}
		r.buf = r.buf[length:]
		_, ev, _, _ := readEvent(&fr, nil)
		got = append(got, ev)
	}

	type wantEv struct {
		kind  driver.EventKind
		edge  int
		phase driver.GesturePhase
		value float32
	}
	want := []wantEv{
		// 1. Right-edge custom progress + cancel.
		{driver.EventBackStarted, driver.BackEdgeRight, driver.GestureBegan, 0.05},
		{driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 0.6},
		{driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 0.2},
		{driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 0},
		{driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 1},
		{driver.EventBackProgress, driver.BackEdgeRight, driver.GestureChanged, 0},
		{driver.EventBackCancelled, driver.BackEdgeRight, driver.GestureCancelled, 0},
		// 2. Left-edge custom progress + finish.
		{driver.EventBackStarted, driver.BackEdgeLeft, driver.GestureBegan, 0},
		{driver.EventBackProgress, driver.BackEdgeLeft, driver.GestureChanged, 0.45},
		{driver.EventBack, driver.BackEdgeLeft, driver.GestureEnded, 1},
		// 3. Built-in native preview: only start emitted to Go (progress/finish stay native).
		{driver.EventBackStarted, driver.BackEdgeLeft, driver.GestureBegan, 0.1},
		// 4. Plain back button: one-step EventBack with Phase 0.
		{driver.EventBack, 0, 0, 0},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d events, want %d:\ngot=%+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.Kind != w.kind || g.Index != w.edge || g.Phase != w.phase || math.Abs(float64(g.Value-w.value)) > 1e-6 {
			t.Errorf("event[%d] = (kind=%v edge=%d phase=%v val=%v), want (kind=%v edge=%d phase=%v val=%v)",
				i, g.Kind, g.Index, g.Phase, g.Value, w.kind, w.edge, w.phase, w.value)
		}
	}
}
