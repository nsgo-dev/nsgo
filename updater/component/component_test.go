package component

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updatedownload"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/updater/updatehttp"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

func TestStandaloneBinary(t *testing.T) {
	key, err := updatekey.Generate(updatekey.Ed25519)
	if err != nil {
		t.Fatal(err)
	}
	const content = "helper"
	pkg := updatemanifest.Package{Kind: updatemanifest.Binary, URL: "cli", Size: int64(len(content)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(content)))}
	req := Request{App: "dev.example.helper", Version: "1.0", Target: "linux_x64", ManifestURL: "https://example.org/v1/helper.yaml"}
	m := updatemanifest.Manifest{App: req.App, Releases: []updatemanifest.Release{{Version: req.Version, Build: "1", Published: time.Now(), Targets: map[string][]updatemanifest.Package{req.Target: {pkg}}}}}
	sign := func() []byte {
		t.Helper()
		data, err := m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		signed, err := updatemanifest.Sign(data, nil, key)
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	data := sign()
	bin, err := req.Verify(data, key.Public())
	if err != nil {
		t.Fatal(err)
	}
	if bin.Size() != pkg.Size || bin.SHA256() != pkg.SHA256 {
		t.Fatal("wrong package")
	}
	for _, change := range []func(*Request){
		func(q *Request) { q.App = "dev.example.other" },
		func(q *Request) { q.Target = "windows_x64" },
		func(q *Request) { q.Version = "0.9" },
		func(q *Request) { q.ManifestURL = "http://example.org/helper.yaml" },
	} {
		q := req
		change(&q)
		if _, err := q.Verify(data, key.Public()); err == nil {
			t.Errorf("accepted %+v", q)
		}
	}
	if _, err := req.Verify(data); err == nil {
		t.Fatal("accepted an untrusted key")
	}
	if _, err := req.Verify(bytes.Replace(data, []byte(pkg.SHA256), []byte(fmt.Sprintf("%x", sha256.Sum256(nil))), 1), key.Public()); err == nil {
		t.Fatal("accepted modified metadata")
	}
	m.Releases[0].Targets[req.Target] = []updatemanifest.Package{pkg, pkg}
	if _, err := req.Verify(sign(), key.Public()); err == nil {
		t.Fatal("accepted an ambiguous release")
	}
	pkg.Kind = updatemanifest.AppImage
	m.Releases[0].Targets[req.Target] = []updatemanifest.Package{pkg}
	if _, err := req.Verify(sign(), key.Public()); err == nil {
		t.Fatal("selected an application installer")
	}

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/cli" {
			t.Errorf("unexpected URL %v", r.URL)
		}
		io.WriteString(w, content)
	}))
	defer server.Close()
	req.ManifestURL = server.URL + "/v1/helper.yaml"
	bin, err = req.Verify(data, key.Public())
	if err != nil {
		t.Fatal(err)
	}
	old, verify := driver.UpdateHTTP(), updatedownload.VerifyPackage
	t.Cleanup(func() {
		driver.SetUpdateHTTP(old)
		updatedownload.VerifyPackage = verify
	})
	updatehttp.Use(server.Client())
	updatedownload.VerifyPackage = func(*os.File, driver.Update) error {
		t.Error("called the app installer verifier")
		return nil
	}
	privateDir := func() string {
		t.Helper()
		dir := t.TempDir()
		if runtime.GOOS != "windows" {
			if err := os.Chmod(dir, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	path, err := bin.Download(t.Context(), privateDir())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != content {
		t.Fatalf("staged %q: %v", got, err)
	}
	if _, ok := updatedownload.LookupVerified(path); ok {
		t.Fatal("registered component as a staged installer")
	}
	pkg.Kind = updatemanifest.Binary
	pkg.SHA256 = fmt.Sprintf("%x", sha256.Sum256(nil))
	m.Releases[0].Targets[req.Target] = []updatemanifest.Package{pkg}
	bad, err := req.Verify(sign(), key.Public())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.Download(t.Context(), privateDir()); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("bad download err = %v, want SHA-256 mismatch", err)
	}
}
