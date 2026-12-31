package lyrics

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

// ── CachedProvider tests ──────────────────────────────────────────────────────

type stubProvider struct {
	lines []Line
	err   error
	calls int
}

func (s *stubProvider) Fetch(_ context.Context, _ library.Track) ([]Line, error) {
	s.calls++
	return s.lines, s.err
}

func TestCachedProvider_HitsOnSecondCall(t *testing.T) {
	dir := t.TempDir()
	stub := &stubProvider{lines: []Line{{Time: 1 * time.Second, Text: "hello"}}}
	cp := NewCachedProvider(stub, dir)

	track := library.Track{ID: "abc123", Path: "/music/song.mp3"}

	// First call — cache miss, hits stub.
	lines1, err := cp.Fetch(context.Background(), track)
	if err != nil {
		t.Fatalf("first fetch error: %v", err)
	}
	if len(lines1) != 1 || lines1[0].Text != "hello" {
		t.Fatalf("unexpected lines: %v", lines1)
	}
	if stub.calls != 1 {
		t.Errorf("expected 1 stub call, got %d", stub.calls)
	}

	// Second call — should hit cache, not stub.
	lines2, err := cp.Fetch(context.Background(), track)
	if err != nil {
		t.Fatalf("second fetch error: %v", err)
	}
	if len(lines2) != 1 || lines2[0].Text != "hello" {
		t.Fatalf("cache returned wrong lines: %v", lines2)
	}
	if stub.calls != 1 {
		t.Errorf("stub called %d times (should still be 1)", stub.calls)
	}
}

func TestCachedProvider_CachesNegativeResult(t *testing.T) {
	dir := t.TempDir()
	stub := &stubProvider{lines: nil}
	cp := NewCachedProvider(stub, dir)

	track := library.Track{ID: "nolyrics", Path: "/music/song.mp3"}

	_, _ = cp.Fetch(context.Background(), track) // first call writes nil to cache
	_, _ = cp.Fetch(context.Background(), track) // second call should use cache

	if stub.calls != 1 {
		t.Errorf("stub should be called once even for nil result, got %d", stub.calls)
	}
}

func TestCachedProvider_DoesNotCacheErrors(t *testing.T) {
	dir := t.TempDir()
	stub := &stubProvider{err: errors.New("network error")}
	cp := NewCachedProvider(stub, dir)

	track := library.Track{ID: "err", Path: "/music/song.mp3"}

	_, _ = cp.Fetch(context.Background(), track) // error — should not cache
	_, _ = cp.Fetch(context.Background(), track) // should hit stub again

	if stub.calls != 2 {
		t.Errorf("expected 2 stub calls (errors not cached), got %d", stub.calls)
	}
}

func TestCachedProvider_EvictsExpiredEntry(t *testing.T) {
	dir := t.TempDir()

	// Write an artificially old cache entry.
	track := library.Track{ID: "old", Path: "/music/song.mp3"}
	key := cacheKey(track)
	path := dir + "/" + key + ".json"
	oldEntry := `{"fetched_at":1,"lines":[{"t":1000,"s":"stale"}]}`
	if err := os.WriteFile(path, []byte(oldEntry), 0o644); err != nil {
		t.Fatal(err)
	}

	stub := &stubProvider{lines: []Line{{Time: 2 * time.Second, Text: "fresh"}}}
	cp := NewCachedProvider(stub, dir)

	lines, err := cp.Fetch(context.Background(), track)
	if err != nil {
		t.Fatalf("fetch error: %v", err)
	}
	if len(lines) == 0 || lines[0].Text != "fresh" {
		t.Errorf("expected fresh lines, got %v", lines)
	}
	if stub.calls != 1 {
		t.Errorf("expected stub call after expiry, got %d calls", stub.calls)
	}
}

// ── cacheKey tests ────────────────────────────────────────────────────────────

func TestCacheKey_UsesTrackID(t *testing.T) {
	t1 := library.Track{ID: "abc", Path: "/song.mp3"}
	t2 := library.Track{ID: "abc", Path: "/other.mp3"}
	if cacheKey(t1) != cacheKey(t2) {
		t.Error("same ID should produce same cache key regardless of path")
	}
}

func TestCacheKey_FallsBackToTitleArtist(t *testing.T) {
	t1 := library.Track{Title: "Hello", Artist: "Adele"}
	t2 := library.Track{Title: "Hello", Artist: "Adele"}
	t3 := library.Track{Title: "Hello", Artist: "Other"}
	if cacheKey(t1) != cacheKey(t2) {
		t.Error("same title+artist should produce same key")
	}
	if cacheKey(t1) == cacheKey(t3) {
		t.Error("different artist should produce different key")
	}
}

