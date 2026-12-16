package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatest(t *testing.T) {
	var body, sent string
	status := http.StatusOK
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("User-Agent") + "|" + r.Header.Get("Authorization") + r.Header.Get("Cookie") + r.URL.RawQuery
		w.Header().Set("Location", "http://127.0.0.1:1/elsewhere")
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	defer s.Close()

	for in, want := range map[string]string{
		"0.2.0": "0.2.0", "0.2.0\n": "0.2.0", "\ufeff1.0\r\n": "1.0", " v0.10.1 ": "0.10.1",
		"": "", "soon": "", "0.2.0-beta": "", "<html>404</html>": "", "1": "", "0.2.0\nhttps://evil.example": "",
	} {
		body = in
		got, err := Latest(context.Background(), s.URL)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q: got %q, %v", in, got, err)
		}
	}
	if sent != "CherryDesktop|" {
		t.Errorf("sent more than it should: %q", sent)
	}

	body = "9.9.9"
	for _, code := range []int{http.StatusFound, http.StatusNotFound, http.StatusInternalServerError} {
		status = code
		if v, err := Latest(context.Background(), s.URL); err == nil {
			t.Errorf("answer %d gave %q", code, v)
		}
	}
}
