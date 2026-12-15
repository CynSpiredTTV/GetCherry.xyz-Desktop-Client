// Package api is the client for Cherry's app API (app-api.js on the site, /api/app/v1).
package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Kind says what the app should do about a failed request.
type Kind int

const (
	KindOffline         Kind = iota // no usable answer: try again later
	KindBug                         // the app built a bad request
	KindKey                         // the key is not accepted
	KindBanned                      // the account is suspended
	KindNotFound                    // wrong address, or something that is already gone
	KindBusy                        // two runs raced for one slot
	KindBench                       // the user's difficulty is unavailable
	KindNotViscose                  // not a scenario of the benchmarks this server knows to ask for (before 0.2.0: not Viscose)
	KindUnknownScenario             // in no benchmark at all
	KindOtherBench                  // in a benchmark, but not the one being trained
	KindRefused                     // refused, and must not be resent by itself
	KindUpdate                      // the app is too old
	KindRate                        // too many requests
	KindScope                       // the key lacks a permission
	KindConflict                    // the thing changed, or its place is taken
	KindDenied                      // a sign-in was turned down
	KindExpired                     // a sign-in code ran out
	KindResync                      // too much changed: load everything again
)

// Error is a failed request.
type Error struct {
	Kind       Kind
	Status     int
	Code       string
	Message    string // the server's sentence, written for the user
	RetryAfter time.Duration
	MinVersion string
	Bench      string
}

func (e *Error) Error() string { return fmt.Sprintf("status %d %s: %s", e.Status, e.Code, e.Message) }

// AsError unwraps a failed request.
func AsError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return &Error{Kind: KindOffline, Message: "Can't reach Cherry."}
}

// RunBody is the exact body of POST /run. Task and Stats are left out when there are none.
type RunBody struct {
	Scenario string  `json:"scenario"`
	Score    float64 `json:"score"`
	PlayedAt string  `json:"played_at"`
	ExtID    string  `json:"ext_id"`
	Day      string  `json:"day"`
	Task     string  `json:"task,omitempty"`
	// Bench is the benchmark the run was played on. It is left out for runs queued by 0.1.x, which went to the active one.
	Bench string             `json:"bench,omitempty"`
	Stats map[string]float64 `json:"stats,omitempty"`
}

// RunResult is what POST /run answers.
type RunResult struct {
	OK       bool    `json:"ok"`
	Dup      bool    `json:"dup"`
	Block    string  `json:"block"`
	Scenario string  `json:"scenario"`
	Score    float64 `json:"score"`
	Label    string  `json:"label"`
	Practice bool    `json:"practice"`
	Done     int     `json:"done"`
	Total    int     `json:"total"`
}

