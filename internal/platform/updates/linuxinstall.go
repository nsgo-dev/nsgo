//go:build (linux || darwin) && !nsgo_noupdates

package updates

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// linuxProbeTimeout bounds all the package manager queries ResolveLinux makes as the app starts; one that runs out reports the copy as unknown.
const linuxProbeTimeout = 2 * time.Second

// ResolveLinux finds out, once as the app starts and before the first view, where the running copy came from and how it updates: exe is its executable, appImage the AppImage it runs from, if any, and sandbox the Flatpak or Snap it runs in. A build that checks for updates asks the package managers too, then decide, the app's update policy, whose action it keeps in c.Action, taking the release's page for one the copy cannot take (driver.UpdateOrigin.Can) or a package where pkexec, which installs it, is not on PATH, and turns into c's Store, PageOnly or Declined. Any other build reports only what the path tells, and names its sandbox or store as Store.
func ResolveLinux(c Config, exe, appImage, sandbox string, decide func(driver.UpdateOrigin) driver.UpdateAction) Config {
	in, known := linuxOriginOf(exe, appImage, sandbox)
	if !c.Checks(false) {
		c.Origin = in
		if in.Kind == driver.UpdateOriginPackage {
			c.Store = in.Manager
		}
		return c
	}
	if !known {
		ctx, cancel := context.WithTimeout(context.Background(), linuxProbeTimeout)
		in = ProbeLinuxOrigin(ctx, exe)
		cancel()
	}
	return c.Decide(in, func(in driver.UpdateOrigin) driver.UpdateAction {
		a := decide(in)
		if a == driver.UpdateActionPackage && in.Kind == driver.UpdateOriginPackage {
			// dpkg and pacman install through pkexec, so a system without it offers the page instead.
			if _, err := exec.LookPath("pkexec"); err != nil {
				return driver.UpdateActionPage
			}
		}
		return a
	})
}

// linuxManager is a package manager ProbeLinuxOrigin asks: owner reports the package owning a file, or owned false where none does, and marked whether that package carries the direct-release marker, nil for a manager NSGo builds no packages for.
type linuxManager struct {
	name, command string
	owner         func(ctx context.Context, exe string) (pkg string, owned bool, err error)
	marked        func(ctx context.Context, pkg string) (bool, error)
}

var linuxManagers = []linuxManager{
	{"dpkg", "dpkg-query", dpkgOwner, dpkgMarked},
	{"pacman", "pacman", pacmanOwner, pacmanMarked},
	{"rpm", "rpm", rpmOwner, nil},
}

// ProbeLinuxOrigin asks each package manager on PATH, dpkg, pacman and rpm, which package owns exe, and the owner's whether it carries the direct-release marker, within ctx. It reports a package the first owner names, an executable nothing owns when every manager answers, and OriginUnknown, naming the owner it found if any, when a query failed or ran out of time.
func ProbeLinuxOrigin(ctx context.Context, exe string) driver.UpdateOrigin {
	in := driver.UpdateOrigin{Path: exe, Writable: dirWritable(exe)}
	if exe == "" {
		return in
	}
	failed := false
	for _, m := range linuxManagers {
		if _, err := exec.LookPath(m.command); err != nil {
			continue
		}
		pkg, owned, err := m.owner(ctx, exe)
		if err != nil {
			failed = true
			continue
		}
		if !owned {
			continue
		}
		in.Manager, in.Package = m.name, pkg
		if m.marked != nil {
			direct, err := m.marked(ctx, pkg)
			if err != nil {
				return in
			}
			in.Direct = direct
		}
		in.Kind = driver.UpdateOriginPackage
		return in
	}
	if !failed {
		in.Kind = driver.UpdateOriginBinary
	}
	return in
}

// query runs a package manager's query in the C locale, whose messages the parsers read, and returns its standard output, and standard error with a failure.
func query(ctx context.Context, name string, args ...string) (stdout []byte, stderr string, err error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	// A child the query left behind, as a hung helper could, keeps its output open past the kill.
	cmd.WaitDelay = 100 * time.Millisecond
	err = cmd.Run()
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return out.Bytes(), errOut.String(), err
}

