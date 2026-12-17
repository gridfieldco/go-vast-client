package core

import (
	"crypto/tls"
	"runtime"
	"testing"
	"time"
)

// isolateAuthenticatorCache gives a test an empty authenticator cache and restores the
// process's cache when the test ends.
func isolateAuthenticatorCache(t *testing.T) {
	t.Helper()
	authenticatorsMu.Lock()
	original := authenticators
	authenticators = nil
	authenticatorsMu.Unlock()
	t.Cleanup(func() {
		authenticatorsMu.Lock()
		authenticators = original
		authenticatorsMu.Unlock()
	})
}

// cachedAuthenticators is the number of cache entries whose authenticator is still alive.
func cachedAuthenticators() int {
	authenticatorsMu.Lock()
	defer authenticatorsMu.Unlock()
	n := 0
	for _, entry := range authenticators {
		if entry.get() != nil {
			n++
		}
	}
	return n
}

// collectUntil runs the garbage collector until done reports true or a few seconds pass. A weak
// pointer is cleared by the collection that finds its object unreachable, so one cycle is usually
// enough, but the test does not rely on that.
func collectUntil(t *testing.T, done func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if done() {
			return true
		}
		time.Sleep(10 * time.Millisecond)
	}
	return false
}

// A caller that makes a new TLS configuration for each session, as a client that builds its
// trust per operation does, must not grow the cache without bound. Every entry also carries the
// username and password, so an entry that outlives its sessions keeps the password in memory for
// the life of the process. An authenticator that no session references is collected, and the next
// session's creation drops its entry.
func TestAnUnreferencedAuthenticatorIsCollected(t *testing.T) {
	isolateAuthenticatorCache(t)
	config := func() *VMSConfig {
		return &VMSConfig{Host: "vms.example.test", Port: 443, Username: "admin", Password: "collected-password", TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12}}
	}

	for i := 0; i < 50; i++ {
		session, err := NewVMSSession(config())
		if err != nil {
			t.Fatal(err)
		}
		runtime.KeepAlive(session)
	}
	if !collectUntil(t, func() bool { return cachedAuthenticators() == 0 }) {
		t.Fatalf("%d authenticators are still alive after their sessions were dropped, want 0", cachedAuthenticators())
	}

	held, err := NewVMSSession(config())
	if err != nil {
		t.Fatal(err)
	}
	authenticatorsMu.Lock()
	entries := len(authenticators)
	authenticatorsMu.Unlock()
	if entries != 1 {
		t.Fatalf("the cache holds %d entries after a new session, want 1: the dropped sessions' entries must be removed", entries)
	}
	runtime.KeepAlive(held)
}

// Upstream shares one authenticator, and so one login, between sessions with equal
// configurations. That sharing holds while a session that uses the authenticator is alive, a
// collection included.
func TestALiveSessionKeepsItsAuthenticatorShared(t *testing.T) {
	isolateAuthenticatorCache(t)
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	config := func() *VMSConfig {
		return &VMSConfig{Host: "vms.example.test", Port: 443, Username: "admin", Password: "shared-password", TLSConfig: tlsConfig}
	}

	first, err := NewVMSSession(config())
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	runtime.GC()
	second, err := NewVMSSession(config())
	if err != nil {
		t.Fatal(err)
	}
	if first.GetAuthenticator() != second.GetAuthenticator() {
		t.Fatal("two live sessions with equal configurations got different authenticators, want one shared")
	}
	if n := cachedAuthenticators(); n != 1 {
		t.Fatalf("the cache holds %d live authenticators, want 1", n)
	}
	runtime.KeepAlive(first)
	runtime.KeepAlive(second)
}
