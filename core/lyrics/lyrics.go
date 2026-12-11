// Package lyrics fetches track lyrics from a Provider, parses synced (LRC)
// text and caches results, including "not found", under the state dir.
package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dubeyKartikay/lazyspotify/core/logger"
	"github.com/dubeyKartikay/lazyspotify/core/state"
)

// UserAgent is sent to LRCLIB, which asks clients to identify themselves.
const UserAgent = "lazyspotify (https://github.com/dubeyKartikay/lazyspotify)"

const (
	defaultBaseURL = "https://lrclib.net"
	cacheVersion   = 1
	httpTimeout    = 8 * time.Second
)

// ErrNotFound means the provider has no lyrics for the track.
var ErrNotFound = errors.New("lyrics not found")

// Query identifies a track. URI is the cache key.
type Query struct {
	URI         string
	Title       string
	Artist      string
	Album       string
	DurationSec int
}

// Line is one lyric line. AtMs is the start time for synced lyrics and 0 for plain ones.
type Line struct {
	AtMs int    `json:"at"`
	Text string `json:"text"`
}

// Result is what a lookup produced. Found is false for a cached "no lyrics".
type Result struct {
	Found  bool   `json:"found"`
	Synced bool   `json:"synced"`
	Lines  []Line `json:"lines,omitempty"`
}

// Provider fetches lyrics for q. It returns ErrNotFound when there are none.
type Provider interface {
	Get(ctx context.Context, q Query) (Result, error)
}

// ByName returns the provider named in config. Unknown names fall back to LRCLIB.
func ByName(name string) Provider {
	if name != "" && name != "lrclib" {
		logger.Log.Warn().Str("provider", name).Msg("unknown lyrics provider; using lrclib")
	}
	return &LRCLIB{}
}

// LRCLIB is the lrclib.net client. The zero value works; BaseURL and Client
// are overridable for tests.
type LRCLIB struct {
	BaseURL string
	Client  *http.Client
}

func (l *LRCLIB) Get(ctx context.Context, q Query) (Result, error) {
	base := l.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	params := url.Values{}
	params.Set("track_name", q.Title)
	params.Set("artist_name", q.Artist)
	params.Set("album_name", q.Album)
	params.Set("duration", strconv.Itoa(q.DurationSec))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/get?"+params.Encode(), nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("User-Agent", UserAgent)
	client := l.Client
	if client == nil {
		client = &http.Client{Timeout: httpTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return Result{}, ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return Result{}, fmt.Errorf("lrclib: status %d", resp.StatusCode)
	}
	var body struct {
		Synced string `json:"syncedLyrics"`
		Plain  string `json:"plainLyrics"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Result{}, fmt.Errorf("lrclib: decode: %w", err)
	}
	if lines := ParseLRC(body.Synced); len(lines) > 0 {
		return Result{Found: true, Synced: true, Lines: lines}, nil
	}
	if strings.TrimSpace(body.Plain) == "" {
		return Result{}, ErrNotFound // instrumental or empty
	}
	var lines []Line
	for _, t := range strings.Split(strings.ReplaceAll(strings.TrimRight(body.Plain, "\r\n"), "\r", ""), "\n") {
		lines = append(lines, Line{Text: strings.TrimSpace(t)})
	}
	return Result{Found: true, Lines: lines}, nil
}

// ParseLRC reads synced lyrics. A line may carry several [mm:ss(.xx)] stamps;
// [offset:±ms] shifts every stamp (positive means lines show earlier). Lines
// without a stamp and metadata tags are ignored. The result is sorted by time.
func ParseLRC(src string) []Line {
	var lines []Line
	offset := 0
	for _, raw := range strings.Split(src, "\n") {
		raw = strings.TrimSpace(raw)
		var stamps []int
		for strings.HasPrefix(raw, "[") {
			end := strings.IndexByte(raw, ']')
			if end < 0 {
				break
			}
			tag := raw[1:end]
			if v, ok := strings.CutPrefix(tag, "offset:"); ok {
				offset, _ = strconv.Atoi(strings.TrimSpace(v))
			} else if ms, ok := parseStamp(tag); ok {
				stamps = append(stamps, ms)
			} else if len(stamps) == 0 {
				break // metadata tag such as [ar:...]
			}
			raw = raw[end+1:]
		}
		for _, ms := range stamps {
			lines = append(lines, Line{AtMs: ms, Text: strings.TrimSpace(raw)})
		}
	}
	for i := range lines {
		lines[i].AtMs = max(0, lines[i].AtMs-offset)
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].AtMs < lines[j].AtMs })
	return lines
}

// parseStamp reads "mm:ss", "mm:ss.xx" or "mm:ss.xxx".
func parseStamp(tag string) (int, bool) {
	mins, rest, ok := strings.Cut(tag, ":")
	if !ok {
		return 0, false
	}
	secs, frac, _ := strings.Cut(rest, ".")
	m, err1 := strconv.Atoi(mins)
	s, err2 := strconv.Atoi(secs)
	if err1 != nil || err2 != nil || m < 0 || s < 0 {
		return 0, false
	}
	ms := 0
	if frac != "" {
		if len(frac) > 3 {
			frac = frac[:3]
		}
		f, err := strconv.Atoi(frac)
		if err != nil {
			return 0, false
		}
		for i := len(frac); i < 3; i++ {
			f *= 10
		}
		ms = f
	}
	return (m*60+s)*1000 + ms, true
}

// Current returns the index of the last line at or before posMs, or -1.
func Current(lines []Line, posMs int) int {
	return sort.Search(len(lines), func(i int) bool { return lines[i].AtMs > posMs }) - 1
}

type cached struct {
	Version int    `json:"version"`
	Result  Result `json:"result"`
}

func cacheName(uri string) string {
	return "lyrics/" + strings.NewReplacer(":", "_", "/", "_", "\\", "_").Replace(uri) + ".json"
}

// Lookup returns the cached result for q.URI, or asks p and caches the answer.
// ErrNotFound is cached as Result{Found: false}; other errors are not cached.
func Lookup(ctx context.Context, p Provider, q Query) (Result, error) {
	name := cacheName(q.URI)
	if c, err := state.Load[cached](name); err != nil {
		logger.Log.Warn().Err(err).Msg("failed to read lyrics cache")
	} else if c.Version == cacheVersion {
		return c.Result, nil
	}
	res, err := p.Get(ctx, q)
	if errors.Is(err, ErrNotFound) {
		res, err = Result{}, nil
	}
	if err != nil {
		return Result{}, err
	}
	if err := state.Save(name, cached{Version: cacheVersion, Result: res}); err != nil {
		logger.Log.Warn().Err(err).Msg("failed to write lyrics cache")
	}
	return res, nil
}