// Day is one day's view of the plan in /state.
type Day struct {
	Date  string `json:"date"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
	Name  string `json:"name"` // what to call the day: show this, never the kind
	Plan  string `json:"plan"`
}

// Sent is a run the app already sent.
type Sent struct {
	ExtID    string  `json:"ext_id"`
	Block    string  `json:"block"`
	RunNo    int     `json:"run_no"`
	Score    float64 `json:"score"`
	Scenario string  `json:"scenario"`
}

// State is what GET /state answers.
type State struct {
	User struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	} `json:"user"`
	Bench struct {
		Key     string   `json:"key"`
		Label   string   `json:"label"`
		Title   string   `json:"title"`
		Family  string   `json:"family"`
		Plan    string   `json:"plan"`
		Benches []string `json:"benches"` // the player's own list
	} `json:"bench"`
	Scenarios []string `json:"scenarios"`
	Days      struct {
		Real    string `json:"real"`
		Active  string `json:"active"`
		Late    bool   `json:"late"`
		Options []Day  `json:"options"`
	} `json:"days"`
	Sent       []Sent `json:"sent"`
	MinVersion string `json:"min_version"`
}

// Meta is who the key belongs to and what it may do.
type Meta struct {
	Build string `json:"build"`
	User  struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	} `json:"user"`
	Key struct {
		ID     int64    `json:"id"`
		Scopes []string `json:"scopes"`
	} `json:"key"`
	Rev    int64          `json:"rev"`
	Bench  string         `json:"bench"`
	Limits map[string]any `json:"limits"`
	Import *ImportLimits  `json:"import"` // nil on a server that can't import
}

// Link is a sign-in waiting to be approved in the browser.
type Link struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri_complete"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// Response is the answer to a successful request.
type Response struct {
	Status      int
	Body        []byte
	ETag        string
	Rev         int64
	NotModified bool
}

// Client talks to one server, with or without a key.
type Client struct {
	server  string
	key     string
	version string
	// all makes every request ask for every benchmark. It is turned off for a site that does not know about them.
	all atomic.Bool
	// Logf records method, path, status, code and duration. It is never given the key.
	Logf func(format string, args ...any)
}

// a redirect is never followed: the key goes to the configured server and nowhere else
func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

var (
	shared    = &http.Client{Timeout: 20 * time.Second, CheckRedirect: noRedirect}
	streaming = &http.Client{CheckRedirect: noRedirect} // the live stream stays open
)

// New makes a client for a server address such as https://getcherry.xyz. key is "" only for signing in.
func New(server, key, version string) *Client {
	c := &Client{server: server, key: key, version: version, Logf: func(string, ...any) {}}
	c.all.Store(true)
	return c
}

// AskForAll says whether requests ask for every benchmark (X-Cherry-Benches: all).
func (c *Client) AskForAll(on bool) { c.all.Store(on) }

// AsksForAll reports it.
func (c *Client) AsksForAll() bool { return c.all.Load() }

func (c *Client) request(ctx context.Context, method, path string, query url.Values, body any, headers map[string]string) (*http.Request, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, &Error{Kind: KindBug, Message: err.Error()}
		}
		rd = bytes.NewReader(b)
	}
	u := c.server + "/api/app/v1" + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, &Error{Kind: KindOffline, Message: "The server address is not valid."}
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	req.Header.Set("X-Cherry-App", c.version)
	req.Header.Set("User-Agent", "CherryDesktop/"+c.version+" (Windows)")
	if c.all.Load() {
		req.Header.Set("X-Cherry-Benches", "all") // on every request, the live stream included
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	return req, nil
}

// Do makes one request. 200, 201 and 304 are success; everything else is an *Error.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any, headers map[string]string) (*Response, error) {
	req, err := c.request(ctx, method, path, query, body, headers)
	if err != nil {
		return nil, err
	}
	started := time.Now()
	res, err := shared.Do(req)
	if err != nil {
		c.Logf("%s %s failed after %v: %v", method, path, time.Since(started).Round(time.Millisecond), err)
		return nil, &Error{Kind: KindOffline, Message: "Can't reach Cherry."}
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	took := time.Since(started).Round(time.Millisecond)
	if err != nil {
		return nil, &Error{Kind: KindOffline, Status: res.StatusCode, Message: "Can't reach Cherry."}
	}
	out := &Response{Status: res.StatusCode, Body: data, ETag: res.Header.Get("ETag")}
	out.Rev, _ = strconv.ParseInt(res.Header.Get("X-Cherry-Rev"), 10, 64)
	switch res.StatusCode {
	case http.StatusOK, http.StatusCreated:
		if !json.Valid(data) {
			c.Logf("%s %s %d, answer is not JSON (%v)", method, path, res.StatusCode, took)
			return nil, &Error{Kind: KindOffline, Status: res.StatusCode, Message: "Cherry sent an answer the app can't read."}
		}
	case http.StatusNotModified:
		out.NotModified = true
	case http.StatusAccepted: // sign-in still waiting
	default:
		e := failure(res.StatusCode, res.Header, data)
		c.Logf("%s %s %d %s %v", method, path, e.Status, e.Code, took)
		return nil, e
	}
	c.Logf("%s %s %d %v", method, path, res.StatusCode, took)
	return out, nil
}

// failure maps one error answer to what the app does about it.
func failure(status int, h http.Header, data []byte) *Error {
	var b struct {
		Error      string  `json:"error"`
		Code       string  `json:"code"`
		RetryAfter float64 `json:"retry_after"`
		MinVersion string  `json:"min_version"`
		Bench      string  `json:"bench"`
	}
	_ = json.Unmarshal(data, &b) // some errors are not JSON; the status still says enough
	e := &Error{Status: status, Code: b.Code, Message: b.Error, MinVersion: b.MinVersion, Bench: b.Bench}
	if e.Message == "" {
		e.Message = fmt.Sprintf("Cherry answered with error %d.", status)
	}
	switch {
	case status == 401:
		e.Kind = KindKey
	case status == 403 && b.Code == "banned":
		e.Kind = KindBanned
	case status == 403 && b.Code == "browser":
		e.Kind = KindBug
	case status == 403 && b.Code == "scope":
		e.Kind = KindScope
	case status == 403 && b.Code == "denied":
		e.Kind = KindDenied
	case status == 404:
		e.Kind = KindNotFound
	case status == 409 && b.Code == "busy":
		e.Kind = KindBusy
	case status == 409 && b.Code == "bench":
		e.Kind = KindBench
	case status == 409 || status == 412:
		e.Kind = KindConflict
	case status == 410 && b.Code == "resync":
		e.Kind = KindResync
	case status == 410:
		e.Kind = KindExpired
	case status == 400 || status == 405 || status == 413 || status == 415:
		e.Kind = KindBug
	case status == 422 && b.Code == "not_viscose":
		e.Kind = KindNotViscose
	case status == 422 && b.Code == "unknown_scenario":
		e.Kind = KindUnknownScenario
	case status == 422 && b.Code == "other_bench":
		e.Kind = KindOtherBench
	case status == 422:
		e.Kind = KindRefused
	case status == 426:
		e.Kind = KindUpdate
	case status == 429:
		e.Kind = KindRate
		secs := b.RetryAfter
		if secs <= 0 {
			secs, _ = strconv.ParseFloat(h.Get("Retry-After"), 64)
		}
		if secs <= 0 {
			secs = 60
		}
		e.RetryAfter = time.Duration(secs * float64(time.Second))
	default:
		e.Kind = KindOffline
	}
	return e
}

// JSON makes a request and decodes the answer into out (which may be nil).
func (c *Client) JSON(ctx context.Context, method, path string, query url.Values, body, out any, headers map[string]string) (*Response, error) {
	res, err := c.Do(ctx, method, path, query, body, headers)
	if err != nil {
		return nil, err
	}
	if out != nil && !res.NotModified {
		if err := json.Unmarshal(res.Body, out); err != nil {
			return nil, &Error{Kind: KindOffline, Status: res.Status, Message: "Cherry sent an answer the app can't read."}
		}
	}
	return res, nil
}

func tzQuery(tz int) url.Values { return url.Values{"tz": {strconv.Itoa(tz)}} }

// State is GET /state. tz is minutes east of UTC.
func (c *Client) State(ctx context.Context, tz int) (*State, error) {
	var s State
	if _, err := c.JSON(ctx, http.MethodGet, "/state", tzQuery(tz), nil, &s, nil); err != nil {
		return nil, err
	}
	if s.User.Username == "" {
		return nil, &Error{Kind: KindOffline, Status: 200, Message: "Cherry sent an answer the app can't read."}
	}
	return &s, nil
}

// PostRun is POST /run.
func (c *Client) PostRun(ctx context.Context, b RunBody) (*RunResult, error) {
	var r RunResult
	if _, err := c.JSON(ctx, http.MethodPost, "/run", nil, b, &r, nil); err != nil {
		return nil, err
	}
	if !r.OK {
		return nil, &Error{Kind: KindOffline, Status: 200, Message: "Cherry sent an answer the app can't read."}
	}
	return &r, nil
}

// DeleteRun is DELETE /run: take back a run the app sent.
func (c *Client) DeleteRun(ctx context.Context, extID string, tz int) error {
	_, err := c.Do(ctx, http.MethodDelete, "/run", nil, map[string]any{"ext_id": extID, "tz": tz}, nil)
	return err
}

// NewDay is POST /newday.
func (c *Client) NewDay(ctx context.Context, tz int, bench string) error {
	body := map[string]any{"tz": tz}
	if bench != "" {
		body["bench"] = bench
	}
	_, err := c.Do(ctx, http.MethodPost, "/newday", nil, body, nil)
	return err
}

// Meta is GET /meta.
func (c *Client) Meta(ctx context.Context) (*Meta, error) {
	var m Meta
	if _, err := c.JSON(ctx, http.MethodGet, "/meta", nil, nil, &m, nil); err != nil {
		return nil, err
	}
	return &m, nil
}

// LinkStart asks for a code to approve in the browser.
func (c *Client) LinkStart(ctx context.Context, name string, scopes []string) (*Link, error) {
	var l Link
	if _, err := c.JSON(ctx, http.MethodPost, "/link/start", nil, map[string]any{"name": name, "scopes": scopes}, &l, nil); err != nil {
		return nil, err
	}
	if l.DeviceCode == "" || l.UserCode == "" {
		return nil, &Error{Kind: KindOffline, Message: "Cherry sent an answer the app can't read."}
	}
	return &l, nil
}

// LinkPoll returns the key once the sign-in is approved, or "" while it is still waiting.
func (c *Client) LinkPoll(ctx context.Context, deviceCode string) (string, error) {
	res, err := c.Do(ctx, http.MethodPost, "/link/poll", nil, map[string]any{"device_code": deviceCode}, nil)
	if err != nil {
		return "", err
	}
	if res.Status == http.StatusAccepted {
		return "", nil
	}
	var r struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(res.Body, &r); err != nil || r.Key == "" {
		return "", &Error{Kind: KindOffline, Message: "Cherry sent an answer the app can't read."}
	}
	return r.Key, nil
}

// Live reads the server-sent events until the stream ends or ctx is done.
func (c *Client) Live(ctx context.Context, on func(event string, data []byte)) error {
	req, err := c.request(ctx, http.MethodGet, "/live", nil, nil, map[string]string{"Accept": "text/event-stream"})
	if err != nil {
		return err
	}
	res, err := streaming.Do(req)
	if err != nil {
		return &Error{Kind: KindOffline, Message: "Can't reach Cherry."}
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return failure(res.StatusCode, res.Header, data)
	}
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		return &Error{Kind: KindOffline, Status: res.StatusCode, Message: "Cherry sent an answer the app can't read."}
	}
	// a stream that goes silent (a sleeping PC, a dropped network) is closed: the server beats every 25 seconds
	quiet := time.AfterFunc(70*time.Second, func() { res.Body.Close() })
	defer quiet.Stop()

	scan := bufio.NewScanner(res.Body)
	scan.Buffer(make([]byte, 64<<10), 1<<20)
	event := ""
	for scan.Scan() {
		quiet.Reset(70 * time.Second)
		line := scan.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			event = line[len("event: "):]
		case strings.HasPrefix(line, "data: "):
			on(event, []byte(line[len("data: "):]))
		case line == "":
			event = ""
		}
	}
	return &Error{Kind: KindOffline, Message: "The live connection closed."}
}

// ImportLimits is how much one import request may carry.
type ImportLimits struct {
	MaxItems  int    `json:"max_items"`
	BodyBytes int    `json:"body_bytes"`
	MinDate   string `json:"min_date"`
}

// ImportItem is one old run.
type ImportItem struct {
	ExtID    string             `json:"ext_id"`
	Scenario string             `json:"scenario"`
	Score    float64            `json:"score"`
	PlayedAt string             `json:"played_at"`
	Stats    map[string]float64 `json:"stats,omitempty"`
}

// ImportResult counts what a batch did.
type ImportResult struct {
	OK        bool `json:"ok"`
	Imported  int  `json:"imported"`
	Duplicate int  `json:"duplicate"`
	Skipped   int  `json:"skipped"`
	Results   []struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	} `json:"results"`
}

// Import is POST /runs/import. Sending a batch again changes nothing.
func (c *Client) Import(ctx context.Context, items []ImportItem, benches []string) (*ImportResult, error) {
	var r ImportResult
	body := map[string]any{"runs": items}
	if len(benches) > 0 {
		body["benches"] = benches // where to look the scenario names up
	}
	if _, err := c.JSON(ctx, http.MethodPost, "/runs/import", nil, body, &r, nil); err != nil {
		return nil, err
	}
	if !r.OK {
		return nil, &Error{Kind: KindOffline, Status: 200, Message: "Cherry sent an answer the app can't read."}
	}
	return &r, nil
}

// UndoImport is DELETE /runs/import: it removes every imported run and nothing else.
func (c *Client) UndoImport(ctx context.Context) (int, error) {
	var r struct {
		Removed int `json:"removed"`
	}
	if _, err := c.JSON(ctx, http.MethodDelete, "/runs/import", nil, nil, &r, nil); err != nil {
		return 0, err
	}
	return r.Removed, nil
}

// ---------- more than Viscose ----------

// PlanInfo is a plan a benchmark offers: Cherry's splits ("cherry") or a set plan such as VDIM.
type PlanInfo struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Note  string `json:"note"`
}

// BenchInfo is one entry of GET /benches, for the picker.
type BenchInfo struct {
	Key         string     `json:"key"`
	Label       string     `json:"label"`
	Title       string     `json:"title"`
	Family      string     `json:"family"`
	FamilyLabel string     `json:"family_label"`
	Listed      bool       `json:"listed"` // one of the player's own
	Plans       []PlanInfo `json:"plans"`  // empty when there are only Cherry's splits
	Plan        string     `json:"plan"`   // the one the player is on today
}

// BenchList is what GET /benches answers.
type BenchList struct {
	Bench   string      `json:"bench"`
	Benches []BenchInfo `json:"benches"`
	Rev     int64       `json:"rev"`
}

// Benches is GET /benches. A site from before 0.2.0 answers 404 (KindNotFound).
func (c *Client) Benches(ctx context.Context, tz int) (*BenchList, error) {
	var l BenchList
	if _, err := c.JSON(ctx, http.MethodGet, "/benches", tzQuery(tz), nil, &l, nil); err != nil {
		return nil, err
	}
	if l.Bench == "" || len(l.Benches) == 0 {
		return nil, &Error{Kind: KindOffline, Status: 200, Message: "Cherry sent an answer the app can't read."}
	}
	return &l, nil
}

// SetBench is POST /bench: the benchmark the player trains on, here and on the website. It joins their list.
func (c *Client) SetBench(ctx context.Context, key string) error {
	_, err := c.Do(ctx, http.MethodPost, "/bench", nil, map[string]any{"bench": key}, nil)
	return err
}

// SwapResult is what POST /plan/swap answers.
type SwapResult struct {
	OK      bool   `json:"ok"`
	Bench   string `json:"bench"`
	Date    string `json:"date"`
	Plan    string `json:"plan"`
	Matched int    `json:"matched"` // runs that now fill a slot of the new plan
	Kept    int    `json:"kept"`    // runs that stay on the day as extra
	Moved   int    `json:"moved"`
}

// SwapPlan is POST /plan/swap: the day, and the days after it, go on Cherry's splits or a set plan. No run is lost.
func (c *Client) SwapPlan(ctx context.Context, bench, date, to string) (*SwapResult, error) {
	var r SwapResult
	if _, err := c.JSON(ctx, http.MethodPost, "/plan/swap", nil, map[string]any{"bench": bench, "date": date, "to": to}, &r, nil); err != nil {
		return nil, err
	}
	if !r.OK {
		return nil, &Error{Kind: KindOffline, Status: 200, Message: "Cherry sent an answer the app can't read."}
	}
	return &r, nil
}

// Plans is GET /benchmarks/:key/plans: the set plans in full, and the practice scenarios only they use. The answer
// is kept as the server sends it.
func (c *Client) Plans(ctx context.Context, key string) (json.RawMessage, error) {
	res, err := c.Do(ctx, http.MethodGet, "/benchmarks/"+url.PathEscape(key)+"/plans", nil, nil, nil)
	if err != nil {
		return nil, err
	}
	return json.RawMessage(res.Body), nil
}
