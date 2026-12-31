package updater

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// Configure sets how the app updates (Config) in place of what nsgo build built in. Call it before nsgo.Run, which reads it as the app starts; a later call takes effect at the next launch. It returns an error, and changes nothing, for a feed or mirror that is not an https URL or a channel name SetChannel would refuse, or invalid Windows setup settings. The zero Config restores the build's.
func Configure(c Config) error {
	for _, u := range append([]string{c.Feed}, feedURLs(c.Feeds)...) {
		if u != "" && !httpsURL(u) {
			return fmt.Errorf("updater: feed %q is not an https URL", u)
		}
	}
	for name, u := range c.Feeds {
		if !validChannel(name) || u == "" {
			return fmt.Errorf("updater: feed of release channel %q: name a channel and its https URL", name)
		}
	}
	for _, m := range c.Mirrors {
		if !httpsURL(m) {
			return fmt.Errorf("updater: mirror %q is not an https URL", m)
		}
	}
	for name, takes := range c.Channels {
		for _, channel := range append([]string{name}, takes...) {
			if !validChannel(channel) {
				return fmt.Errorf("updater: release channel %q: use letters, digits, periods, hyphens and underscores", channel)
			}
		}
	}
	var keys []string
	if c.Keys != nil {
		keys = []string{}
	}
	for _, k := range c.Keys {
		k = strings.TrimSpace(k)
		if k == "" || strings.ContainsAny(k, " \t\r\n") {
			return fmt.Errorf("updater: public key %q: give one key per entry", k)
		}
		keys = append(keys, k)
	}
	if setup := c.WindowsSetup; setup != nil {
		if strings.TrimSpace(setup.UninstallKey) == "" || strings.ContainsAny(setup.UninstallKey, "/\\\x00") {
			return fmt.Errorf("updater: Windows setup needs a single uninstall key name")
		}
		for _, args := range [][]string{setup.SilentArgs, setup.RelaunchArgs} {
			for _, arg := range args {
				if strings.ContainsRune(arg, 0) {
					return fmt.Errorf("updater: Windows setup argument contains a NUL")
				}
			}
		}
	}
	var schedule *core.UpdaterSchedule
	if s := c.Schedule; s != nil {
		if s.Interval < 0 {
			return fmt.Errorf("updater: schedule interval %v is negative", s.Interval)
		}
		schedule = &core.UpdaterSchedule{Checks: s.Checks, Downloads: s.Downloads, Interval: s.Interval}
	}
	core.SetUpdaterConfig(core.UpdaterConfig{Version: strings.TrimSpace(c.Version), Build: strings.TrimSpace(c.Build), Feed: c.Feed, Feeds: c.Feeds,
		Keys: keys, Mirrors: c.Mirrors, Channels: c.Channels, Target: c.Target, Schedule: schedule, WindowsSetup: c.WindowsSetup})
	core.SetUpdaterPolicy(c.Policy)
	return nil
}

func feedURLs(feeds map[string]string) []string {
	urls := make([]string, 0, len(feeds))
	for _, u := range feeds {
		urls = append(urls, u)
	}
	return urls
}

// httpsURL reports whether s is an https URL with a host and no user, which the updater reads feeds and mirrors from.
func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && !strings.ContainsAny(s, " \t\r\n")
}
