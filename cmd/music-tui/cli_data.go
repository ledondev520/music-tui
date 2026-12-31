package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// runExportBackup writes a consistent snapshot of st to path.
func runExportBackup(st *store.Store, path string, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		if strings.TrimSpace(path) == "" {
			_, _ = fmt.Fprintf(stderr, "music-tui: export backup: empty destination\n")
			return 1
		}
		if _, err := os.Stat(path); err == nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export backup: %s already exists\n", path)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would back up database to %s\n", path)
		return 0
	}
	if err := st.VacuumInto(path); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export backup: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Backed up database to %s\n", path)
	return 0
}

// runImportBackup validates backupPath and atomically replaces the database
// file at dbPath with it, printing the restored track count.
func runImportBackup(dbPath, backupPath string, dryRun bool, stdout, stderr io.Writer) int {
	tracks, err := store.CheckBackupFile(backupPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import backup: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would restore database from %s (%d tracks)\n", backupPath, tracks)
		return 0
	}
	if err := store.ReplaceDatabase(dbPath, backupPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import backup: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Restored database from %s (%d tracks)\n", backupPath, tracks)
	return 0
}

// dbCheckResult holds the outcome of --check-db / --check-db-json.

// pathsInfo holds the resolved application directories printed by --paths.
type pathsInfo struct {
	DataDir        string `json:"data_dir"`
	DBPath         string `json:"db_path"`
	CoverCacheDir  string `json:"cover_cache_dir"`
	LyricsCacheDir string `json:"lyrics_cache_dir"`
	MusicDir       string `json:"music_dir"`
}

// resolvePaths gathers the resolved data, database, cache and music
// directories for --paths and --paths-json.
func resolvePaths(st *store.Store) (pathsInfo, error) {
	info := pathsInfo{DBPath: st.Path()}
	var err error
	if info.DataDir, err = store.DataDir(); err != nil {
		return info, err
	}
	if info.CoverCacheDir, err = store.CoverCacheDir(); err != nil {
		return info, err
	}
	if info.LyricsCacheDir, err = store.LyricsCacheDir(); err != nil {
		return info, err
	}
	info.MusicDir, _ = st.GetSetting(store.KeyMusicDir)
	return info, nil
}

// runPaths prints the resolved paths as "name<TAB>value" lines.
func runPaths(st *store.Store, stdout, stderr io.Writer) int {
	info, err := resolvePaths(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: paths: %v\n", err)
		return 1
	}
	rows := [][2]string{
		{"data_dir", info.DataDir},
		{"db_path", info.DBPath},
		{"cover_cache_dir", info.CoverCacheDir},
		{"lyrics_cache_dir", info.LyricsCacheDir},
		{"music_dir", info.MusicDir},
	}
	for _, row := range rows {
		_, _ = fmt.Fprintf(stdout, "%s\t%s\n", row[0], row[1])
	}
	return 0
}

// runPathsJSON prints the resolved paths as one JSON object.
func runPathsJSON(st *store.Store, stdout, stderr io.Writer) int {
	info, err := resolvePaths(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: paths: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: paths: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runGetSetting prints the raw value of a setting on its own line (an empty
// line when the key is absent).
func runGetSetting(st *store.Store, key string, stdout, stderr io.Writer) int {
	val, err := st.GetSetting(key)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: get setting: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "%s\n", val)
	return 0
}

// runSetSettings writes every key=value pair (later pairs win) in one
// transaction and prints how many distinct keys were written.
func runSetSettings(st *store.Store, pairs []string, dryRun bool, stdout, stderr io.Writer) int {
	merged := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		eq := strings.IndexByte(pair, '=')
		key := strings.TrimSpace(pair[:eq])
		merged[key] = pair[eq+1:]
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would set %d settings\n", len(merged))
		return 0
	}
	if err := st.SetSettings(merged); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: set settings: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Set %d settings\n", len(merged))
	return 0
}

// runListSettings prints every setting as "key<TAB>value" lines sorted by key.
func runListSettings(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	all, err := st.AllSettings()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list settings: %v\n", err)
		return 1
	}
	pairs := make([]settingPair, 0, len(all))
	for k, v := range all {
		pairs = append(pairs, settingPair{key: k, value: v})
	}
	pairs = filterSettingsPairs(pairs, query)
	sortSettingsPairs(pairs, sortBy)
	pairs = applyLimitSettings(pairs, limit)
	for _, p := range pairs {
		_, _ = fmt.Fprintf(stdout, "%s\t%s\n", p.key, p.value)
	}
	return 0
}

// runListSettingsJSON prints every setting as a JSON object ({} when empty).
func runListSettingsJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	all, err := st.AllSettings()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list settings: %v\n", err)
		return 1
	}
	pairs := make([]settingPair, 0, len(all))
	for k, v := range all {
		pairs = append(pairs, settingPair{key: k, value: v})
	}
	pairs = filterSettingsPairs(pairs, query)
	sortSettingsPairs(pairs, sortBy)
	pairs = applyLimitSettings(pairs, limit)
	filtered := make(map[string]string, len(pairs))
	for _, p := range pairs {
		filtered[p.key] = p.value
	}
	data, err := json.MarshalIndent(filtered, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list settings: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runUnsetSettings deletes the listed setting keys and prints how many rows
// were removed.  Unknown and duplicate keys do not count.
func runUnsetSettings(st *store.Store, keys []string, dryRun bool, stdout, stderr io.Writer) int {
	if dryRun {
		all, err := st.AllSettings()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: unset setting: %v\n", err)
			return 1
		}
		seen := make(map[string]struct{}, len(keys))
		n := 0
		for _, k := range keys {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			if _, dup := seen[k]; dup {
				continue
			}
			seen[k] = struct{}{}
			if _, ok := all[k]; ok {
				n++
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d settings\n", n)
		return 0
	}
	n, err := st.DeleteSettings(keys...)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: unset setting: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d settings\n", n)
	return 0
}

// runCreatePlaylist creates a new playlist, appending a numeric suffix when
// the name is already taken.  When paths is non-empty every path is resolved
// against the library first (any unknown path aborts without creating the
// playlist) and the matching tracks are appended in parameter order, each
// track at most once; the summary then reports the track count.

// coverCacheFiles lists the regular files directly under the cover cache
// directory.  A missing directory is treated as empty.
func coverCacheFiles(dir string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]os.DirEntry, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			out = append(out, e)
		}
	}
	return out, nil
}

