// Package update asks whether a newer version has been published, by reading one small text file. It only looks:
// nothing is downloaded or installed, and nothing about the player or the PC is sent.
package update

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	// File holds the newest version number and nothing else.
	File = "https://raw.githubusercontent.com/CynSpiredTTV/GetCherry.xyz-Desktop-Client/refs/heads/main/version.txt"
	// Page is where a newer version is downloaded. It is fixed here, so the file cannot send anyone elsewhere.
	Page = "https://github.com/CynSpiredTTV/GetCherry.xyz-Desktop-Client/releases"
)

var versionLine = regexp.MustCompile(`^\d{1,4}\.\d{1,4}(\.\d{1,4})?$`)

var client = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Latest reads the version number in the file at url. Anything that is not just a version number is an error.
func Latest(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
		return "", fmt.Errorf("answer %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 64))
	if err != nil {
		return "", err
	}
	// Notepad may add a byte order mark, and "v0.2.0" is an easy way to write it
	v := strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(string(body), "\ufeff")), "v")
	if !versionLine.MatchString(v) {
		return "", fmt.Errorf("not a version number: %q", v)
	}
	return v, nil
}
