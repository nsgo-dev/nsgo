package updater

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/logging"
)

const mirrorsKey = "mirrors"
const sourceKey = "source"
const acceptedKey = "accepted"

// Mirrors lists the sources Linux and direct Android read the release manifest and its packages through before their origin: the https URL prefixes SetMirrors set, else those nsgo.yaml's updates.mirrors lists. Each goes before the full URL, as https://mirror.example/https://example.com/nsgo-update.yaml, and they are tried in order, except that the source that served the last check, a mirror or the origin, goes first. Every source shares the check's deadline, and the manifest's signature and the package's SHA-256 decide what is accepted, wherever it came from.
func Mirrors(cx *core.Scope) []string {
	if mirrors, ok := ownMirrors(cx); ok {
		return mirrors
	}
	return core.UpdaterMirrors(cx)
}

// SetMirrors replaces the mirrors checks read through, such as with sources the app's user chose, and keeps them across launches in the updater's private partition; an empty list reads from the origin alone, and nil restores nsgo.yaml's updates.mirrors. Each must be an https URL, which is put before the full URL of what is read. It returns an error, and changes nothing, for one that is not.
func SetMirrors(cx *core.Scope, mirrors []string) error {
	for _, m := range mirrors {
		u, err := url.Parse(m)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.ContainsAny(m, " \t\r\n") {
			return fmt.Errorf("updater: mirror %q is not an https URL", m)
		}
	}
	storage := scheduleStorage(cx)
	if mirrors == nil {
		storage.RemoveItem(mirrorsKey)
		return storage.Err()
	}
	return storage.SetItem(mirrorsKey, strings.Join(mirrors, "\n"))
}

// ownMirrors are the mirrors SetMirrors kept, and whether it kept any.
func ownMirrors(cx *core.Scope) ([]string, bool) {
	value, ok := scheduleStorage(cx).GetItem(mirrorsKey)
	if !ok {
		return nil, false
	}
	return strings.FieldsFunc(value, func(r rune) bool { return r == '\n' }), true
}

// withSources adds to r what a check through the release manifest needs from the last: the app's own mirrors, nil leaving nsgo.yaml's to the backend, the source that served last and the newest build each manifest listed when accepted.
func withSources(cx *core.Scope, r core.UpdateRequest) core.UpdateRequest {
	if mirrors, ok := ownMirrors(cx); ok {
		r.Mirrors = append([]string{}, mirrors...)
	}
	storage := scheduleStorage(cx)
	r.Source, _ = storage.GetItem(sourceKey)
	if value, ok := storage.GetItem(acceptedKey); ok {
		for line := range strings.SplitSeq(value, "\n") {
			if u, build, ok := strings.Cut(line, "\t"); ok && u != "" && build != "" {
				if r.Accepted == nil {
					r.Accepted = map[string]string{}
				}
				r.Accepted[u] = build
			}
		}
	}
	return r
}

// keepSources keeps what c says served and was accepted, for the next check.
func keepSources(cx *core.Scope, c core.UpdateCheck) {
	storage := scheduleStorage(cx)
	if c.Source != "" {
		if err := storage.SetItem(sourceKey, c.Source); err != nil {
			logging.Errorf("updater: %v", err)
		}
	}
	if len(c.Accepted) > 0 {
		lines := make([]string, 0, len(c.Accepted))
		for u, build := range c.Accepted {
			lines = append(lines, u+"\t"+build)
		}
		slices.Sort(lines)
		if err := storage.SetItem(acceptedKey, strings.Join(lines, "\n")); err != nil {
			logging.Errorf("updater: %v", err)
		}
	}
}
