package library

import (
	"bufio"
	"fmt"
	"io"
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

// FormatM3U renders tracks in the extended M3U format written by WriteM3U:
// a "#EXTM3U" header followed by an "#EXTINF:<seconds>,<artist - title>" line
// and a path line per track, skipping tracks with an empty path.
func FormatM3U(tracks []Track) string {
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
	return b.String()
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

// ParseM3UReader reads an M3U playlist from r and returns the track paths in
// order of first appearance.  Blank lines and lines starting with "#"
// (#EXTM3U, #EXTINF, comments) are ignored; duplicate paths are dropped.
func ParseM3UReader(r io.Reader) ([]string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	seen := make(map[string]bool)
	var paths []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		paths = append(paths, line)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("parse m3u: %w", err)
	}
	return paths, nil
}

// ParseM3U parses the M3U file at path.  Relative entries are resolved
// against the directory containing the playlist so exported or hand-written
// playlists with relative paths still match the library; URLs (containing
// "://") are returned unchanged.
func ParseM3U(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	raw, err := ParseM3UReader(f)
	if err != nil {
		return nil, err
	}
	base := filepath.Dir(path)
	if abs, err := filepath.Abs(base); err == nil {
		base = abs
	}
	for i, p := range raw {
		if strings.Contains(p, "://") || filepath.IsAbs(p) {
			continue
		}
		raw[i] = filepath.Clean(filepath.Join(base, p))
	}
	return raw, nil
}

// ExpandImportName resolves an import naming template for one file base
// name: "{name}" placeholders are replaced by fileBase, a template without
// placeholders is used as a prefix (template + fileBase), and a blank
// template (or one that expands to blank) falls back to fileBase.
func ExpandImportName(template, fileBase string) string {
	if strings.TrimSpace(template) == "" {
		return fileBase
	}
	name := template + fileBase
	if strings.Contains(template, "{name}") {
		name = strings.ReplaceAll(template, "{name}", fileBase)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return fileBase
	}
	return name
}

// M3UImportName derives a playlist name from an M3U file path: the base name
// without its extension, falling back to "imported" when empty.
func M3UImportName(path string) string {
	base := filepath.Base(strings.TrimSpace(path))
	name := strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "imported"
	}
	return name
}
