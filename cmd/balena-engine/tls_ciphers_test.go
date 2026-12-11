//go:build linux

package main

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// tls13Suites are all TLS 1.3 cipher suites in crypto/tls, to tell them apart
// from the TLS 1.2 ones in a ClientHello.
var tls13Suites = []uint16{
	tls.TLS_AES_128_GCM_SHA256,
	tls.TLS_AES_256_GCM_SHA384,
	tls.TLS_CHACHA20_POLY1305_SHA256,
}

func TestDefaultTLS13ListsHaveNoAES128(t *testing.T) {
	lists := map[string][]uint16{
		"defaultCipherSuitesTLS13":      defaultCipherSuitesTLS13,
		"defaultCipherSuitesTLS13NoAES": defaultCipherSuitesTLS13NoAES,
	}
	for name, list := range lists {
		if slices.Contains(list, tls.TLS_AES_128_GCM_SHA256) {
			t.Errorf("%s still contains TLS_AES_128_GCM_SHA256: %v", name, list)
		}
		if !slices.Contains(list, tls.TLS_AES_256_GCM_SHA384) {
			t.Errorf("%s does not contain TLS_AES_256_GCM_SHA384: %v", name, list)
		}
	}
}

// TestTLS13ClientHelloOffersAES256 checks what a plain tls.Config really puts
// in a ClientHello. The TLS 1.3 suites can't be configured, so this guards
// against a Go upgrade silently undoing tls_ciphers.go.
func TestTLS13ClientHelloOffersAES256(t *testing.T) {
	offered := make(chan []uint16, 1)

	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	srv.TLS = &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			offered <- slices.Clone(hello.CipherSuites)
			return nil, nil
		},
	}
	srv.StartTLS()
	defer srv.Close()

	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	// A default tls.Config, as used by most call sites.
	conn, err := tls.Dial("tcp", srv.Listener.Addr().String(), &tls.Config{RootCAs: roots})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	var tls13 []uint16
	for _, s := range <-offered {
		if slices.Contains(tls13Suites, s) {
			tls13 = append(tls13, s)
		}
	}
	if slices.Contains(tls13, tls.TLS_AES_128_GCM_SHA256) {
		t.Errorf("ClientHello offers TLS_AES_128_GCM_SHA256: %v", tls13)
	}
	if !slices.Contains(tls13, tls.TLS_AES_256_GCM_SHA384) {
		t.Errorf("ClientHello does not offer TLS_AES_256_GCM_SHA384: %v", tls13)
	}

	state := conn.ConnectionState()
	if state.Version != tls.VersionTLS13 {
		t.Errorf("negotiated %s, expected TLS 1.3", tls.VersionName(state.Version))
	}
	if state.CipherSuite == tls.TLS_AES_128_GCM_SHA256 {
		t.Errorf("negotiated %s", tls.CipherSuiteName(state.CipherSuite))
	}
}
