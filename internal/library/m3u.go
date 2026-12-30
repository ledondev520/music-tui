package library

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// SanitizeFilename converts a display name into a safe single path segment:
// path separators, reserved punctuation and control characters become '_';
// leading/trailing dots and spaces are trimmed; the result is capped at 80
// runes.  An empty result falls back to "playlist".
func SanitizeFilename(name string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(name) {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '?' || r == '*' ||
			r == '"' || r == '<' || r == '>' || r == '|' || unicode.IsControl(r):
			b.WriteByte('_')
		default:
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), ". ")
	runes := []rune(out)
	if len(runes) > 80 {
		out = string(runes[:80])
	}
	if out == "" {
		return "playlist"
	}
	return out
}

// M3UEntryTitle returns the display title used in an #EXTINF line:
// "Artist - Title" when the artist is present, otherwise just the title.
// Line breaks are replaced with spaces so every entry stays on one line.
func M3UEntryTitle(t Track) string {
	title := t.DisplayTitle()
	if artist := strings.TrimSpace(SanitizeDisplayText(t.Artist)); artist != "" {
		title = artist + " - " + title
	}
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(title)
}

// WriteM3U writes tracks to path in extended M3U format: a "#EXTM3U" header
// followed by an "#EXTINF:<seconds>,<artist - title>" line and a path line
// per track.  Tracks with an empty path are skipped.  The file is written to
// a temporary file in the destination directory and renamed into place so a
// partially written export never replaces an existing file.
func WriteM3U(path string, tracks []Track) error {
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("m3u mkdir: %w", err)
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".m3u-*.tmp")
	if err != nil {
		return fmt.Errorf("m3u temp: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }

	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, t := range tracks {
		p := strings.TrimSpace(t.Path)
		if p == "" {
			continue
		}
		secs := int64(t.Duration / time.Second)
		if secs < 0 {
			secs = 0
		}
		line := strings.NewReplacer("\r", " ", "\n", " ").Replace(p)
		fmt.Fprintf(&b, "#EXTINF:%d,%s\n%s\n", secs, M3UEntryTitle(t), line)
	}
	if _, err := tmp.WriteString(b.String()); err != nil {
		_ = tmp.Close()
		cleanup()
		return fmt.Errorf("m3u write: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return fmt.Errorf("m3u close: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return fmt.Errorf("m3u rename: %w", err)
	}
	return nil
}
