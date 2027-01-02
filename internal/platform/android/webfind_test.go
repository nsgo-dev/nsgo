package android

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestWebFindCapabilityAndJavaConstants verifies capWebFind in the eighth capability byte
// and holds Protocol.java and NsgoView.java constants to Go's.
func TestWebFindCapabilityAndJavaConstants(t *testing.T) {
	if capWebFind == 0 || capWebFind&(capWebFind-1) != 0 {
		t.Fatalf("capWebFind %d is not a single bit", capWebFind)
	}
	if capWebFind&(capClipboardWriteResult|capAccessibilityCurrent|capTreeOrder|capCanvasTextLanguage|capGoogleSignIn) != 0 {
		t.Fatalf("capWebFind %d collides with existing eighth-byte capability bits", capWebFind)
	}

	testhost.RequireSource(t)
	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	for pattern, want := range map[string]string{
		`static final int CAP_WEB_FIND = (\d+);`:       strconv.Itoa(capWebFind),
		`static final int WEB_FIND = (\d+);`:           strconv.Itoa(int(driver.WebFindText)),
		`static final int WEB_FIND_LIMIT = (\d+);`:     strconv.Itoa(driver.WebFindLimit),
		`static final String WEB_FIND_REPLY = "(.*)";`: webFindReplyMarker,
	} {
		if m := regexp.MustCompile(pattern).FindSubmatch(protocol); m == nil || string(m[1]) != want {
			t.Errorf("Protocol.java %s = %q, want %q", pattern, m, want)
		}
	}
	view, err := os.ReadFile("java/dev/oneo/nsgo/NsgoView.java")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`d\.writeByte\([^;]*Protocol\.CAP_WEB_FIND[^;]*\);`).Match(view) {
		t.Error("NsgoView.environment does not advertise Protocol.CAP_WEB_FIND in the eighth capability byte")
	}
}

// TestWebNodeFindJava runs WebNode.java's find state machine on the JVM against
// Android stubs, exercising findAllAsync, findNext, clearMatches, intermediate
// FindListener callbacks, clamping to WebFindLimit, backward new-query stepping,
// queueing, navigation reset, and wire decoding through Go's readEvent.
func TestWebNodeFindJava(t *testing.T) {
	out := runJavaAlgorithm(t, "weberror", "WebFindCheck", nil, "WebNode", "WebMedia", "WebDownload", "Protocol", "NativeStateStore")
	r := reader{out}
	want := []struct {
		count   uint32
		found   bool
		matches int
		errText string
	}{
		{count: 1, found: true, matches: 3},
		{count: 2, found: true, matches: 3},
		{count: 3, found: true, matches: 3},
		{count: 4, found: true, matches: driver.WebFindLimit},
		{count: 5, found: false, matches: 0},
		{count: 6, found: false, matches: 0},
		{count: 7, found: true, matches: 2},
		{count: 8, found: false, matches: 0},
	}
	if n := int(r.u32()); n != len(want) {
		t.Fatalf("WebNode emitted %d find replies, want %d", n, len(want))
	}
	for i, w := range want {
		fr := reader{r.bytes()}
		from, ev, data, _ := readEvent(&fr, nil)
		if len(fr.buf) != 0 || from != 0 || ev.Kind != driver.EventFiles || ev.ID != 0 || data != webFindReplyMarker {
			t.Fatalf("reply %d: from=%d kind=%v id=%d data=%q left=%d", i, from, ev.Kind, ev.ID, data, len(fr.buf))
		}
		if ev.Count != w.count || ev.Text != w.errText {
			t.Errorf("reply %d: count=%d text=%q, want count=%d text=%q", i, ev.Count, ev.Text, w.count, w.errText)
		}
		got := driver.WebFindResult{
			Found:   ev.Finished,
			Matches: min(max(ev.Index, 0), driver.WebFindLimit),
		}
		if w.errText == "" && got != (driver.WebFindResult{Found: w.found, Matches: w.matches}) {
			t.Errorf("reply %d: result=%+v, want found=%v matches=%d", i, got, w.found, w.matches)
		}
	}
	if len(r.buf) != 0 {
		t.Errorf("Java wrote %d unexpected trailing bytes", len(r.buf))
	}
}
