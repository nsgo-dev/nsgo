package android

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// TestBatchFooterAckSequence verifies that writeBatchFooter leaves existing
// wire encodings unchanged when batchAckSeq is zero and appends the 8-byte
// sequence after the text-copy and backdrop footer sections when nonzero.
func TestBatchFooterAckSequence(t *testing.T) {
	style := driver.ViewStyle{}
	text := &driver.TextContent{Text: "hello"}
	cases := []struct {
		name  string
		batch *driver.MountBatch
	}{
		{"plain", &driver.MountBatch{}},
		{"geom", &driver.MountBatch{GeometryVersion: 7}},
		{"text", &driver.MountBatch{GeometryVersion: 9, Items: []driver.MountItem{{Kind: driver.ItemText, ID: 2, Text: text}}}},
		{"style", &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &style}}}},
		{"text_and_style", &driver.MountBatch{GeometryVersion: 11, Items: []driver.MountItem{
			{Kind: driver.ItemText, ID: 2, Text: text},
			{Kind: driver.ItemViewStyle, ID: 3, ViewStyle: &style},
		}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var legacy, acked writer
			writeBatchFooter(&legacy, tc.batch)
			acked.batchAckSeq = 0x1122334455667788
			writeBatchFooter(&acked, tc.batch)

			// Parse acked in the exact order NsgoView.mount reads the footer.
			r := reader{buf: acked.buf}
			if got := r.u64(); got != tc.batch.GeometryVersion {
				t.Fatalf("geometry version = %d, want %d", got, tc.batch.GeometryVersion)
			}
			textCount := int(r.u32())
			for range textCount {
				_ = r.u32() // node ID
				spans := int(r.u32())
				for range spans {
					_, _, _ = r.u32(), r.u32(), r.byte()
					_ = r.str()
				}
			}
			backdropCount := int(r.u32())
			for range backdropCount {
				_ = r.u32() // node ID
				flags := r.byte()
				if flags&1 != 0 {
					for range 20 {
						_ = r.float()
					}
				}
				_ = r.points()
			}
			if len(r.buf) != 8 {
				t.Fatalf("trailing bytes = %d, want 8", len(r.buf))
			}
			if got := r.u64(); got != 0x1122334455667788 {
				t.Fatalf("batchAckSeq = %#x, want 0x1122334455667788", got)
			}

			// Without batchAckSeq, plain batches emit no footer bytes at all.
			if tc.name == "plain" && len(legacy.buf) != 0 {
				t.Fatalf("plain legacy footer len = %d, want 0", len(legacy.buf))
			}
		})
	}
}

// TestNsgoViewBatchAckContract ensures NsgoView.java reads the optional
// trailing batch sequence in mount() and acknowledges it with BATCH_APPLIED.
func TestNsgoViewBatchAckContract(t *testing.T) {
	testhost.RequireSource(t)
	src, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", "NsgoView.java"))
	if err != nil {
		t.Fatal(err)
	}
	view := string(src)
	for _, want := range []string{
		"long appliedBatch = 0;",
		"appliedBatch = in.readLong();",
		"write(Protocol.BATCH_APPLIED, Protocol.encodeBatchApplied(surface, appliedBatch));",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("NsgoView.java missing %q", want)
		}
	}
}
