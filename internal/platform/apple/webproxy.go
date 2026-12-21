//go:build darwin

package apple

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

var webProxyAPI struct {
	once      sync.Once
	available bool
}

func bindWebProxyAPI() bool {
	webProxyAPI.once.Do(func() {
		webProxyAPI.available = loadWebProxyAPI()
	})
	return webProxyAPI.available
}

func loadWebProxyAPI() bool {
	return ffi.LoadNetwork() && ffi.HasNwEndpointCreateHost() && ffi.HasNwProxyConfigCreateHttpConnect() &&
		ffi.HasNwProxyConfigCreateSocksv5() && ffi.HasNwTlsCreateOptions() && ffi.HasNwProxyConfigSetUsernameAndPassword() &&
		ffi.HasNwProxyConfigAddExcludedDomain() && ffi.HasNwRelease()
}

// nsUUID returns a retained NSUUID parsed from s, or 0 if invalid.
func nsUUID(s string) objc.ID {
	return ffi.GetIDOfID(ffi.GetID(objc.ID(Class("NSUUID")), sel("alloc")), sel("initWithUUIDString:"), NSString(s))
}

// webDataStoreForName returns the WKWebsiteDataStore for name (the default store when empty, or the named persistent store on macOS 14+ / iOS 17+). Returns (0, false) when a named store is requested on an OS without dataStoreForIdentifier:.
func webDataStoreForName(name string) (objc.ID, bool) {
	cls := objc.ID(Class("WKWebsiteDataStore"))
	if name == "" {
		return ffi.GetID(cls, sel("defaultDataStore")), true
	}
	if !responds(cls, "dataStoreForIdentifier:") {
		return 0, false
	}
	uuid := nsUUID(driver.WebDataStoreUUID(name))
	if uuid == 0 {
		return 0, false
	}
	defer ffi.Send(uuid, sel("release"))
	store := ffi.GetIDOfID(cls, sel("dataStoreForIdentifier:"), uuid)
	return store, store != 0
}

// applyWebProxy configures store's proxyConfigurations from p on macOS 14+ / iOS 17+.
// When p.URL is empty it clears any proxy configurations previously attached to store.
func applyWebProxy(store objc.ID, p driver.WebProxy) error {
	if p.URL == "" {
		if store != 0 && responds(store, "setProxyConfigurations:") {
			ffi.SendID(store, sel("setProxyConfigurations:"), objc.ID(0))
		}
		return nil
	}
	parsed, err := driver.ParseWebProxy(p)
	if err != nil {
		return err
	}
	if store == 0 || !responds(store, "setProxyConfigurations:") || !bindWebProxyAPI() {
		return fmt.Errorf("nsgo: web view proxies require macOS 14 or iOS 17 or later: %w", errors.ErrUnsupported)
	}
	endpoint := ffi.NwEndpointCreateHost(parsed.Host, parsed.Port)
	if endpoint == 0 {
		return fmt.Errorf("nsgo: could not create proxy endpoint for %s:%s", parsed.Host, parsed.Port)
	}
	defer ffi.NwRelease(uintptr(endpoint))

	var cfg objc.ID
	switch parsed.Scheme {
	case "http":
		cfg = ffi.NwProxyConfigCreateHttpConnect(endpoint, 0)
	case "https":
		tls := ffi.NwTlsCreateOptions()
		if tls == 0 {
			return errors.New("nsgo: could not create TLS options for HTTPS proxy")
		}
		cfg = ffi.NwProxyConfigCreateHttpConnect(endpoint, tls)
		ffi.NwRelease(uintptr(tls))
	case "socks5":
		cfg = ffi.NwProxyConfigCreateSocksv5(endpoint)
	default:
		return fmt.Errorf("nsgo: unsupported web view proxy scheme %q", parsed.Scheme)
	}
	if cfg == 0 {
		return fmt.Errorf("nsgo: could not create proxy configuration for %s", parsed.ServerURL())
	}
	defer ffi.NwRelease(uintptr(cfg))

	if parsed.HasAuth {
		ffi.NwProxyConfigSetUsernameAndPassword(cfg, parsed.Username, parsed.Password)
	}
	for _, entry := range parsed.Bypass {
		if domain := appleProxyExcludedDomain(entry); domain != "" {
			ffi.NwProxyConfigAddExcludedDomain(cfg, domain)
		}
	}
	arr := ffi.GetIDOfID(objc.ID(Class("NSArray")), sel("arrayWithObject:"), cfg)
	ffi.SendID(store, sel("setProxyConfigurations:"), arr)
	return nil
}

// appleProxyExcludedDomain converts a bypass rule (such as "*.internal" or "localhost")
// into the domain suffix form nw_proxy_config_add_excluded_domain expects.
func appleProxyExcludedDomain(entry string) string {
	s := strings.TrimSpace(entry)
	if s == "" || s == "*" {
		return ""
	}
	if strings.HasPrefix(s, "*.") {
		return s[1:] // ".internal"
	}
	return s
}
