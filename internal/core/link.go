package core

import (
	"context"
	"strings"
	"time"

	"cherry-desktop/internal/api"
)

// Scopes the desktop client uses: all of them, because it does everything.
var scopes = []string{"app", "read", "write", "notes", "account"}

// linking is a sign-in waiting to be approved in the browser.
type linking struct {
	code   string
	url    string
	cancel context.CancelFunc
}

// StartLink asks for a code. The address to approve it at is returned; the code shows in the window.
func (c *Core) StartLink() (url string, problem string) {
	c.mu.Lock()
	c.cancelLink()
	c.linkError = ""
	server := c.cfg.Server
	client := api.New(server, "", c.o.Version)
	client.Logf = c.o.Log.Info
	c.mu.Unlock()

	// a plain name: the PC's name is never sent
	l, err := client.LinkStart(c.ctx, "Cherry desktop", scopes)
	if err != nil {
		e := api.AsError(err)
		c.emit()
		if e.Kind == api.KindOffline || e.Kind == api.KindNotFound {
			return "", "Can't reach Cherry. Check your internet connection and the server address."
		}
		return "", e.Message
	}
	// only ever open a page of the configured server
	approve := l.VerificationURI
	if !strings.HasPrefix(approve, server+"/") {
		approve = server + "/link?code=" + strings.Map(safeCode, l.UserCode)
	}

	c.mu.Lock()
	if server != c.cfg.Server || c.stopped {
		c.mu.Unlock()
		return "", "The server changed. Try again."
	}
	c.cancelLink()
	ctx, cancel := context.WithCancel(c.ctx)
	c.link = &linking{code: l.UserCode, url: approve, cancel: cancel}
	c.mu.Unlock()
	c.emit()

	interval := time.Duration(max(l.Interval, 1)) * time.Second
	if c.o.LinkInterval > 0 {
		interval = c.o.LinkInterval
	}
	c.wg.Add(1)
	go c.poll(ctx, client, l.DeviceCode, interval)
	return approve, ""
}

func safeCode(r rune) rune {
	if r == '-' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return r
	}
	return -1
}

func (c *Core) poll(ctx context.Context, client *api.Client, deviceCode string, interval time.Duration) {
	defer c.wg.Done()
	finish := func(message string) {
		c.mu.Lock()
		if ctx.Err() == nil {
			c.cancelLink()
			c.linkError = message
		}
		c.mu.Unlock()
		c.emit()
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
		key, err := client.LinkPoll(ctx, deviceCode)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			switch e := api.AsError(err); e.Kind {
			case api.KindRate:
				interval += 5 * time.Second
				continue
			case api.KindDenied:
				finish("The sign-in was turned down on the website.")
			case api.KindExpired:
				finish("That code ran out. Get a new one.")
			case api.KindOffline:
				continue
			default:
				finish(e.Message)
			}
			return
		}
		if key == "" {
			continue
		}
		finish(c.connect(key))
		return
	}
}

// cancelLink needs c.mu held.
func (c *Core) cancelLink() {
	if c.link != nil {
		c.link.cancel()
		c.link = nil
	}
}

// CancelLink gives up a sign-in that is waiting.
func (c *Core) CancelLink() string {
	c.mu.Lock()
	c.cancelLink()
	c.linkError = ""
	c.mu.Unlock()
	c.emit()
	return ""
}

// ApproveURL is the page that approves the waiting sign-in, or "".
func (c *Core) ApproveURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.link == nil {
		return ""
	}
	return c.link.url
}
