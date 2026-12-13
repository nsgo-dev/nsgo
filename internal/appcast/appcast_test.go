package appcast

import (
	"testing"
	"time"
)

func TestPubDate(t *testing.T) {
	want := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, date := range []string{"Tue, 01 Dec 2026 12:00:00 +0000", "Tue, 1 Dec 2026 13:00:00 +0100", " Tue, 01 Dec 2026 12:00:00 GMT ", "1 Dec 2026 12:00:00 +0000"} {
		if got, ok := PubDate(date); !ok || !got.Equal(want) {
			t.Errorf("PubDate(%q) = %v, %v; want %v", date, got, ok, want)
		}
	}
	if _, ok := PubDate("yesterday"); ok {
		t.Error("pubDate read yesterday")
	}
}
