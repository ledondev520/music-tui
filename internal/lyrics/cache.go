package lyrics

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

const (
	// cacheTTL is how long a cached lyrics result is considered fresh.
	cacheTTL = 30 * 24 * time.Hour
)

// cacheEntry is the on-disk JSON representation of a cached lyrics result.
type cacheEntry struct {
	// FetchedAt is when the result was stored (Unix seconds).
	FetchedAt int64 `json:"fetched_at"`
	// Lines holds the serialised lyrics.  nil means "no lyrics available"
	// (we cache the negative result to avoid hammering the API).
	Lines []cachedLine `json:"lines"`
}

// cachedLine is a JSON-serialisable version of Line.
type cachedLine struct {
	TimeMS int64  `json:"t"` // milliseconds
	Text   string `json:"s"`
}

// CachedProvider wraps another Provider and caches results to cacheDir.
// A nil result (no lyrics) is also cached so the API is not queried again
// for the same track within the TTL window.
type CachedProvider struct {
	inner    Provider
	cacheDir string
}

// NewCachedProvider wraps inner, storing cache files under cacheDir.
// Call store.LyricsCacheDir() to get the standard cache directory.
func NewCachedProvider(inner Provider, cacheDir string) *CachedProvider {
	return &CachedProvider{inner: inner, cacheDir: cacheDir}
}

// Fetch implements Provider.
func (c *CachedProvider) Fetch(ctx context.Context, track library.Track) ([]Line, error) {
	key := cacheKey(track)
	path := filepath.Join(c.cacheDir, key+".json")

	// Try to load from cache.
	if lines, ok := c.load(path); ok {
		return lines, nil
	}

	// Cache miss — fetch from the wrapped provider.
	lines, err := c.inner.Fetch(ctx, track)
	if err != nil {
		// Don't cache errors; let the caller retry next time.
		return nil, err
	}

	// Persist the result (including nil → "no lyrics").
	c.save(path, lines)
	return lines, nil
}

// load reads and validates a cache entry.
// Returns (lines, true) on a valid, non-expired hit.
// Returns (nil, false) on miss, expiry, or any read/parse error.
func (c *CachedProvider) load(path string) ([]Line, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false // file missing or unreadable
	}

	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, false // corrupted cache
	}

	age := time.Since(time.Unix(entry.FetchedAt, 0))
	if age > cacheTTL {
		_ = os.Remove(path) // proactively evict stale entry
		return nil, false
	}

	// Reconstruct Lines.  entry.Lines == nil means "no lyrics" was cached.
	if entry.Lines == nil {
		return nil, true // valid negative cache
	}
	out := make([]Line, len(entry.Lines))
	for i, cl := range entry.Lines {
		out[i] = Line{
			Time: time.Duration(cl.TimeMS) * time.Millisecond,
			Text: cl.Text,
		}
	}
	return out, true
}

// save writes a cache entry to path, creating parent directories as needed.
// Errors are silently ignored — cache write failures are non-fatal.
func (c *CachedProvider) save(path string, lines []Line) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}

	entry := cacheEntry{FetchedAt: time.Now().Unix()}
	if lines != nil {
		entry.Lines = make([]cachedLine, len(lines))
		for i, l := range lines {
			entry.Lines[i] = cachedLine{
				TimeMS: l.Time.Milliseconds(),
				Text:   l.Text,
			}
		}
	}
	// entry.Lines stays nil when lines == nil (negative cache).

	data, err := json.Marshal(entry)
	if err != nil {
		return
	}
	// Write to a unique temp file in the same directory, then rename for
	// atomicity so concurrent saves for the same key cannot corrupt each other.
	f, err := os.CreateTemp(filepath.Dir(path), ".cache-*.tmp")
	if err != nil {
		return
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = os.Remove(tmp)
		return
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return
	}
	_ = os.Chmod(tmp, 0o644)
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
	}
}

// CountCache returns how many cached *.json lyrics entries exist under the
// cache directory without deleting anything.  Stray temporary files are not
// counted.  A missing cache directory is treated as empty (0, nil).
func (c *CachedProvider) CountCache() (int, error) {
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("count lyrics cache: %w", err)
	}
	count := 0
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			count++
		}
	}
	return count, nil
}

// ClearCache removes every cached lyrics entry under the cache directory and
// returns how many *.json entries were deleted.  Stray temporary files left by
// interrupted writes are removed as well but not counted.  A missing cache
// directory is treated as empty (0, nil).
func (c *CachedProvider) ClearCache() (int, error) {
	entries, err := os.ReadDir(c.cacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, fmt.Errorf("clear lyrics cache: %w", err)
	}
	cleared := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		path := filepath.Join(c.cacheDir, name)
		switch {
		case strings.HasSuffix(name, ".json"):
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return cleared, fmt.Errorf("clear lyrics cache: %w", err)
			}
			cleared++
		case strings.HasPrefix(name, ".cache-") && strings.HasSuffix(name, ".tmp"):
			_ = os.Remove(path)
		}
	}
	return cleared, nil
}

// cacheKey derives a stable filename from track metadata.
//
// The key is scoped by ProviderID so that tracks from different providers
// (e.g. "netease:12345" and "local:12345") never share a cache entry even
// when their numeric IDs happen to collide.
//
// Key derivation:
//   - If track.ID is set:      sha256("<providerID>:<trackID>")
//   - Otherwise (legacy/unknown): sha256("<providerID>:<title>\x00<artist>")
func cacheKey(track library.Track) string {
	providerID := track.ProviderID
	if providerID == "" {
		providerID = "local"
	}
	s := track.ID
	if s == "" {
		s = track.DisplayTitle() + "\x00" + track.DisplayArtist()
	}
	h := sha256.Sum256([]byte(providerID + ":" + s))
	return fmt.Sprintf("%x", h[:16]) // 32-char hex, collision-resistant
}
