//go:build linux

package main

import (
	"crypto/tls"
	_ "unsafe" // for go:linkname
)

// crypto/tls offers a fixed list of TLS 1.3 cipher suites, and as a server
// selects from the same fixed list. It can't be changed through tls.Config:
// tls.Config.CipherSuites only applies to TLS 1.2 and earlier.
//
// In the default list TLS_AES_128_GCM_SHA256 comes first. A server that picks
// by its own preference order (such as an AWS load balancer), or that follows
// the order of the client, therefore ends up with AES-128 even when it also
// supports AES-256. The server policy can't be changed, as other clients need
// AES-128 to keep working, so the only lever is what this binary offers.
//
// Take TLS_AES_128_GCM_SHA256 out of the lists crypto/tls uses, for every TLS
// 1.3 client and server in this binary (the CLI, the daemon, containerd, ...).
// What remains is Go's own list in Go's own order: AES-256-GCM and ChaCha20.
// ChaCha20 stays because Go prefers it on CPUs without AES hardware. To allow
// AES-256-GCM only, also drop TLS_CHACHA20_POLY1305_SHA256 here.
//
// This relies on the two variables below, which crypto/tls keeps reachable
// through go:linkname for packages such as quic-go ("Do not remove or change
// the type signature", see https://go.dev/issue/67401). That is a promise by
// the Go team about an internal detail, so tls_ciphers_test.go checks the
// effect on the wire and will fail when a Go upgrade stops this from working.
// The TLS 1.3 FIPS list has no linkname, so it is left alone, and is only used
// with the Go FIPS 140 mode, which this binary does not enable.
//
//go:linkname defaultCipherSuitesTLS13 crypto/tls.defaultCipherSuitesTLS13
var defaultCipherSuitesTLS13 []uint16

//go:linkname defaultCipherSuitesTLS13NoAES crypto/tls.defaultCipherSuitesTLS13NoAES
var defaultCipherSuitesTLS13NoAES []uint16

func init() {
	defaultCipherSuitesTLS13 = withoutAES128(defaultCipherSuitesTLS13)
	defaultCipherSuitesTLS13NoAES = withoutAES128(defaultCipherSuitesTLS13NoAES)
}

// withoutAES128 returns a copy of suites without TLS_AES_128_GCM_SHA256.
func withoutAES128(suites []uint16) []uint16 {
	out := make([]uint16, 0, len(suites))
	for _, s := range suites {
		if s != tls.TLS_AES_128_GCM_SHA256 {
			out = append(out, s)
		}
	}
	return out
}
