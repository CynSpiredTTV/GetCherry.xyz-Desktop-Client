package picture

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fake func(*http.Request) *http.Response

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) {
	res := f(r)
	res.Request = r
	return res, nil
}

func answer(status int, body []byte, header ...string) *http.Response {
	h := http.Header{}
	for i := 0; i+1 < len(header); i += 2 {
		h.Set(header[i], header[i+1])
	}
	return &http.Response{StatusCode: status, Header: h, Body: io.NopCloser(bytes.NewReader(body))}
}

func tiny(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAvatar(t *testing.T) {
	img := tiny(t)
	var asked []string
	host := fake(func(r *http.Request) *http.Response {
		asked = append(asked, r.URL.String())
		if got := r.Header.Get("Authorization") + r.Header.Get("Cookie") + r.Header.Get("Referer"); got != "" {
			t.Errorf("sent %q with the request", got)
		}
		switch r.URL.Path {
		case "/ok.png":
			return answer(200, img)
		case "/page.png":
			return answer(200, []byte("<html>hello</html>"), "Content-Type", "image/png")
		case "/big.png":
			return answer(200, append(append([]byte{}, img...), make([]byte, maxAvatar)...))
		case "/away.png":
			return answer(302, nil, "Location", "https://example.com/ok.png")
		}
		return answer(404, nil)
	})

	got, err := Avatar(context.Background(), host, "https://i.imgur.com/ok.png")
	if err != nil || got != "data:image/png;base64,"+base64.StdEncoding.EncodeToString(img) {
		t.Fatalf("got %.40q, %v", got, err)
	}
	for _, path := range []string{"/page.png", "/big.png", "/away.png", "/none.png"} {
		if got, err := Avatar(context.Background(), host, "https://i.imgur.com"+path); err == nil {
			t.Errorf("%s was accepted: %.40q", path, got)
		}
	}
	for _, a := range asked {
		if strings.Contains(a, "example.com") {
			t.Error("followed a redirect to a host that is not allowed")
		}
	}

	asked = nil
	for _, link := range []string{"", "http://i.imgur.com/ok.png", "https://example.com/ok.png", "https://i.imgur.com:8443/ok.png", "https://a@i.imgur.com/ok.png", "https://i.imgur.com.example.com/ok.png", "file:///C:/secret.png"} {
		if _, err := Avatar(context.Background(), host, link); err == nil {
			t.Errorf("%q was accepted", link)
		}
	}
	if len(asked) != 0 {
		t.Errorf("asked for %v", asked)
	}
}

func TestPNG(t *testing.T) {
	img := tiny(t)
	got, err := PNG("data:image/png;base64," + base64.StdEncoding.EncodeToString(img))
	if err != nil || !bytes.Equal(got, img) {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "data:image/png;base64,", "data:image/png;base64,!!!", "data:text/html;base64,aGk=",
		"data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("MZ not a picture"))} {
		if _, err := PNG(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestFileName(t *testing.T) {
	for in, want := range map[string]string{
		"cherry-sam-high-scores.png": "cherry-sam-high-scores.png",
		`..\..\evil.exe`:             "evil.exe.png",
		"a/b:c.PNG":                  "a-b-c.PNG",
		"":                           "cherry-ladder.png",
		".png":                       "cherry-ladder.png",
	} {
		if got := FileName(in); got != want {
			t.Errorf("FileName(%q) = %q, want %q", in, got, want)
		}
	}
}
