//go:build darwin && !ios

package apple

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// spotlightSignedTest is set in the environment of the signed copy runSignedCopy starts.
const spotlightSignedTest = "NSGO_SPOTLIGHT_SIGNED_TEST"

// runSignedCopy runs t's test again in a copy of the test binary signed ad hoc, as nsgo dev signs an app.
func runSignedCopy(t *testing.T) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	signed := filepath.Join(t.TempDir(), filepath.Base(self))
	if err := os.WriteFile(signed, data, 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "codesign", "--force", "--sign", "-", signed).CombinedOutput(); err != nil {
		t.Fatalf("codesign: %v\n%s", err, out)
	}
	cmd := exec.CommandContext(t.Context(), signed, "-test.run=^"+t.Name()+"$", "-test.v")
	cmd.Env = append(os.Environ(), spotlightSignedTest+"=1")
	if out, err := cmd.CombinedOutput(); err != nil || !bytes.Contains(out, []byte("--- PASS: "+t.Name())) {
		t.Fatalf("the signed copy: %v\n%s", err, out)
	}
}

func TestSpotlightIndexAndActivityResolution(t *testing.T) {
	StartSearchIndex()
	host := driver.CurrentSearchIndexHost()
	if host == nil {
		t.Skip("CoreSpotlight indexing is unavailable in this environment")
	}
	// corespotlightd refuses a process without a code signature (CSIndexErrorDomain -1003), and Go's linker signs only arm64 executables.
	if runtime.GOARCH == "amd64" && os.Getenv(spotlightSignedTest) == "" {
		runSignedCopy(t)
		return
	}

	item := driver.SearchItem{
		ID:       "nsgo-test-server-prod",
		Title:    "Production Server",
		Subtitle: "us-east-1 cluster",
		Keywords: []string{"prod", "ssh"},
		Link:     "myapp://servers/prod",
	}
	t.Cleanup(func() {
		_ = host.Remove([]string{item.ID})
	})

	if err := host.Index([]driver.SearchItem{item}); err != nil {
		t.Fatalf("host.Index: %v", err)
	}

	// Simulate a cold launch by clearing the in-memory cache so
	// SpotlightActivityLink must rehydrate from NSUserDefaults.
	spotlight.mu.Lock()
	spotlight.loaded = false
	spotlight.links = nil
	spotlight.mu.Unlock()

	var gotLink string
	WithPool(func() {
		act := objc.ID(Class("NSUserActivity")).Send(sel("alloc")).Send(sel("initWithActivityType:"), NSString(spotlightActionType))
		defer act.Send(sel("release"))
		info := objc.ID(Class("NSDictionary")).Send(
			sel("dictionaryWithObject:forKey:"),
			NSString(item.ID),
			NSString(spotlightActivityIdentifierKey),
		)
		act.Send(sel("setUserInfo:"), info)
		gotLink = SpotlightActivityLink(act)
	})
	if gotLink != item.Link {
		t.Fatalf("SpotlightActivityLink = %q, want %q", gotLink, item.Link)
	}

	// Non-Spotlight activities are ignored.
	var otherLink string
	WithPool(func() {
		act := objc.ID(Class("NSUserActivity")).Send(sel("alloc")).Send(sel("initWithActivityType:"), NSString("NSUserActivityTypeBrowsingWeb"))
		defer act.Send(sel("release"))
		otherLink = SpotlightActivityLink(act)
	})
	if otherLink != "" {
		t.Fatalf("non-Spotlight activity link = %q, want empty", otherLink)
	}

	if err := host.Remove([]string{item.ID}); err != nil {
		t.Fatalf("host.Remove: %v", err)
	}
	if link := lookupSpotlightLink(item.ID); link != "" {
		t.Fatalf("after Remove lookupSpotlightLink = %q, want empty", link)
	}
}
