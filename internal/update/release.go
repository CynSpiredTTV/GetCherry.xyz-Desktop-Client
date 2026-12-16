// The release side of the updater: where a version's files live, how to fetch them, and how to prove they came from us.
// Everything is addressed from the version number, so no extra file on GitHub can redirect a download somewhere else.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// Base is the project on GitHub. Fixed here, so nothing a server says can move it.
	Base = "https://github.com/CynSpiredTTV/GetCherry.xyz-Desktop-Client"

	// Zip is the release download: the app and its updater helper, zipped.
	Zip = "CherryDesktop-windows-amd64.zip"
	// App is the program to put in place.
	App = "CherryDesktop.exe"
	// Helper is the small program that swaps the files. It travels inside Zip so it can replace itself too.
	Helper = "CherryUpdater.exe"
)

// Signer is the public half of the release key, base64. The release build sets it:
//
//	-ldflags "-X cherry-desktop/internal/update.Signer=<base64>"
//
// Empty means no release can be installed: the app then only offers the downloads page.
var Signer = ""

// maxDownload caps what one update may pull. The app is around 13 MB.
const maxDownload = 300 << 20

// fetch follows GitHub's redirect to its object store, and only to https.
var fetch = &http.Client{
	Timeout: 5 * time.Minute,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		if req.URL.Scheme != "https" && req.URL.Hostname() != "127.0.0.1" {
			return fmt.Errorf("redirect to %s", req.URL.Scheme)
		}
		return nil
	},
}

// baseURL is Base, as a variable so tests can point at their own server.
var baseURL = Base

// SetBase points releases at another address for a test copy. The real app never calls it.
func SetBase(u string) { baseURL = strings.TrimRight(u, "/") }

// Asset is the address of one file of a release.
func Asset(version, name string) string {
	return baseURL + "/releases/download/v" + url.PathEscape(version) + "/" + url.PathEscape(name)
}

// Download fetches a release into dir and proves it is ours before it is used. It returns the zip's path.
// The signature is over the zip's SHA-256 digest, and that digest is also read from the release, so a download
// cut short or swapped in transit is caught here rather than on the next start.
func Download(ctx context.Context, version, dir string) (string, error) {
	pub, err := publicKey()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	zipPath := filepath.Join(dir, Zip)
	sum, err := save(ctx, Asset(version, Zip), zipPath)
	if err != nil {
		return "", err
	}
	want, err := small(ctx, Asset(version, Zip+".sha256"))
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(strings.TrimSpace(want), sum) {
		return "", errors.New("the download does not match its checksum")
	}
	sigText, err := small(ctx, Asset(version, Zip+".sig"))
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sigText))
	if err != nil {
		return "", errors.New("the signature could not be read")
	}
	digest, err := hex.DecodeString(sum)
	if err != nil {
		return "", err
	}
	if !ed25519.Verify(pub, digest, raw) {
		return "", errors.New("the download is not signed by Cherry")
	}
	return zipPath, nil
}

// Ready says whether this build can install releases: it needs the public key the release was signed with.
func Ready() bool {
	_, err := publicKey()
	return err == nil
}

// publicKey reads Signer.
func publicKey() (ed25519.PublicKey, error) {
	if Signer == "" {
		return nil, errors.New("this build has no release key, so it cannot install updates")
	}
	raw, err := base64.StdEncoding.DecodeString(Signer)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("the release key in this build is not valid")
	}
	return ed25519.PublicKey(raw), nil
}

// save streams one file to disk, hashing as it goes, and returns the hex digest.
func save(ctx context.Context, from, to string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "CherryDesktop")
	res, err := fetch.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("answer %d from %s", res.StatusCode, from)
	}
	f, err := os.OpenFile(to+".part", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, maxDownload+1))
	closeErr := f.Close()
	if copyErr == nil && res.ContentLength > maxDownload {
		copyErr = errors.New("the download is too large")
	}
	if copyErr != nil {
		os.Remove(to + ".part")
		return "", copyErr
	}
	if closeErr != nil {
		os.Remove(to + ".part")
		return "", closeErr
	}
	if err := os.Rename(to+".part", to); err != nil {
		os.Remove(to + ".part")
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// small reads one of the small text files that sit beside the download.
func small(ctx context.Context, from string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "CherryDesktop")
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("answer %d from %s", res.StatusCode, from)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 512))
	if err != nil {
		return "", err
	}
	return string(body), nil
}
