package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// release serves the three files of a fake release and lets a test break any of them.
type release struct {
	zip  []byte
	sum  string
	sig  string
	code int
	srv  *httptest.Server
}

func newRelease(t *testing.T) (*release, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	r := &release{zip: []byte("the update zip"), code: http.StatusOK}
	d := sha256.Sum256(r.zip)
	r.sum = hex.EncodeToString(d[:])
	r.sig = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, d[:]))
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.code != http.StatusOK {
			w.WriteHeader(r.code)
			return
		}
		switch {
		case strings.HasSuffix(req.URL.Path, "/"+Zip):
			w.Write(r.zip)
		case strings.HasSuffix(req.URL.Path, "/"+Zip+".sha256"):
			w.Write([]byte(r.sum + "\n"))
		case strings.HasSuffix(req.URL.Path, "/"+Zip+".sig"):
			w.Write([]byte(r.sig + "\n"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	oldBase, oldSigner := baseURL, Signer
	baseURL = r.srv.URL
	Signer = base64.StdEncoding.EncodeToString(pub)
	t.Cleanup(func() {
		baseURL, Signer = oldBase, oldSigner
		r.srv.Close()
	})
	return r, priv
}

func TestDownloadAcceptsSignedRelease(t *testing.T) {
	r, _ := newRelease(t)
	dir := t.TempDir()
	path, err := Download(context.Background(), "1.0.0", dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != Zip {
		t.Fatal(path)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(r.zip) {
		t.Fatal("wrong bytes")
	}
}

func TestDownloadRejectsBadReleases(t *testing.T) {
	for _, change := range []string{"bytes", "sum", "sig", "missing", "no key"} {
		t.Run(change, func(t *testing.T) {
			r, _ := newRelease(t)
			switch change {
			case "bytes":
				r.zip = []byte("tampered after signing")
			case "sum":
				r.sum = strings.Repeat("0", 64)
			case "sig":
				r.sig = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
			case "missing":
				r.srv.Config.Handler = http.NotFoundHandler()
			case "no key":
				Signer = ""
			}
			if _, err := Download(context.Background(), "1.0.0", t.TempDir()); err == nil {
				t.Fatal("should have been refused")
			}
		})
	}
}

func TestAssetStaysOnFixedHost(t *testing.T) {
	// the host is fixed, and a slashed name cannot escape the release's own folder: it is one escaped segment
	prefix := Base + "/releases/download/v1.0.0/"
	got := Asset("1.0.0", "a/../b")
	if !strings.HasPrefix(got, prefix) {
		t.Fatal(got)
	}
	if strings.Contains(strings.TrimPrefix(got, prefix), "/") {
		t.Fatalf("the name escaped its folder: %s", got)
	}
}
