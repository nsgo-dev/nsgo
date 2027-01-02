package codesign

import (
	"bytes"
	"crypto/x509"
	"embed"
	"slices"
	"sync"
)

// certs holds Apple's public certificate authorities that issue signing certificates, as https://www.apple.com/certificateauthority/ publishes them, since a .p12 usually holds its own certificate alone and a signature must carry those above it.
//
//go:embed certs/*.der
var certs embed.FS

var authorities = sync.OnceValue(func() []*x509.Certificate {
	entries, err := certs.ReadDir("certs")
	if err != nil {
		panic(err)
	}
	var out []*x509.Certificate
	for _, e := range entries {
		data, err := certs.ReadFile("certs/" + e.Name())
		if err != nil {
			panic(err)
		}
		c, err := x509.ParseCertificate(data)
		if err != nil {
			panic(err)
		}
		out = append(out, c)
	}
	return out
})

// Chain returns the certificates above leaf up to Apple's root, or none when Apple did not issue it.
func Chain(leaf *x509.Certificate) []*x509.Certificate {
	var chain []*x509.Certificate
	for c := leaf; !bytes.Equal(c.RawSubject, c.RawIssuer); {
		i := slices.IndexFunc(authorities(), func(a *x509.Certificate) bool {
			return bytes.Equal(a.RawSubject, c.RawIssuer) && c.CheckSignatureFrom(a) == nil
		})
		if i < 0 {
			return nil
		}
		c = authorities()[i]
		chain = append(chain, c)
	}
	return chain
}
