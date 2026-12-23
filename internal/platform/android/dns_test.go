//go:build (android || nsgoandroidhost) && (nsgo_android_dns || nsgodev || nsgotest)

package android

import (
	"net"
	"testing"
)

func TestUseDNSLeavesHostNamesToTheSystemResolver(t *testing.T) {
	saved := net.DefaultResolver
	t.Cleanup(func() { net.DefaultResolver = saved })
	useDNS()
	if net.DefaultResolver.PreferGo {
		t.Error("PreferGo keeps host names from bionic's getaddrinfo, and so from Private DNS, where cgo is linked")
	}
	if net.DefaultResolver.Dial == nil {
		t.Error("no Dial: SRV and TXT lookups, which Go always resolves itself, would ask localhost")
	}
}
