package driver

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"testing"
)

type fakeWOFFChunkHost struct {
	ready   bool
	loadErr error
	loads   []string
}

func (f *fakeWOFFChunkHost) ChunkReady(name string) bool {
	return name != WOFFChunkName || f.ready
}

func (f *fakeWOFFChunkHost) LoadChunk(_ context.Context, name string) error {
	f.loads = append(f.loads, name)
	if f.loadErr != nil {
		return f.loadErr
	}
	f.ready = true
	return nil
}

func minimalTestSFNT() []byte {
	// Single-table SFNT ("name" table of 8 bytes) passing ValidateSFNT.
	const header = 12 + 16
	nameData := []byte{0, 0, 0, 0, 0, 6, 0, 0}
	out := make([]byte, header+len(nameData))
	writeSFNTHeader(out, 0x00010000, 1)
	copy(out[12:16], "name")
	binary.BigEndian.PutUint32(out[16:20], sfntTableChecksum(nameData, false))
	binary.BigEndian.PutUint32(out[20:24], header)
	binary.BigEndian.PutUint32(out[24:28], uint32(len(nameData)))
	copy(out[header:], nameData)
	return out
}

func minimalTestWOFF1() []byte {
	nameData := []byte{0, 0, 0, 0, 0, 6, 0, 0}
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	_, _ = zw.Write(nameData)
	_ = zw.Close()
	tableData := compressed.Bytes()
	if len(tableData) >= len(nameData) {
		tableData = nameData
	}
	off := uint32(woff1HeaderSize + woff1DirEntrySize)
	totalLen := off + uint32(len(tableData))
	sfntSize := uint32(sfntHeaderSize + sfntDirEntrySize + len(nameData))
	out := make([]byte, totalLen)
	binary.BigEndian.PutUint32(out[0:4], woff1Signature)
	binary.BigEndian.PutUint32(out[4:8], 0x00010000)
	binary.BigEndian.PutUint32(out[8:12], totalLen)
	binary.BigEndian.PutUint16(out[12:14], 1)
	binary.BigEndian.PutUint32(out[16:20], sfntSize)
	rec := woff1HeaderSize
	copy(out[rec:rec+4], "name")
	binary.BigEndian.PutUint32(out[rec+4:rec+8], off)
	binary.BigEndian.PutUint32(out[rec+8:rec+12], uint32(len(tableData)))
	binary.BigEndian.PutUint32(out[rec+12:rec+16], uint32(len(nameData)))
	binary.BigEndian.PutUint32(out[rec+16:rec+20], sfntTableChecksum(nameData, false))
	copy(out[off:], tableData)
	return out
}

func TestNormalizeFontDataLoadsWOFFChunkLazily(t *testing.T) {
	prev := ChunkHost
	t.Cleanup(func() { ChunkHost = prev })

	host := &fakeWOFFChunkHost{}
	ChunkHost = host

	// Plain SFNT/TTF never triggers loading the lazy WOFF chunk.
	if _, err := NormalizeFontData(minimalTestSFNT()); err != nil {
		t.Fatalf("NormalizeFontData(SFNT): %v", err)
	}
	if len(host.loads) != 0 {
		t.Fatalf("plain SFNT loaded chunks %v, want none", host.loads)
	}

	// Failed chunk load surfaces a clear error and does not panic.
	host.loadErr = errors.New("HTTP 503")
	if _, err := NormalizeFontData(minimalTestWOFF1()); err == nil || !bytes.Contains([]byte(err.Error()), []byte("web WOFF decoder failed to load")) {
		t.Fatalf("NormalizeFontData(WOFF1) with load failure = %v, want load error", err)
	}
	if len(host.loads) != 1 || host.loads[0] != WOFFChunkName {
		t.Fatalf("loads = %v, want [%s]", host.loads, WOFFChunkName)
	}

	// Successful lazy load decodes WOFF and caches readiness for subsequent calls.
	host.loadErr = nil
	if _, err := NormalizeFontData(minimalTestWOFF1()); err != nil {
		t.Fatalf("NormalizeFontData(WOFF1): %v", err)
	}
	if len(host.loads) != 2 {
		t.Fatalf("loads after first WOFF = %v, want 2", host.loads)
	}
	if _, err := NormalizeFontData(minimalTestWOFF1()); err != nil {
		t.Fatalf("NormalizeFontData(WOFF1) second call: %v", err)
	}
	if len(host.loads) != 2 {
		t.Fatalf("ready WOFF chunk was loaded again: %v", host.loads)
	}
}
