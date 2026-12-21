package android

import (
	"strings"
	"testing"
)

// TestDecodedPlayerMixesMono runs the engine of Android's mono players, which MediaPlayer cannot mix down, on PCM through fake codecs: with mono on, every frame reaching the track carries the average of its channels.
func TestDecodedPlayerMixesMono(t *testing.T) {
	out := runJavaAlgorithm(t, "monoplayer", "DecodedPlayerCheck", nil, "PlayerEngine", "DecodedPlayer")
	if got := strings.TrimSpace(string(out)); got != "ok" {
		t.Fatalf("DecodedPlayerCheck printed %q", got)
	}
}