// ── ChainProvider tests ───────────────────────────────────────────────────────

func TestChainProvider_ReturnsFirstNonNil(t *testing.T) {
	p1 := &stubProvider{lines: nil}
	p2 := &stubProvider{lines: []Line{{Text: "found"}}}
	p3 := &stubProvider{lines: []Line{{Text: "should not reach"}}}

	chain := &ChainProvider{Providers: []Provider{p1, p2, p3}}
	lines, err := chain.Fetch(context.Background(), library.Track{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 1 || lines[0].Text != "found" {
		t.Errorf("expected p2 result, got %v", lines)
	}
	if p3.calls != 0 {
		t.Errorf("p3 should not be called, got %d calls", p3.calls)
	}
}

func TestChainProvider_SkipsErrors(t *testing.T) {
	p1 := &stubProvider{err: errors.New("fail")}
	p2 := &stubProvider{lines: []Line{{Text: "ok"}}}

	chain := &ChainProvider{Providers: []Provider{p1, p2}}
	lines, _ := chain.Fetch(context.Background(), library.Track{})
	if len(lines) == 0 || lines[0].Text != "ok" {
		t.Errorf("expected p2 result after p1 error, got %v", lines)
	}
}

func TestChainProvider_ReturnsNilWhenAllMiss(t *testing.T) {
	chain := &ChainProvider{Providers: []Provider{
		&stubProvider{lines: nil},
		&stubProvider{lines: nil},
	}}
	lines, err := chain.Fetch(context.Background(), library.Track{})
	if err != nil || lines != nil {
		t.Errorf("expected (nil, nil), got (%v, %v)", lines, err)
	}
}

func TestCachedProvider_ConcurrentSaveSameKey(t *testing.T) {
	dir := t.TempDir()
	c := NewCachedProvider(&stubProvider{}, dir)
	lines := []Line{{Time: 0, Text: "line one"}, {Time: time.Second, Text: "line two"}}
	path := filepath.Join(dir, cacheKey(library.Track{ID: "same"})+".json")

	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				c.save(path, lines)
			}
		}()
	}
	wg.Wait()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read cache: %v", err)
	}
	var entry cacheEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		t.Fatalf("cache file corrupted after concurrent saves: %v", err)
	}
	if len(entry.Lines) != 2 {
		t.Fatalf("cached lines = %d, want 2", len(entry.Lines))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".cache-") && strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("leftover temp file: %s", e.Name())
		}
	}
}

func TestCachedProvider_CountCache(t *testing.T) {
	dir := t.TempDir()
	cp := NewCachedProvider(nil, dir)
	if n, err := cp.CountCache(); err != nil || n != 0 {
		t.Fatalf("empty CountCache = (%d, %v), want (0, nil)", n, err)
	}
	for _, name := range []string{"a.json", "b.json", ".cache-123.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	n, err := cp.CountCache()
	if err != nil || n != 2 {
		t.Fatalf("CountCache = (%d, %v), want (2, nil)", n, err)
	}
	// CountCache must not delete anything: a following clear still finds both.
	if n, err := cp.ClearCache(); err != nil || n != 2 {
		t.Fatalf("ClearCache after CountCache = (%d, %v), want (2, nil)", n, err)
	}
}

func TestCachedProvider_ClearCache(t *testing.T) {
	dir := t.TempDir()
	cp := NewCachedProvider(nil, dir)
	// Empty directory.
	if n, err := cp.ClearCache(); err != nil || n != 0 {
		t.Fatalf("empty ClearCache = (%d, %v), want (0, nil)", n, err)
	}
	// Two cached entries and a stray temp file.
	for _, name := range []string{"a.json", "b.json", ".cache-123.tmp"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	n, err := cp.ClearCache()
	if err != nil || n != 2 {
		t.Fatalf("ClearCache = (%d, %v), want (2, nil)", n, err)
	}
	remaining, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].Name() != "sub.json" {
		t.Fatalf("remaining entries = %v, want only sub.json directory", remaining)
	}
	// Missing directory is treated as empty.
	missing := NewCachedProvider(nil, filepath.Join(dir, "nope"))
	if n, err := missing.CountCache(); err != nil || n != 0 {
		t.Fatalf("missing CountCache = (%d, %v), want (0, nil)", n, err)
	}
	if n, err := missing.ClearCache(); err != nil || n != 0 {
		t.Fatalf("missing ClearCache = (%d, %v), want (0, nil)", n, err)
	}
}
