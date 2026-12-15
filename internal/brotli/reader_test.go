package brotli_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	upstream "github.com/andybalholm/brotli"

	"github.com/nsgo-dev/nsgo/internal/brotli"
)

func TestReaderMatchesUpstream(t *testing.T) {
	payloads := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"short", []byte("The quick brown fox jumps over the lazy dog.")},
		{"dictionary_words", []byte(strings.Repeat("function return window document value style font family width height ", 64))},
		{"binary", bytes.Repeat([]byte{0x00, 0x01, 0x02, 0x7f, 0x80, 0xfe, 0xff}, 512)},
	}
	for _, tc := range payloads {
		for _, level := range []int{0, 4, 11} {
			var compressed bytes.Buffer
			w := upstream.NewWriterLevel(&compressed, level)
			if _, err := w.Write(tc.data); err != nil {
				t.Fatalf("%s level=%d write: %v", tc.name, level, err)
			}
			if err := w.Close(); err != nil {
				t.Fatalf("%s level=%d close: %v", tc.name, level, err)
			}

			r := brotli.NewReader(bytes.NewReader(compressed.Bytes()))
			got, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("%s level=%d read: %v", tc.name, level, err)
			}
			if !bytes.Equal(got, tc.data) {
				t.Fatalf("%s level=%d mismatch: got %d bytes, want %d", tc.name, level, len(got), len(tc.data))
			}

			// Verify Reset reuses reader cleanly.
			if err := r.Reset(bytes.NewReader(compressed.Bytes())); err != nil {
				t.Fatalf("%s level=%d reset: %v", tc.name, level, err)
			}
			got2, err := io.ReadAll(r)
			if err != nil {
				t.Fatalf("%s level=%d read after reset: %v", tc.name, level, err)
			}
			if !bytes.Equal(got2, tc.data) {
				t.Fatalf("%s level=%d mismatch after reset", tc.name, level)
			}
		}
	}
}

func TestReaderRejectsCorruptAndTruncated(t *testing.T) {
	var compressed bytes.Buffer
	w := upstream.NewWriterLevel(&compressed, 6)
	_, _ = w.Write([]byte(strings.Repeat("woff2 font table stream payload ", 128)))
	_ = w.Close()

	raw := compressed.Bytes()
	if _, err := io.ReadAll(brotli.NewReader(bytes.NewReader(raw[:len(raw)-2]))); err == nil {
		t.Fatal("expected error for truncated Brotli stream")
	}
	corrupt := append([]byte(nil), raw...)
	corrupt[len(corrupt)/2] ^= 0xff
	if _, err := io.ReadAll(brotli.NewReader(bytes.NewReader(corrupt))); err == nil {
		t.Fatal("expected error for corrupted Brotli stream")
	}
}
