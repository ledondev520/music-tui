package main

import (
	"encoding/json"
	"fmt"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// dbCheckResult holds the outcome of --check-db / --check-db-json.
type dbCheckResult struct {
	OK        bool     `json:"ok"`
	Messages  []string `json:"messages"`
	Tracks    int      `json:"tracks"`
	Playlists int      `json:"playlists"`
	History   int      `json:"history"`
	Settings  int      `json:"settings"`
}

// checkDatabase runs PRAGMA integrity_check and gathers the table counters.

// checkDatabase runs PRAGMA integrity_check and gathers the table counters.
func checkDatabase(st *store.Store) (dbCheckResult, error) {
	msgs, err := st.IntegrityCheck()
	if err != nil {
		return dbCheckResult{}, err
	}
	res := dbCheckResult{OK: len(msgs) == 0, Messages: msgs}
	if res.Messages == nil {
		res.Messages = []string{}
	}
	tracks, err := st.AllTracks()
	if err != nil {
		return res, err
	}
	res.Tracks = len(tracks)
	pls, err := st.GetPlaylists()
	if err != nil {
		return res, err
	}
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			res.Playlists++
		}
	}
	if res.History, err = st.HistoryCount(); err != nil {
		return res, err
	}
	settings, err := st.AllSettings()
	if err != nil {
		return res, err
	}
	res.Settings = len(settings)
	return res, nil
}

// runCheckDB prints the integrity check result and summary counts; a corrupt
// database prints "Corrupt: ..." lines and exits 1.

