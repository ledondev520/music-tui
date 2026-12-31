package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// runLyricsOffset sets (or overwrites) the saved lyrics offset for the track
// at path, clamped to ±30000 ms like the TUI's [ / ] keys.
func runLyricsOffset(st *store.Store, path string, offsetMs int64, stdout, stderr io.Writer) int {
	if offsetMs > 30000 {
		offsetMs = 30000
	} else if offsetMs < -30000 {
		offsetMs = -30000
	}
	clean := filepath.Clean(strings.TrimSpace(path))
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset: %v\n", err)
		return 1
	}
	for i := range tracks {
		if filepath.Clean(tracks[i].Path) != clean {
			continue
		}
		if err := st.SetSetting(store.KeyLyricsOffsetPrefix+tracks[i].ID, strconv.FormatInt(offsetMs, 10)); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: lyrics offset: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Set lyrics offset for %s to %+.1fs\n", tracks[i].DisplayTitle(), float64(offsetMs)/1000)
		return 0
	}
	_, _ = fmt.Fprintf(stderr, "music-tui: no track with path: %s\n", path)
	return 1
}

// formatLyricsTimestamp renders a lyric timestamp as MM:SS.CC (centiseconds),
// the standard LRC tag precision.  Negative durations clamp to zero.

// formatLyricsTimestamp renders a lyric timestamp as MM:SS.CC (centiseconds),
// the standard LRC tag precision.  Negative durations clamp to zero.
func formatLyricsTimestamp(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	cs := int64(d/(10*time.Millisecond)) % 100
	secs := int64(d/time.Second) % 60
	mins := int64(d / time.Minute)
	return fmt.Sprintf("%02d:%02d.%02d", mins, secs, cs)
}

// lyricsExportJSON is the object printed by --lyrics-export-json.

// lyricsExportJSON is the object printed by --lyrics-export-json.
type lyricsExportJSON struct {
	ID     string             `json:"id"`
	Title  string             `json:"title"`
	Artist string             `json:"artist"`
	Path   string             `json:"path"`
	Synced bool               `json:"synced"`
	Lines  []lyricsExportLine `json:"lines"`
}

// lyricsExportLine is one lyric line in --lyrics-export-json.

// lyricsExportLine is one lyric line in --lyrics-export-json.
type lyricsExportLine struct {
	TimeMS int64  `json:"time_ms"`
	Text   string `json:"text"`
}

// loadLocalLyricsForCLI resolves a library track by path and loads its local
// lyrics (files next to the audio file, then embedded USLT) without touching
// the online cache or network.  ok is false when the track is unknown or the
// local lyrics file failed to parse (already reported on stderr).

// loadLocalLyricsForCLI resolves a library track by path and loads its local
// lyrics (files next to the audio file, then embedded USLT) without touching
// the online cache or network.  ok is false when the track is unknown or the
// local lyrics file failed to parse (already reported on stderr).
func loadLocalLyricsForCLI(st *store.Store, path string, stderr io.Writer) (library.Track, []lyrics.Line, bool) {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return library.Track{}, nil, false
	}
	lines, err := (lyrics.LocalLRCProvider{}).Fetch(context.Background(), t)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load lyrics: %v\n", err)
		return library.Track{}, nil, false
	}
	return t, lines, true
}

// lyricsAreSynced reports whether any lyric line carries a positive timestamp
// (the same rule the TUI uses to choose highlighted vs plain rendering).

// lyricsAreSynced reports whether any lyric line carries a positive timestamp
// (the same rule the TUI uses to choose highlighted vs plain rendering).
func lyricsAreSynced(lines []lyrics.Line) bool {
	for i := range lines {
		if lines[i].Time > 0 {
			return true
		}
	}
	return false
}

// runLyricsExport prints the local lyrics for the track at path as text
// ("[MM:SS.CC] text" per synced line, or plain lines) followed by "<N> lines",
// or as a single JSON object when asJSON is set.

// runLyricsExport prints the local lyrics for the track at path as text
// ("[MM:SS.CC] text" per synced line, or plain lines) followed by "<N> lines",
// or as a single JSON object when asJSON is set.
func runLyricsExport(st *store.Store, path string, asJSON bool, stdout, stderr io.Writer) int {
	t, lines, ok := loadLocalLyricsForCLI(st, path, stderr)
	if !ok {
		return 1
	}
	synced := lyricsAreSynced(lines)
	if asJSON {
		res := lyricsExportJSON{
			ID:     t.ID,
			Title:  t.DisplayTitle(),
			Artist: cliTrackArtist(&t),
			Path:   t.Path,
			Synced: synced,
			Lines:  make([]lyricsExportLine, 0, len(lines)),
		}
		for i := range lines {
			res.Lines = append(res.Lines, lyricsExportLine{TimeMS: lines[i].Time.Milliseconds(), Text: lines[i].Text})
		}
		data, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export lyrics: %v\n", err)
			return 1
		}
		_, _ = stdout.Write(append(data, '\n'))
		return 0
	}
	for i := range lines {
		if synced {
			_, _ = fmt.Fprintf(stdout, "[%s] %s\n", formatLyricsTimestamp(lines[i].Time), lines[i].Text)
		} else {
			_, _ = fmt.Fprintf(stdout, "%s\n", lines[i].Text)
		}
	}
	_, _ = fmt.Fprintf(stdout, "%d lines\n", len(lines))
	return 0
}

