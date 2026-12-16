package core

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"cherry-desktop/internal/steam"
)

func TestNewVersion(t *testing.T) {
	var published atomic.Value
	published.Store("0.1.1")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(published.Load().(string) + "\n"))
	}))
	defer s.Close()

	c := New(Options{DataDir: t.TempDir(), Version: "0.1.1", NoSync: true, UpdateURL: s.URL, UpdateEvery: 10 * time.Millisecond,
		Notify: quiet{}, Hotkey: noKeys{}, SteamEnv: func() steam.Env { return steam.Env{} }}) // never this PC's own KovaaK's
	c.Start()
	defer c.Stop()

	shows := func(want string) {
		t.Helper()
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if c.Snapshot().NewVersion == want {
				return
			}
		}
		t.Fatalf("shows %q, want %q", c.Snapshot().NewVersion, want)
	}

	time.Sleep(60 * time.Millisecond)
	shows("") // the same version
	published.Store("0.2.0")
	shows("0.2.0") // published while the app was open
	published.Store("garbage")
	time.Sleep(60 * time.Millisecond)
	shows("0.2.0") // a bad file takes nothing away
	published.Store("0.1.0")
	shows("") // an older one is not an update
}
