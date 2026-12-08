package core

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

// A caller-supplied TLSConfig verifies VMS against the caller's roots, for the token request and
// for resource calls, and a client without those roots refuses the same server.
func TestTLSConfigVerifiesAgainstTheCallersRoots(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/token/":
			_, _ = w.Write([]byte(`{"access":"a","refresh":"r"}`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.ParseUint(u.Port(), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())

	cases := []struct {
		name    string
		tls     *tls.Config
		wantErr bool
	}{
		{"with the server's root", &tls.Config{RootCAs: roots}, false},
		{"with the system roots only", nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			config := &VMSConfig{Host: u.Hostname(), Port: port, Username: "admin", Password: "123456", SslVerify: true, TLSConfig: c.tls}
			if err := config.Validate(WithAuth, WithHost, WithUserAgent, WithFillFn, WithApiVersion("v5"), WithMaxConnections(10)); err != nil {
				t.Fatal(err)
			}
			session, err := NewVMSSession(config)
			if err != nil {
				t.Fatal(err)
			}
			err = session.auth.authorize()
			if (err != nil) != c.wantErr {
				t.Fatalf("authorize error = %v, want error %v", err, c.wantErr)
			}
		})
	}
}

// The client raises a caller's MinVersion to TLS 1.2 and never changes the caller's own config.
func TestClientTLSConfigClonesAndRaisesMinVersion(t *testing.T) {
	custom := &tls.Config{MinVersion: tls.VersionTLS10}
	got := clientTLSConfig(false, custom)
	if got == custom {
		t.Fatal("clientTLSConfig returned the caller's config instead of a clone")
	}
	if got.MinVersion != tls.VersionTLS12 || custom.MinVersion != tls.VersionTLS10 {
		t.Fatalf("MinVersion = %x (caller %x), want 0x303 and the caller's unchanged", got.MinVersion, custom.MinVersion)
	}
	if got.InsecureSkipVerify {
		t.Fatal("a caller's config must not turn verification off")
	}
}
