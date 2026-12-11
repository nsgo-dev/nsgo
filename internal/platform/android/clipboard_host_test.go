//go:build android || nsgoandroidhost

package android

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMountSendsClipboardWritesByTheirFeature checks that a runtime that negotiated featClipboard gets text writes and clears as extClipboard messages, and one that did not keeps the plain write in the batch and never hears of the clear, which it would refuse.
func TestMountSendsClipboardWritesByTheirFeature(t *testing.T) {
	items := []driver.MountItem{
		{Kind: driver.ItemSetClipboard, Value: "s3cret", On: true},
		{Kind: driver.ItemClearClipboard, Value: "older"},
	}
	for _, negotiated := range []bool{true, false} {
		pipe, err := os.Create(filepath.Join(t.TempDir(), "batches"))
		if err != nil {
			t.Fatal(err)
		}
		s := surface{out: pipe, main: treeView{defaultsSent: true}}
		s.extendedMessages.Store(true)
		if negotiated {
			s.protocolFeatures.Store(featClipboard)
		}
		s.mount(&s.main, &driver.MountBatch{Root: 1, Items: items})
		if _, err := pipe.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		wire := bufio.NewReader(pipe)
		var clips []byte
		batchItems := -1
		for {
			kind, payload, err := readMessage(wire)
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			r := reader{buf: payload}
			switch kind {
			case msgExtended:
				if r.byte() != extClipboard {
					continue
				}
				op, flags, text := r.byte(), r.byte(), r.str()
				clips = append(clips, op)
				if op == clipboardSet && (flags != 1 || text != "s3cret") || op == clipboardClear && text != "older" {
					t.Errorf("negotiated %t: extClipboard op %d flags %d text %q", negotiated, op, flags, text)
				}
			case msgBatch:
				r.u32()
				r.u32()
				r.byte()
				r.byte()
				batchItems = int(r.u32())
			}
		}
		pipe.Close()
		if negotiated && (len(clips) != 2 || clips[0] != clipboardSet || clips[1] != clipboardClear || batchItems > 0) {
			t.Errorf("negotiated: extClipboard ops %v, %d batch items; want set then clear and none in the batch", clips, batchItems)
		}
		if !negotiated && (len(clips) != 0 || batchItems != 1) {
			t.Errorf("not negotiated: extClipboard ops %v, %d batch items; want none and the write in the batch", clips, batchItems)
		}
	}
}