// runCoverCacheInfo prints "Cover cache: N files, X" for the cover cache dir.
func runCoverCacheInfo(_ *store.Store, stdout, stderr io.Writer) int {
	dir, err := store.CoverCacheDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: cover cache: %v\n", err)
		return 1
	}
	files, err := coverCacheFiles(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: cover cache: %v\n", err)
		return 1
	}
	var size int64
	for _, e := range files {
		if info, err := e.Info(); err == nil {
			size += info.Size()
		}
	}
	human := library.FormatFileSize(size)
	if human == "" {
		human = "0 B"
	}
	_, _ = fmt.Fprintf(stdout, "Cover cache: %d files, %s\n", len(files), human)
	return 0
}

// runClearCoverCache deletes every regular file under the cover cache dir
// (subdirectories are kept).  With dryRun it only counts what would be deleted.
func runClearCoverCache(dryRun bool, stdout, stderr io.Writer) int {
	dir, err := store.CoverCacheDir()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear cover cache: %v\n", err)
		return 1
	}
	files, err := coverCacheFiles(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear cover cache: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d cover cache entries\n", len(files))
		return 0
	}
	removed := 0
	for _, e := range files {
		if err := os.Remove(filepath.Join(dir, e.Name())); err != nil && !os.IsNotExist(err) {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear cover cache: %v\n", err)
			return 1
		}
		removed++
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d cover cache entries\n", removed)
	return 0
}

// validHistorySortField reports whether f is a field --sort-by-field accepts.
