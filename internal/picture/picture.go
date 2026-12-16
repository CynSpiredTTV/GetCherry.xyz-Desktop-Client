// Package picture handles the two things the ladder's share image needs from outside the window:
// fetching your avatar, which the window is not allowed to load itself, and checking an image before
// it is written to disk.
package picture

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Hosts are where an avatar may come from: the website's own list (shared/profile.js).
var Hosts = []string{
	"avatars.steamstatic.com", "avatars.akamai.steamstatic.com", "avatars.fastly.steamstatic.com", "avatars.cloudflare.steamstatic.com",
	"cdn.discordapp.com", "media.discordapp.net", "i.imgur.com", "pbs.twimg.com",
	"yt3.googleusercontent.com", "lh3.googleusercontent.com", "static-cdn.jtvnw.net",
	"avatars.githubusercontent.com", "secure.gravatar.com", "i.redd.it", "styles.redditmedia.com",
}

const (
	maxAvatar = 4 << 20
	maxImage  = 25 << 20
)

func allowed(u *url.URL) bool {
	return u.Scheme == "https" && u.User == nil && u.Port() == "" && slices.Contains(Hosts, strings.ToLower(u.Hostname()))
}

// Avatar fetches a profile picture and returns it as a data: link. Only https links to the hosts above
// are fetched, redirects included. Nothing about you is sent with the request. transport is nil except in tests.
func Avatar(ctx context.Context, transport http.RoundTripper, link string) (string, error) {
	u, err := url.Parse(link)
	if err != nil || !allowed(u) {
		return "", errors.New("not an avatar link the website allows")
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 3 || !allowed(r.URL) {
				return errors.New("redirected somewhere that is not allowed")
			}
			r.Header.Del("Referer")
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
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
		return "", fmt.Errorf("the host answered %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxAvatar+1))
	if err != nil {
		return "", err
	}
	if len(body) > maxAvatar {
		return "", errors.New("the picture is too large")
	}
	// judged by its bytes, not by what the host calls it
	kind := http.DetectContentType(body)
	if !slices.Contains([]string{"image/png", "image/jpeg", "image/gif", "image/webp"}, kind) {
		return "", errors.New("that is not a picture")
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(body), nil
}

// PNG turns the window's data: link back into bytes, refusing anything that is not a PNG.
func PNG(link string) ([]byte, error) {
	data, ok := strings.CutPrefix(link, "data:image/png;base64,")
	if !ok || len(data) > base64.StdEncoding.EncodedLen(maxImage) {
		return nil, errors.New("not a PNG image")
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, errors.New("not a PNG image")
	}
	if _, err := png.DecodeConfig(bytes.NewReader(raw)); err != nil {
		return nil, errors.New("not a PNG image")
	}
	return raw, nil
}

// FileName makes a suggested name safe to hand to the save dialog.
func FileName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, name)
	name = strings.Trim(name, " .-")
	if name == "" || strings.EqualFold(name, "png") {
		name = "cherry-ladder"
	}
	if !strings.EqualFold(filepath.Ext(name), ".png") {
		name += ".png"
	}
	return name
}
