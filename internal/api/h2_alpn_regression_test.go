package api

import (
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The default mutation transport must work against a server that offers HTTP/2:
// it may only offer http/1.1 via ALPN, or the server replies in h2 frames.
func TestMutationTransportNegotiatesHTTP1AgainstH2Server(t *testing.T) {
	s := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 1 {
			t.Errorf("mutation used %s", r.Proto)
		}
		_, _ = io.WriteString(w, `{"data":{"transaction":{"id":"fixture"}}}`)
	}))
	s.EnableHTTP2 = true
	s.StartTLS()
	defer s.Close()

	c := NewClient(ClientConfig{BaseURL: s.URL})
	// Trust the test certificate without replacing the production ALPN settings.
	pool := x509.NewCertPool()
	pool.AddCert(s.Certificate())
	c.mutationTransport.TLSClientConfig.RootCAs = pool

	if _, err := c.Put("/budgets/last-used/transactions/fixture", map[string]any{"transaction": map[string]any{"memo": "m"}}); err != nil {
		t.Fatal(err)
	}
}