// exitCode is err's exit status, or -1 for an error that is none.
func exitCode(err error) int {
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode()
	}
	return -1
}

// dpkgOwner asks dpkg-query --search, which exits 1 with "no path found" for a path no package owns.
func dpkgOwner(ctx context.Context, exe string) (string, bool, error) {
	out, stderr, err := query(ctx, "dpkg-query", "--search", dpkgPattern.Replace(exe))
	if err != nil {
		if exitCode(err) == 1 && strings.Contains(stderr, "no path found") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("updater: dpkg-query --search: %w", err)
	}
	pkg, err := parseDpkgSearchOutput(string(out), exe)
	return pkg, err == nil, err
}

// dpkgMarked reads the marker field of the installed package, which dpkg keeps in its status database with the package's other fields.
func dpkgMarked(ctx context.Context, pkg string) (bool, error) {
	out, _, err := query(ctx, "dpkg-query", "--show", "--showformat=${"+DebChannelField+"}\\n", pkg)
	if err != nil {
		return false, fmt.Errorf("updater: dpkg-query --show: %w", err)
	}
	return dpkgShowsDirect(string(out)), nil
}

// dpkgShowsDirect reports whether every instance dpkg-query --show printed, a line each for each architecture installed, which is empty for one without the field, carries the direct marker.
func dpkgShowsDirect(out string) bool {
	out = strings.TrimSuffix(out, "\n")
	if out == "" {
		return false
	}
	for line := range strings.SplitSeq(out, "\n") {
		if strings.TrimSpace(line) != DirectChannel {
			return false
		}
	}
	return true
}

// pacmanOwner asks pacman --query --owns, which says "No package owns" for a path no package owns.
func pacmanOwner(ctx context.Context, exe string) (string, bool, error) {
	out, stderr, err := query(ctx, "pacman", "--query", "--owns", exe)
	if err != nil {
		if exitCode(err) == 1 && strings.Contains(stderr, "No package owns") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("updater: pacman --query --owns: %w", err)
	}
	pkg, err := parsePacmanOwnsOutput(string(out))
	return pkg, err == nil, err
}

// pacmanMarked reads the package's extended data, which pacman 6.1 and later keep from .PKGINFO's xdata entries and print with a second --info.
func pacmanMarked(ctx context.Context, pkg string) (bool, error) {
	out, _, err := query(ctx, "pacman", "--query", "--info", "--info", pkg)
	if err != nil {
		return false, fmt.Errorf("updater: pacman --query --info: %w", err)
	}
	return pacmanShowsDirect(string(out)), nil
}

// pacmanShowsDirect reports whether the Extended Data of pacman --query --info --info lists the direct marker: its entries follow the label, the first on its line and each other on an indented line of its own.
func pacmanShowsDirect(out string) bool {
	in := false
	for line := range strings.SplitSeq(out, "\n") {
		if label, value, ok := strings.Cut(line, ":"); ok && line != "" && line[0] != ' ' {
			in = strings.TrimSpace(label) == "Extended Data"
			line = value
		} else if line == "" || line[0] != ' ' {
			in = false
		}
		if in && strings.TrimSpace(line) == ArchChannelKey+"="+DirectChannel {
			return true
		}
	}
	return false
}

// rpmOwner asks rpm --query --file, which says "is not owned by any package" for a path no package owns.
func rpmOwner(ctx context.Context, exe string) (string, bool, error) {
	out, stderr, err := query(ctx, "rpm", "--query", "--file", "--queryformat", "%{NAME}\\n", exe)
	if err != nil {
		if exitCode(err) == 1 && strings.Contains(string(out)+stderr, "is not owned by any package") {
			return "", false, nil
		}
		return "", false, fmt.Errorf("updater: rpm --query --file: %w", err)
	}
	names := strings.Fields(string(out))
	if len(names) != 1 {
		return "", false, fmt.Errorf("updater: rpm names %d packages owning %q", len(names), filepath.Clean(exe))
	}
	return names[0], true, nil
}
