package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/vivasoft-ltd/trackd/config"
)

func TestNewIPExtractor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		trusted []string
		peer    string
		xff     string
		want    string
	}{
		{name: "ignores XFF by default", peer: "203.0.113.9:1234", xff: "198.51.100.7", want: "203.0.113.9"},
		{name: "does not trust private peers by default", peer: "10.0.0.2:1234", xff: "198.51.100.7", want: "10.0.0.2"},
		{name: "trusts XFF from a configured proxy", trusted: []string{"10.0.0.0/8"}, peer: "10.0.0.2:1234", xff: "198.51.100.7", want: "198.51.100.7"},
		{name: "ignores XFF from an unconfigured peer", trusted: []string{"10.0.0.0/8"}, peer: "192.0.2.1:1234", xff: "198.51.100.7", want: "192.0.2.1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := testConfig(config.Timeouts{})
			cfg.TrustedProxies = tc.trusted
			srv, err := New(cfg, nil, nil, nil)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("X-Forwarded-For", tc.xff)
			if got := srv.echo.IPExtractor(req); got != tc.want {
				t.Errorf("client IP = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNewInvalidTrustedProxy(t *testing.T) {
	t.Parallel()

	cfg := testConfig(config.Timeouts{})
	cfg.TrustedProxies = []string{"not-a-cidr"}
	if _, err := New(cfg, nil, nil, nil); err == nil {
		t.Fatal("New() = nil, want an invalid CIDR error")
	}
}
