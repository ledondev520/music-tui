package library

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ParseCSVReader reads a track-list CSV (the shape written by --csv) and
// returns the track paths in order of first appearance.  The header row is
// used to locate a "path" column (case-insensitive); when no such column is
// present the last column of every row is taken as the path.  Blank paths are
// skipped and duplicates dropped.
func ParseCSVReader(r io.Reader) ([]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse csv: %w", err)
	}
	if len(records) == 0 {
		return nil, nil
	}
	pathCol := -1
	start := 0
	first := records[0]
	if looksLikeCSVHeader(first) {
		start = 1
		for i, h := range first {
			if strings.EqualFold(strings.TrimSpace(h), "path") {
				pathCol = i
				break
			}
		}
	}
	if pathCol < 0 {
		pathCol = len(first) - 1
	}
	seen := make(map[string]bool)
	var paths []string
	for _, rec := range records[start:] {
		if pathCol >= len(rec) {
			continue
		}
		p := strings.TrimSpace(rec[pathCol])
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		paths = append(paths, p)
	}
	return paths, nil
}

// looksLikeCSVHeader reports whether row looks like the header of an exported
// CSV track list: it mentions "path" or "title"/"artist" as a column name.
func looksLikeCSVHeader(row []string) bool {
	for _, h := range row {
		switch strings.ToLower(strings.TrimSpace(h)) {
		case "path", "title", "artist":
			return true
		}
	}
	return false
}

// ParseCSV parses the CSV track list at path.  Relative entries are resolved
// against the directory containing the file, matching ParseM3U; absolute
// paths and URLs are kept as-is.
func ParseCSV(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	raw, err := ParseCSVReader(f)
	if err != nil {
		return nil, err
	}
	resolveTrackListPaths(path, raw)
	return raw, nil
}

// ParseTrackListFile parses a .csv track list with ParseCSV and every other
// extension with ParseM3U.
func ParseTrackListFile(path string) ([]string, error) {
	if strings.EqualFold(filepath.Ext(strings.TrimSpace(path)), ".csv") {
		return ParseCSV(path)
	}
	return ParseM3U(path)
}

// ResolveTrackListFile parses the track list at path for importing against
// tracks, returning the paths to import and any #EXTINF titles that matched
// no library track.  CSV files are parsed with ParseCSV.  For other files the
// M3U path lines are used when present; when an M3U has no path lines at all
// but carries #EXTINF titles, the titles are matched against tracks with
// MatchTrackPathsByTitle instead.
func ResolveTrackListFile(path string, tracks []Track) (paths, missingTitles []string, err error) {
	if strings.EqualFold(filepath.Ext(strings.TrimSpace(path)), ".csv") {
		paths, err = ParseCSV(path)
		return paths, nil, err
	}
	paths, titles, err := ParseM3UWithTitles(path)
	if err != nil {
		return nil, nil, err
	}
	if len(paths) == 0 && len(titles) > 0 {
		paths, missingTitles = MatchTrackPathsByTitle(tracks, titles)
	}
	return paths, missingTitles, nil
}

// resolveTrackListPaths rewrites relative entries in place against the
// directory containing listPath.
func resolveTrackListPaths(listPath string, paths []string) {
	base := filepath.Dir(listPath)
	if abs, err := filepath.Abs(base); err == nil {
		base = abs
	}
	for i, p := range paths {
		if strings.Contains(p, "://") || filepath.IsAbs(p) {
			continue
		}
		paths[i] = filepath.Clean(filepath.Join(base, p))
	}
}
