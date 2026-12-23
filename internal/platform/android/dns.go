//go:build (android || nsgoandroidhost) && (nsgo_android_dns || nsgodev || nsgotest)

package android

import (
	"context"
	"errors"
	"net"
)

// useDNS sends the queries Go's resolver makes to the servers the runtime reports, as Android has no resolv.conf and Go's resolver would ask localhost. With cgo, Go resolves host names through bionic's getaddrinfo instead, which follows Private DNS and a VPN's DNS; SRV, TXT and other records, which Go always resolves itself, still reach these servers. Linked only into builds that use Go's net package (cmd/nsgo adds nsgo_android_dns when the app imports net).
func useDNS() {
	net.DefaultResolver = &net.Resolver{
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			servers := dnsServers.Load()
			if servers == nil || len(*servers) == 0 {
				return nil, errors.New("android: no DNS servers")
			}
			// Go tries its default servers in turn, 127.0.0.1 first: map that one to our first and the rest to our second.
			i := 0
			if address != "127.0.0.1:53" {
				i = 1
			}
			var d net.Dialer
			return d.DialContext(ctx, network, net.JoinHostPort((*servers)[i%len(*servers)], "53"))
		},
	}
}