// runCheckDB prints the integrity check result and summary counts; a corrupt
// database prints "Corrupt: ..." lines and exits 1.
func runCheckDB(st *store.Store, stdout, stderr io.Writer) int {
	res, err := checkDatabase(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	if !res.OK {
		for _, m := range res.Messages {
			_, _ = fmt.Fprintf(stdout, "Corrupt: %s\n", m)
		}
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Database OK\nTracks: %d\nPlaylists: %d\nHistory: %d\nSettings: %d\n", res.Tracks, res.Playlists, res.History, res.Settings)
	return 0
}

// runCheckDBJSON prints the integrity check result as one JSON object; a
// corrupt database still prints the object and exits 1.

// runCheckDBJSON prints the integrity check result as one JSON object; a
// corrupt database still prints the object and exits 1.
func runCheckDBJSON(st *store.Store, stdout, stderr io.Writer) int {
	res, err := checkDatabase(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: check db: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	if !res.OK {
		return 1
	}
	return 0
}

// pathsInfo holds the resolved application directories printed by --paths.

// duplicateTrackGroup is one set of tracks sharing DuplicateIdentity, with
// the member tracks kept in library default order.
type duplicateTrackGroup struct {
	Artist     string
	Album      string
	Title      string
	BestFormat string
	BestIndex  int // index into Tracks of the highest-quality member
	Tracks     []library.Track
}

// collectDuplicateGroups scans every library track and returns the groups with
// two or more members, sorted by lower-cased artist, album and title.

// collectDuplicateGroups scans every library track and returns the groups with
// two or more members, sorted by lower-cased artist, album and title.
func collectDuplicateGroups(st *store.Store) ([]duplicateTrackGroup, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]int, len(tracks))
	groups := make([]duplicateTrackGroup, 0)
	for i := range tracks {
		tr := tracks[i]
		key := library.DuplicateIdentity(tr)
		gi, ok := byKey[key]
		if !ok {
			byKey[key] = len(groups)
			groups = append(groups, duplicateTrackGroup{
				Artist:     library.SanitizeDisplayText(tr.DisplayArtist()),
				Album:      library.SanitizeDisplayText(tr.Album),
				Title:      tr.DisplayTitle(),
				BestFormat: jsonTrackFormat(&tr),
				BestIndex:  0,
				Tracks:     []library.Track{tr},
			})
			continue
		}
		g := &groups[gi]
		g.Tracks = append(g.Tracks, tr)
		if library.QualityOf(tr.Format()) > library.QualityOf(g.Tracks[g.BestIndex].Format()) {
			g.BestIndex = len(g.Tracks) - 1
			g.BestFormat = jsonTrackFormat(&tr)
		}
	}
	dups := make([]duplicateTrackGroup, 0, len(groups))
	for i := range groups {
		if len(groups[i].Tracks) >= 2 {
			dups = append(dups, groups[i])
		}
	}
	sort.SliceStable(dups, func(i, j int) bool {
		a, b := &dups[i], &dups[j]
		if ka, kb := strings.ToLower(a.Artist), strings.ToLower(b.Artist); ka != kb {
			return ka < kb
		}
		if ka, kb := strings.ToLower(a.Album), strings.ToLower(b.Album); ka != kb {
			return ka < kb
		}
		return strings.ToLower(a.Title) < strings.ToLower(b.Title)
	})
	return dups, nil
}

// collectMissingFiles returns the library tracks whose file path does not
// exist on disk, in library order.  A stat error other than NotExist also
// counts as missing (the file cannot be played).

// collectMissingFiles returns the library tracks whose file path does not
// exist on disk, in library order.  A stat error other than NotExist also
// counts as missing (the file cannot be played).
func collectMissingFiles(st *store.Store) ([]library.Track, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	missing := make([]library.Track, 0)
	for i := range tracks {
		p := strings.TrimSpace(tracks[i].Path)
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err != nil {
			missing = append(missing, tracks[i])
		}
	}
	return missing, nil
}

// runMissingFiles prints one "<artist>\t<title>\t<path>" line per missing
// file followed by "<N> missing files".  Read-only.

// runMissingFiles prints one "<artist>\t<title>\t<path>" line per missing
// file followed by "<N> missing files".  Read-only.
func runMissingFiles(st *store.Store, stdout, stderr io.Writer) int {
	missing, err := collectMissingFiles(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	for i := range missing {
		tr := &missing[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
	}
	_, _ = fmt.Fprintf(stdout, "%d missing files\n", len(missing))
	return 0
}

// missingFileJSON is the per-track object printed by --missing-files-json.

// missingFileJSON is the per-track object printed by --missing-files-json.
type missingFileJSON struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Format   string `json:"format"`
	Duration int64  `json:"duration_ms"`
}

// runMissingFilesJSON prints the missing files as a JSON array ([] when none).

// runMissingFilesJSON prints the missing files as a JSON array ([] when none).
func runMissingFilesJSON(st *store.Store, stdout, stderr io.Writer) int {
	missing, err := collectMissingFiles(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	out := make([]missingFileJSON, 0, len(missing))
	for i := range missing {
		tr := &missing[i]
		out = append(out, missingFileJSON{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			Path:     tr.Path,
			Format:   jsonTrackFormat(tr),
			Duration: tr.Duration.Milliseconds(),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: missing files: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runPruneMissing removes library tracks whose file is missing on disk (or
// whose path is empty), mirroring the sync prune: playlist references, play
// history, play stats and lyrics offsets for removed tracks are cleaned up.
// With dryRun it only prints how many tracks would be removed.

// runPruneMissing removes library tracks whose file is missing on disk (or
// whose path is empty), mirroring the sync prune: playlist references, play
// history, play stats and lyrics offsets for removed tracks are cleaned up.
// With dryRun it only prints how many tracks would be removed.
func runPruneMissing(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune missing: %v\n", err)
		return 1
	}
	existing := make(map[string]struct{}, len(tracks))
	missing := 0
	for i := range tracks {
		p := strings.TrimSpace(tracks[i].Path)
		if p == "" {
			missing++
			continue
		}
		if _, statErr := os.Stat(p); statErr != nil {
			missing++
			continue
		}
		existing[tracks[i].Path] = struct{}{}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks\n", missing)
		return 0
	}
	removed, err := st.PruneMissing(existing)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: prune missing: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks\n", removed)
	return 0
}

// runDuplicateReport prints one "<artist>\t<album>\t<title>\t<count>\t<best format>"
// line per duplicate group followed by "<N> duplicate groups".

// runDuplicateReport prints one "<artist>\t<album>\t<title>\t<count>\t<best format>"
// line per duplicate group followed by "<N> duplicate groups".
func runDuplicateReport(st *store.Store, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	for i := range groups {
		g := &groups[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%d\t%s\n", g.Artist, g.Album, g.Title, len(g.Tracks), g.BestFormat)
	}
	_, _ = fmt.Fprintf(stdout, "%d duplicate groups\n", len(groups))
	return 0
}

// duplicateReportJSONTrack is one member of a duplicate group in JSON output.

// duplicateReportJSONTrack is one member of a duplicate group in JSON output.
type duplicateReportJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Format   string `json:"format"`
	Duration int64  `json:"duration_ms"`
	Size     int64  `json:"size_bytes"`
}

// duplicateReportJSONGroup is one duplicate group in JSON output.

// duplicateReportJSONGroup is one duplicate group in JSON output.
type duplicateReportJSONGroup struct {
	Artist     string                     `json:"artist"`
	Album      string                     `json:"album"`
	Title      string                     `json:"title"`
	BestFormat string                     `json:"best_format"`
	Tracks     []duplicateReportJSONTrack `json:"tracks"`
}

// runDuplicateReportJSON prints the duplicate groups as a JSON array.

// runDuplicateReportJSON prints the duplicate groups as a JSON array.
func runDuplicateReportJSON(st *store.Store, stdout, stderr io.Writer) int {
	groups, err := collectDuplicateGroups(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	out := make([]duplicateReportJSONGroup, 0, len(groups))
	for i := range groups {
		g := &groups[i]
		item := duplicateReportJSONGroup{
			Artist:     g.Artist,
			Album:      g.Album,
			Title:      g.Title,
			BestFormat: g.BestFormat,
			Tracks:     make([]duplicateReportJSONTrack, 0, len(g.Tracks)),
		}
		for j := range g.Tracks {
			tr := &g.Tracks[j]
			item.Tracks = append(item.Tracks, duplicateReportJSONTrack{
				ID:       tr.ID,
				Artist:   cliTrackArtist(tr),
				Title:    tr.DisplayTitle(),
				Album:    library.SanitizeDisplayText(tr.Album),
				Path:     tr.Path,
				Format:   jsonTrackFormat(tr),
				Duration: tr.Duration.Milliseconds(),
				Size:     tr.Size,
			})
		}
		out = append(out, item)
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: duplicate report: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runStats prints library statistics and returns the exit code.

// runStats prints library statistics and returns the exit code.
func runStats(st *store.Store, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	var total time.Duration
	formats := map[string]int{}
	for i := range tracks {
		total += tracks[i].Duration
		f := tracks[i].Format()
		if f == "" {
			f = "Unknown"
		}
		formats[f]++
	}
	names := make([]string, 0, len(formats))
	for name := range formats {
		names = append(names, name)
	}
	sort.Strings(names)
	formatLine := "-"
	if len(names) > 0 {
		parts := make([]string, len(names))
		for i, name := range names {
			parts[i] = fmt.Sprintf("%s %d", name, formats[name])
		}
		formatLine = strings.Join(parts, ", ")
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	playlists := 0
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			playlists++
		}
	}
	history, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Tracks: %d\n", len(tracks))
	_, _ = fmt.Fprintf(stdout, "Total duration: %s\n", formatTotalDuration(total))
	_, _ = fmt.Fprintf(stdout, "Formats: %s\n", formatLine)
	_, _ = fmt.Fprintf(stdout, "Playlists: %d\n", playlists)
	_, _ = fmt.Fprintf(stdout, "Play history entries: %d\n", history)
	return 0
}

// statsJSONResult is the machine-readable shape printed by --stats-json.

// statsJSONResult is the machine-readable shape printed by --stats-json.
type statsJSONResult struct {
	Tracks          int            `json:"tracks"`
	TotalDurationMs int64          `json:"total_duration_ms"`
	TotalSizeBytes  int64          `json:"total_size_bytes"`
	Formats         map[string]int `json:"formats"`
	Playlists       int            `json:"playlists"`
	HistoryEntries  int            `json:"history_entries"`
}

// runStatsJSON prints library statistics as a single JSON object.

// runStatsJSON prints library statistics as a single JSON object.
func runStatsJSON(st *store.Store, stdout, stderr io.Writer) int {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res := statsJSONResult{Tracks: len(tracks), Formats: map[string]int{}}
	var total time.Duration
	for i := range tracks {
		total += tracks[i].Duration
		res.TotalSizeBytes += tracks[i].Size
		f := tracks[i].Format()
		if f == "" {
			f = "Unknown"
		}
		res.Formats[f]++
	}
	res.TotalDurationMs = total.Milliseconds()
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	for i := range pls {
		if pls[i].ID != store.FavoritesPlaylistID {
			res.Playlists++
		}
	}
	history, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	res.HistoryEntries = history
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: stats: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runExportQueue writes the persisted play queue as an extended M3U file in
// queue order (missing tracks skipped) and prints a one-line summary.
