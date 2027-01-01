package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
)

// lyricsExportDir returns dir cleaned, or <data dir>/lyrics-export when dir is
// blank.
func lyricsExportDir(dir string) string {
	if strings.TrimSpace(dir) == "" {
		if d, err := store.DataDir(); err == nil {
			dir = filepath.Join(d, "lyrics-export")
		} else {
			dir = filepath.Join(os.TempDir(), "lyrics-export")
		}
	}
	return filepath.Clean(strings.TrimSpace(dir))
}

// lyricsExportBaseName derives the file base name for a track's lyrics:
// "<artist> - <title>" (or just the title when the artist is blank),
// sanitised for use as a single path segment.
func lyricsExportBaseName(t *library.Track) string {
	name := t.DisplayTitle()
	if artist := cliTrackArtist(t); strings.TrimSpace(artist) != "" {
		name = artist + " - " + name
	}
	return library.SanitizeFilename(name)
}

// renderLyricsExport formats lines as written by --export-all-lyrics: synced
// lyrics use "[MM:SS.CC] text" with the saved offset applied and clamped at
// zero; plain lyrics are written line by line.
func renderLyricsExport(lines []lyrics.Line, synced bool, offsetMs int64) string {
	shift := time.Duration(offsetMs) * time.Millisecond
	var b strings.Builder
	for i := range lines {
		if synced {
			d := lines[i].Time + shift
			if d < 0 {
				d = 0
			}
			b.WriteByte('[')
			b.WriteString(formatLyricsTimestamp(d))
			b.WriteString("] ")
		}
		b.WriteString(lines[i].Text)
		b.WriteByte('\n')
	}
	return b.String()
}

// uniqueLyricsExportPath returns base when no file exists there, otherwise
// base with "-2", "-3", ... inserted before the extension until an unused
// name is found.
func uniqueLyricsExportPath(base string) string {
	if _, err := os.Stat(base); os.IsNotExist(err) {
		return base
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d%s", stem, n, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
}

// runExportAllLyrics writes each track's local lyrics to dir as
// "<artist> - <title>.lrc" (synced, saved offset applied) or ".txt" (plain).
// Tracks without local lyrics are skipped and counted.  Files that already
// exist with identical content are left untouched; name collisions with
// differing content get a "-N" suffix.  dryRun only prints the summary.
func runExportAllLyrics(st *store.Store, dir, query string, limit int, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export lyrics: %v\n", err)
		return 1
	}
	tracks = filterTracksByQuery(tracks, query)
	tracks = applyLimit(tracks, limit)
	dir = lyricsExportDir(dir)
	provider := lyrics.LocalLRCProvider{}
	exported, skipped := 0, 0
	for i := range tracks {
		tr := tracks[i]
		lines, err := provider.Fetch(context.Background(), tr)
		if err != nil || len(lines) == 0 {
			skipped++
			continue
		}
		synced := lyricsAreSynced(lines)
		ext := ".txt"
		if synced {
			ext = ".lrc"
		}
		content := renderLyricsExport(lines, synced, savedLyricsOffsetMs(st, tr.ID))
		base := filepath.Join(dir, lyricsExportBaseName(&tr)+ext)
		if dryRun {
			exported++
			continue
		}
		if existing, err := os.ReadFile(base); err == nil && string(existing) == content {
			exported++
			continue
		}
		path := base
		if _, err := os.Stat(base); err == nil {
			path = uniqueLyricsExportPath(base)
			// A suffixed file may already hold the same content.
			if existing, err := os.ReadFile(path); err == nil && string(existing) == content {
				exported++
				continue
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export lyrics: %v\n", err)
			return 1
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export lyrics: %v\n", err)
			return 1
		}
		exported++
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would export %d lyrics files to %s (skipped %d tracks without lyrics)\n", exported, dir, skipped)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d lyrics files to %s (skipped %d tracks without lyrics)\n", exported, dir, skipped)
	return 0
}
