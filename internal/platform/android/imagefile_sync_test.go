package android

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestImageFileCapabilityBitAndJavaSync(t *testing.T) {
	if capImageFile == 0 || capImageFile&(capImageFile-1) != 0 {
		t.Fatalf("capImageFile %d is not a single bit", capImageFile)
	}
	if capImageFile&(capFolderWrite|capNotificationImage|capPanScrollHandoff|capActiveDescendant) != 0 {
		t.Fatalf("capImageFile %d collides with seventh capability bits", capImageFile)
	}
	if (imageFromFile|imageFromAsset)&1 != 0 || imageFromFile&imageFromAsset != 0 {
		t.Fatal("imageFromFile and imageFromAsset collide with each other, msgImage's parts or msgCanvasImage's unavailable bit")
	}
	testhost.RequireSource(t)
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join("java", "dev", "oneo", "nsgo", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	proto := read("Protocol.java")
	for name, want := range map[string]int{"CAP_IMAGE_FILE": capImageFile, "IMAGE_FROM_FILE": imageFromFile, "IMAGE_FROM_ASSET": imageFromAsset} {
		m := regexp.MustCompile(name + `\s*=\s*(0x[0-9a-fA-F]+|\d+);`).FindStringSubmatch(proto)
		if m == nil {
			t.Fatalf("Protocol.java has no %s", name)
		}
		got, err := strconv.ParseInt(m[1], 0, 32)
		if err != nil || int(got) != want {
			t.Fatalf("Protocol.java %s = %s, want %d", name, m[1], want)
		}
	}
	if !strings.Contains(read("NsgoView.java"), "Protocol.CAP_IMAGE_FILE") {
		t.Fatal("NsgoView.java does not advertise Protocol.CAP_IMAGE_FILE")
	}
}
