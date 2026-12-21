package android

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAccessibilityDocumentOnJVM writes documents as a mount batch carries them to a runtime with capAccessibilityDocument, and checks that Java reads them and places their ranges on views as the driver's Pieces does.
func TestAccessibilityDocumentOnJVM(t *testing.T) {
	javac, java := androidJDK(t)
	dir := t.TempDir()
	args := []string{
		"-d", dir,
		filepath.Join("java", "dev", "oneo", "nsgo", "Protocol.java"),
		filepath.Join("java", "dev", "oneo", "nsgo", "Accessibility.java"),
		filepath.Join("testdata", "DocumentCheck.java"),
	}
	if out, err := exec.CommandContext(t.Context(), javac, args...).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	// A typed run, a mention shown as a chip, a break no run shows, an empty line's caret and an emoji.
	docs := []*driver.AccessibilityDocument{
		{Text: "Hi @Ann!\n\n😀 end", Selection: driver.TextRange{Start: 3, End: 7}, Runs: []driver.AccessibilityRun{
			{Start: 0, End: 3, View: 7, From: 0, To: 3},
			{Start: 3, End: 7, View: 8, From: 0, To: 1},
			{Start: 7, End: 8, View: 7, From: 3, To: 4},
			{Start: 9, End: 9, View: 9},
			{Start: 10, End: 16, View: 10, From: 2, To: 8},
		}},
		{Text: "plain", Runs: nil},
	}
	ranges := []driver.TextRange{{Start: 0, End: 2}, {Start: 2, End: 6}, {Start: 5, End: 5}, {Start: 3, End: 3}, {Start: 8, End: 9}, {Start: 9, End: 9}, {Start: 10, End: 12}, {Start: 7, End: 0}, {Start: 0, End: 16}}
	var in writer
	var want strings.Builder
	in.u32(uint32(len(docs)))
	for _, d := range docs {
		writeDocument(&in, d)
		fmt.Fprintf(&want, "%s|%d-%d\n", d.Text, d.Selection.Start, d.Selection.End)
		in.u32(uint32(len(ranges)))
		for _, r := range ranges {
			in.u32(uint32(r.Start))
			in.u32(uint32(r.End))
			var parts []string
			for _, p := range d.Pieces(r) {
				parts = append(parts, fmt.Sprintf("%d:%d-%d", p.View, p.From, p.To))
			}
			want.WriteString(strings.Join(parts, " ") + "\n")
		}
	}
	cmd := exec.CommandContext(t.Context(), java, "-cp", dir, "dev.oneo.nsgo.DocumentCheck")
	cmd.Stdin = bytes.NewReader(in.buf)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("DocumentCheck: %v\n%s", err, out)
	}
	if string(out) != want.String() {
		t.Errorf("Java read and placed the documents as\n%s\nwant\n%s", out, want.String())
	}
	var none writer
	writeDocument(&none, nil)
	if !bytes.Equal(none.buf, []byte{0}) {
		t.Errorf("no document writes %v, want a 0", none.buf)
	}
}
