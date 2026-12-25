package driver

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type countingPickedReader struct {
	r    io.Reader
	read int64
}

func (c *countingPickedReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += int64(n)
	return n, err
}

func TestReadPickedReaderBoundsAndEdgeCases(t *testing.T) {
	const limit int64 = 4 << 10

	exact := bytes.Repeat([]byte("x"), int(limit))
	got, err := readPickedReader(bytes.NewReader(exact), limit, limit)
	if err != nil || !bytes.Equal(got, exact) {
		t.Fatalf("exact limit = len %d, %v; want %d, nil", len(got), err, limit)
	}

	// Growing stream past stated size stops at exact limit+1 bytes.
	cr := &countingPickedReader{r: bytes.NewReader(bytes.Repeat([]byte("y"), 64<<10))}
	got, err = readPickedReader(cr, 128, limit)
	if err != nil {
		t.Fatalf("growing stream err = %v, want nil", err)
	}
	if int64(len(got)) != limit+1 {
		t.Fatalf("growing stream len = %d, want %d", len(got), limit+1)
	}
	if cr.read != limit+1 {
		t.Fatalf("growing stream read %d bytes, want %d", cr.read, limit+1)
	}

	// Growing stream whose stated size equals limit also stops at limit+1 without reallocating.
	cr = &countingPickedReader{r: bytes.NewReader(bytes.Repeat([]byte("z"), 64<<10))}
	got, err = readPickedReader(cr, limit, limit)
	if err != nil || int64(len(got)) != limit+1 || cr.read != limit+1 {
		t.Fatalf("at-limit growing stream = len %d read %d err %v, want %d/%d/nil", len(got), cr.read, err, limit+1, limit+1)
	}

	// Negative stat size must not panic.
	got, err = readPickedReader(bytes.NewReader([]byte("ok")), -10, limit)
	if err != nil || string(got) != "ok" {
		t.Fatalf("negative size = %q, %v; want ok, nil", got, err)
	}

	// Non-EOF read error propagates.
	boom := errors.New("read failed")
	if _, err := readPickedReader(errReader{err: boom}, 16, limit); !errors.Is(err, boom) {
		t.Fatalf("read error = %v, want %v", err, boom)
	}
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

func TestReadPickedFileAtAndFinishPickTooLarge(t *testing.T) {
	const limit int64 = 1024
	dir := t.TempDir()

	exactPath := filepath.Join(dir, "exact.png")
	if err := os.WriteFile(exactPath, bytes.Repeat([]byte("a"), int(limit)), 0o644); err != nil {
		t.Fatal(err)
	}
	overPath := filepath.Join(dir, "over.png")
	if err := os.WriteFile(overPath, bytes.Repeat([]byte("b"), int(limit)+1), 0o644); err != nil {
		t.Fatal(err)
	}

	f, ok := readPickedFileAt(exactPath, limit)
	if !ok || f.TooLarge != 0 || int64(len(f.Data)) != limit {
		t.Fatalf("exact file = %+v, ok=%v; want Data len %d, TooLarge 0", f, ok, limit)
	}

	over, ok := readPickedFileAt(overPath, limit)
	if !ok || over.TooLarge != limit+1 || len(over.Data) != 0 {
		t.Fatalf("over file = %+v, ok=%v; want TooLarge %d, no Data", over, ok, limit+1)
	}

	if _, ok := readPickedFileAt(dir, limit); ok {
		t.Fatal("directory should be refused by readPickedFileAt")
	}
	if runtime.GOOS != "windows" {
		if _, ok := readPickedFileAt("/dev/zero", limit); ok {
			t.Fatal("/dev/zero should be refused by readPickedFileAt")
		}
	}

	sizeCalled := false
	finished := FinishPick(PickRequest{Limit: 2}, []PickedFile{over}, func([]byte) (Size, error) {
		sizeCalled = true
		return Size{Width: 10, Height: 10}, nil
	})
	if sizeCalled {
		t.Fatal("FinishPick called size callback for TooLarge file")
	}
	if len(finished) != 1 || finished[0].MIME != "image/png" || finished[0].TooLarge != limit+1 {
		t.Fatalf("FinishPick(over) = %+v", finished)
	}
}
