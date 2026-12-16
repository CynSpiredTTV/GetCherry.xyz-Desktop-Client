package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const key = "cd_ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"

func server(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	s := httptest.NewServer(h)
	t.Cleanup(s.Close)
	return New(s.URL, key, "0.1.0")
}

func TestHeadersAndBody(t *testing.T) {
	var got *http.Request
	var body string
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		got = r.Clone(context.Background())
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(201)
		w.Write([]byte(`{"ok":true,"label":"Warm-up 1/2"}`))
	})
	res, err := c.PostRun(context.Background(), RunBody{Scenario: "A", Score: 1.5, PlayedAt: "p", ExtID: "e", Day: "auto", Stats: map[string]float64{"hits": 3}})
	if err != nil || res.Label != "Warm-up 1/2" {
		t.Fatal(res, err)
	}
	for h, want := range map[string]string{"Authorization": "Bearer " + key, "X-Cherry-App": "0.1.0", "Content-Type": "application/json", "User-Agent": "CherryDesktop/0.1.0 (Windows)"} {
		if v := got.Header.Get(h); v != want {
			t.Errorf("%s = %q", h, v)
		}
	}
	if _, ok := got.Header["Origin"]; ok {
		t.Error("Origin must not be sent")
	}
	if body != `{"scenario":"A","score":1.5,"played_at":"p","ext_id":"e","day":"auto","stats":{"hits":3}}` {
		t.Error("body", body)
	}
}

func TestLinkSendsNoKeyAndWaits(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("signing in sends no key")
		}
		if r.URL.Path == "/api/app/v1/link/start" {
			w.Write([]byte(`{"device_code":"d","user_code":"AAAA-BBBB","verification_uri_complete":"x","interval":5}`))
			return
		}
		calls++
		if calls == 1 {
			w.WriteHeader(202)
			w.Write([]byte(`{"status":"pending"}`))
			return
		}
		w.Write([]byte(`{"key":"` + key + `"}`))
	}))
	defer s.Close()
	c := New(s.URL, "", "0.1.0")
	l, err := c.LinkStart(context.Background(), "Cherry desktop", []string{"app"})
	if err != nil || l.UserCode != "AAAA-BBBB" {
		t.Fatal(l, err)
	}
	if k, err := c.LinkPoll(context.Background(), "d"); k != "" || err != nil {
		t.Fatal("pending", k, err)
	}
	if k, err := c.LinkPoll(context.Background(), "d"); k != key || err != nil {
		t.Fatal("approved", err)
	}
}

func TestAnswerTable(t *testing.T) {
	cases := []struct {
		status int
		body   string
		kind   Kind
	}{
		{400, `{"code":"bad_param"}`, KindBug}, {401, `{"code":"key"}`, KindKey}, {403, `{"code":"banned"}`, KindBanned},
		{403, `{"code":"scope"}`, KindScope}, {403, `{"code":"denied"}`, KindDenied}, {403, `{"code":"browser"}`, KindBug},
		{404, `{"code":"gone"}`, KindNotFound}, {405, `{"code":"method"}`, KindBug}, {409, `{"code":"busy"}`, KindBusy},
		{409, `{"code":"bench"}`, KindBench}, {409, `{"code":"taken"}`, KindConflict}, {412, `{"code":"stale"}`, KindConflict},
		{410, `{"code":"resync"}`, KindResync}, {410, `{"code":"expired"}`, KindExpired},
		{422, `{"code":"not_viscose"}`, KindNotViscose}, {422, `{"code":"other_bench"}`, KindOtherBench},
		{422, `{"code":"too_fast"}`, KindRefused}, {426, `{"code":"update"}`, KindUpdate},
		{429, `{"code":"rate"}`, KindRate}, {500, `{}`, KindOffline}, {302, ``, KindOffline}, {200, `not json`, KindOffline},
	}
	for _, tc := range cases {
		c := server(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			w.Write([]byte(tc.body))
		})
		_, err := c.PostRun(context.Background(), RunBody{})
		if err == nil || AsError(err).Kind != tc.kind {
			t.Errorf("%d %s: got %v", tc.status, tc.body, err)
		}
	}
}

func TestRetryAfterAndNotModified(t *testing.T) {
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"1"` {
			w.Header().Set("X-Cherry-Rev", "7")
			w.WriteHeader(304)
			return
		}
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(429)
	})
	_, err := c.Meta(context.Background())
	if AsError(err).RetryAfter != 30*time.Second {
		t.Fatal(err)
	}
	res, err := c.Do(context.Background(), "GET", "/plan", nil, nil, map[string]string{"If-None-Match": `"1"`})
	if err != nil || !res.NotModified || res.Rev != 7 {
		t.Fatal(res, err)
	}
}

func TestLive(t *testing.T) {
	c := server(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("retry: 5000\nevent: hello\ndata: {\"rev\":9}\n\n: hb\nevent: change\ndata: {\"rev\":10}\n\n"))
	})
	var got []string
	c.Live(context.Background(), func(e string, d []byte) { got = append(got, e+" "+string(d)) })
	if strings.Join(got, "|") != `hello {"rev":9}|change {"rev":10}` {
		t.Fatal(got)
	}
}

func TestNetworkErrorHidesKey(t *testing.T) {
	var log strings.Builder
	c := New("http://127.0.0.1:1", key, "0.1.0")
	c.Logf = func(f string, a ...any) { log.WriteString(f) }
	_, err := c.State(context.Background(), 0)
	if AsError(err).Kind != KindOffline || strings.Contains(err.Error()+log.String(), key) {
		t.Fatal(err)
	}
}