// runClearLyricsOffsets deletes every lyrics_offset.* setting and prints how
// many offsets were removed.  Other settings are untouched.

// runClearLyricsOffsets deletes every lyrics_offset.* setting and prints how
// many offsets were removed.  Other settings are untouched.
func runClearLyricsOffsets(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		offsets, err := st.SettingsWithPrefix(store.KeyLyricsOffsetPrefix)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics offsets: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d lyrics offsets\n", len(offsets))
		return 0
	}
	n, err := st.ClearSettingsWithPrefix(store.KeyLyricsOffsetPrefix)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics offsets: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d lyrics offsets\n", n)
	return 0
}

// lyricsOffsetEntry is one saved lyrics offset resolved against the library.
// Path is "" for keys whose track ID no longer exists in the library.

// lyricsOffsetEntry is one saved lyrics offset resolved against the library.
// Path is "" for keys whose track ID no longer exists in the library.
type lyricsOffsetEntry struct {
	TrackID  string
	Path     string
	OffsetMs int64
}

// lyricsOffsetEntries reads every lyrics_offset.* setting and resolves it to
// the library path (when present).  Entries are sorted by path ascending with
// orphaned keys (no path) last, ordered by track ID.

// lyricsOffsetEntries reads every lyrics_offset.* setting and resolves it to
// the library path (when present).  Entries are sorted by path ascending with
// orphaned keys (no path) last, ordered by track ID.
func lyricsOffsetEntries(st *store.Store) ([]lyricsOffsetEntry, error) {
	settings, err := st.SettingsWithPrefix(store.KeyLyricsOffsetPrefix)
	if err != nil {
		return nil, err
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	pathByID := make(map[string]string, len(tracks))
	for i := range tracks {
		pathByID[tracks[i].ID] = tracks[i].Path
	}
	out := make([]lyricsOffsetEntry, 0, len(settings))
	for key, raw := range settings {
		id := strings.TrimPrefix(key, store.KeyLyricsOffsetPrefix)
		ms, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		out = append(out, lyricsOffsetEntry{TrackID: id, Path: pathByID[id], OffsetMs: ms})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if (a.Path == "") != (b.Path == "") {
			return a.Path != ""
		}
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		return a.TrackID < b.TrackID
	})
	return out, nil
}

// runListLyricsOffsets prints every lyrics offset whose track still exists in
// the library as "path<TAB>ms<TAB>+s.s" lines, followed by "<N> lyrics offsets".

// runListLyricsOffsets prints every lyrics offset whose track still exists in
// the library as "path<TAB>ms<TAB>+s.s" lines, followed by "<N> lyrics offsets".
func runListLyricsOffsets(st *store.Store, stdout, stderr io.Writer) int {
	entries, err := lyricsOffsetEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	shown := 0
	for _, e := range entries {
		if e.Path == "" {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%d\t%+.1fs\n", e.Path, e.OffsetMs, float64(e.OffsetMs)/1000)
		shown++
	}
	_, _ = fmt.Fprintf(stdout, "%d lyrics offsets\n", shown)
	return 0
}

// lyricsOffsetJSON is the per-entry object printed by --list-lyrics-offsets-json.

// lyricsOffsetJSON is the per-entry object printed by --list-lyrics-offsets-json.
type lyricsOffsetJSON struct {
	TrackID  string  `json:"track_id"`
	Path     *string `json:"path"`
	OffsetMs int64   `json:"offset_ms"`
}

// runListLyricsOffsetsJSON prints every saved lyrics offset as a JSON array,
// keeping orphaned keys with a null path.

// runListLyricsOffsetsJSON prints every saved lyrics offset as a JSON array,
// keeping orphaned keys with a null path.
func runListLyricsOffsetsJSON(st *store.Store, stdout, stderr io.Writer) int {
	entries, err := lyricsOffsetEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	out := make([]lyricsOffsetJSON, 0, len(entries))
	for _, e := range entries {
		item := lyricsOffsetJSON{TrackID: e.TrackID, OffsetMs: e.OffsetMs}
		if e.Path != "" {
			p := e.Path
			item.Path = &p
		}
		out = append(out, item)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list lyrics offsets: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runClearLyricsCache deletes every cached online lyrics entry and prints how
// many were removed.  The cache directory follows XDG_CACHE_HOME via
// store.LyricsCacheDir.

// runClearLyricsCache deletes every cached online lyrics entry and prints how
// many were removed.  The cache directory follows XDG_CACHE_HOME via
// store.LyricsCacheDir.
func runClearLyricsCache(dryRun bool, stdout, stderr io.Writer) int {
	dir, err := store.LyricsCacheDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
		return 1
	}
	cp := lyrics.NewCachedProvider(nil, dir)
	if dryRun {
		n, err := cp.CountCache()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would clear %d lyrics cache entries\n", n)
		return 0
	}
	n, err := cp.ClearCache()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear lyrics cache: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d lyrics cache entries\n", n)
	return 0
}

// coverCacheFiles lists the regular files directly under the cover cache
// directory.  A missing directory is treated as empty.
