//go:build linux && !android && !nsgo_steam && !nsgo_noupdates

package linux

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPolkitReadyFindsAMissingAuthenticationAgent(t *testing.T) {
	alreadyExists := errors.New("GDBus.Error:org.freedesktop.PolicyKit1.Error.Failed: An authentication agent already exists for the given subject")
	for _, tc := range []struct {
		name                  string
		authorized, challenge bool
		authorizeErr          error
		session               string
		sessionErr            error
		registerErr           error
		want                  error
		registered            bool
	}{
		{name: "no polkit", authorizeErr: errNoPolkit, want: errNoPolkit},
		{name: "no GLib", authorizeErr: errNoGLib},
		{name: "polkit times out", authorizeErr: errors.New("Timeout was reached")},
		{name: "authorized without asking", authorized: true},
		{name: "not permitted", want: errNotPermitted},
		{name: "an agent runs", challenge: true, session: "2", registerErr: alreadyExists, registered: true},
		{name: "no agent runs", challenge: true, session: "2", want: errNoPolkitAgent, registered: true},
		{name: "no session", challenge: true, sessionErr: errors.New("No session")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registered := false
			got := polkitReady(polkitAuthority{
				authorize: func() (bool, bool, error) { return tc.authorized, tc.challenge, tc.authorizeErr },
				session:   func() (string, error) { return tc.session, tc.sessionErr },
				register: func(session string) error {
					if session != tc.session {
						t.Errorf("registered for session %q, want %q", session, tc.session)
					}
					registered = true
					return tc.registerErr
				},
			})
			if got != tc.want || registered != tc.registered {
				t.Fatalf("polkitReady = %v, registered %v; want %v, %v", got, registered, tc.want, tc.registered)
			}
		})
	}
}

func TestAPackageWithoutAnAuthenticationAgentOffersThePageAndNeverRunsPkexec(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	origin := driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: "dpkg", Package: "hello", Direct: true, Path: exe}
	useConfig(t, "1.1.0", origin, driver.UpdateActionPackage)
	updateConfig.Channel, updateConfig.Manifest, updateConfig.ManifestKey = "direct", "https://example.invalid/nsgo-update.yaml", "key"
	bin, logs := t.TempDir(), t.TempDir()
	ran := filepath.Join(logs, "ran")
	for _, name := range []string{"pkexec", "apt-get", "dpkg"} {
		fakeCommand(t, bin, name, `echo `+name+` >> '`+ran+`'`)
	}
	fakeCommand(t, bin, "dpkg-query", `printf 'hello: %s\n' '`+exe+`'`)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("APPIMAGE", "")
	t.Setenv("APPDIR", "")

	useElevation(t, nil)
	if c := elevatedConfig(updateConfig); c.PageOnly || c.State(false).Managed != driver.UpdateManagedSelf {
		t.Fatalf("with an agent the check offers %+v", c.State(false))
	}
	debPath, err := downloadListedLinuxFixture(t, "https://example.com/hello-1.2.0.deb", "1.2.0", buildLinuxTestDeb(t, "hello", "1.2.0", debArchForRuntime()))
	if err != nil {
		t.Fatal(err)
	}
	useElevation(t, errNoPolkitAgent)
	if c := elevatedConfig(updateConfig); !c.PageOnly || c.State(false).Managed != driver.UpdateManagedPage {
		t.Fatalf("without an agent the check offers %+v", c.State(false))
	}
	errs := make(chan error, 1)
	installUpdate(debPath, func(err error) { errs <- err })
	if err := <-errs; err != errNoPolkitAgent {
		t.Fatalf("install without an agent answered %v", err)
	}
	if _, err := os.Stat(ran); !errors.Is(err, os.ErrNotExist) {
		out, _ := os.ReadFile(ran)
		t.Fatalf("ran %s without an agent", out)
	}
}
