// Command music-tui is a terminal music player for local audio files.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/lyrics"
	"github.com/lonsty/music-tui/internal/store"
	"github.com/lonsty/music-tui/internal/tui"
)

// version is the program version, injected at build time via
// -ldflags "-X main.version=vX.Y.Z". Development builds show "dev".
var version = "dev"

// buildInfoVersion returns the module version from Go build info, or "" when
// unavailable. It is a variable so tests can replace it.
var buildInfoVersion = func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info == nil {
		return ""
	}
	if info.Main.Version == "" || info.Main.Version == "(devel)" {
		return ""
	}
	return info.Main.Version
}

// resolveVersion prefers the build-time injected version, falling back to the
// Go module build info (used by `go install ...@version`) and finally "dev".
func resolveVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if v := buildInfoVersion(); v != "" {
		return v
	}
	return "dev"
}

func main() {
	cli := parseArgsFull(os.Args[1:], os.Stdout, os.Stderr)
	if !cli.run {
		os.Exit(cli.code)
	}
	if cli.completionScript != "" {
		_, _ = os.Stdout.WriteString(cli.completionScript)
		os.Exit(0)
	}
	musicDirArg := cli.musicDir

	if err := tui.ValidateKeyRegistry(); err != nil {
		fmt.Fprintf(os.Stderr, "invalid key registry: %v\n", err)
		os.Exit(1)
	}

	// ── Open (or create) the persistent database ──────────────────────────
	dataDir, err := store.DataDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve data dir: %v\n", err)
		os.Exit(1)
	}
	dbPath := filepath.Join(dataDir, "music-tui.db")
	if cli.importBackup != "" {
		code := runImportBackup(dbPath, cli.importBackup, os.Stdout, os.Stderr)
		os.Exit(code)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

	if cli.exportBackup != "" {
		code := runExportBackup(st, cli.exportBackup, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}

	// ── One-shot M3U export mode: write the file and exit before any audio
	// or session work starts.
	if cli.exportPlaylist != "" {
		code := runExportPlaylist(st, cli.exportPlaylist, cli.exportOut, cli.exportQuery, cli.absoluteExport, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importPlaylist != "" {
		code := runImportPlaylist(st, cli.importPlaylist, cli.importName, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listPlaylists {
		code := runListPlaylists(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listPlaylistsJSON {
		code := runListPlaylistsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queuePaths) > 0 {
		code := runQueueTracks(st, cli.queuePaths, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchQuery != "" {
		var code int
		if cli.exportOut != "" {
			code = runSearchExport(st, cli.searchQuery, cli.exportOut, cli.absoluteExport, os.Stdout, os.Stderr)
		} else {
			code = runSearchTracks(st, cli.searchQuery, false, os.Stdout, os.Stderr)
		}
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchQueue != "" {
		code := runSearchTracks(st, cli.searchQueue, true, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.searchJSON != "" {
		code := runSearchJSON(st, cli.searchJSON, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.trackInfo != "" {
		code := runTrackInfo(st, cli.trackInfo, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.trackInfoJSON != "" {
		code := runTrackInfoJSON(st, cli.trackInfoJSON, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.stats {
		code := runStats(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.statsJSON {
		code := runStatsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.scrobbleExport {
		code := runScrobbleExport(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.scrobbleExportJSON {
		code := runScrobbleExportJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sessionInfo {
		code := runSessionInfo(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sessionInfoJSON {
		code := runSessionInfoJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFiles {
		code := runMissingFiles(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.missingFilesJSON {
		code := runMissingFilesJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.pruneMissing {
		code := runPruneMissing(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReport {
		code := runDuplicateReport(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.duplicateReportJSON {
		code := runDuplicateReportJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportQueue != "" {
		code := runExportQueue(st, cli.exportQueue, cli.absoluteExport, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueTracks {
		code := runQueueTracksList(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueJSON {
		code := runQueueJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.renamePlaylist != "" {
		code := runRenamePlaylist(st, cli.renamePlaylist, cli.renameTo, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.deletePlaylist != "" {
		code := runDeletePlaylist(st, cli.deletePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importQueue != "" {
		code := runImportQueue(st, cli.importQueue, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistTracks != "" {
		code := runPlaylistTracks(st, cli.playlistTracks, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistTracksJSON != "" {
		code := runPlaylistTracksJSON(st, cli.playlistTracksJSON, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistAdd != "" {
		code := runPlaylistAddTracks(st, cli.playlistAdd, cli.playlistTrackPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistRemove != "" {
		code := runPlaylistRemoveTracks(st, cli.playlistRemove, cli.playlistTrackPaths, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistAddSearch != "" {
		code := runPlaylistSearchMutation(st, cli.playlistAddSearch, cli.playlistQuery, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistRemoveSearch != "" {
		code := runPlaylistSearchMutation(st, cli.playlistRemoveSearch, cli.playlistQuery, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sortPlaylist != "" {
		code := runSortPlaylist(st, cli.sortPlaylist, cli.sortBy, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.sortQueue {
		code := runSortQueue(st, cli.sortBy, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.shufflePlaylist != "" {
		code := runShufflePlaylist(st, cli.shufflePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.copyPlaylist != "" {
		code := runCopyPlaylist(st, cli.copyPlaylist, cli.copyTo, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.mergePlaylist != "" {
		code := runMergePlaylist(st, cli.mergePlaylist, cli.intoPlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistDiff != "" {
		code := runPlaylistDiff(st, cli.playlistDiff, cli.againstPlaylist, cli.diffCommon, cli.diffOnlyInTarget, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.playlistDiffJSON != "" {
		code := runPlaylistDiffJSON(st, cli.playlistDiffJSON, cli.againstPlaylist, cli.diffCommon, cli.diffOnlyInTarget, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dedupePlaylist != "" {
		code := runDedupePlaylist(st, cli.dedupePlaylist, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.dedupeAllPlaylists {
		code := runDedupeAllPlaylists(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.exportAllPlaylists {
		code := runExportAllPlaylists(st, cli.exportDir, cli.absoluteExport, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.importAllPlaylists != "" {
		code := runImportAllPlaylists(st, cli.importAllPlaylists, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.getSetting != "" {
		code := runGetSetting(st, cli.getSetting, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.printPaths {
		code := runPaths(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.printPathsJSON {
		code := runPathsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.checkDB {
		code := runCheckDB(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.checkDBJSON {
		code := runCheckDBJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.setSettings) > 0 {
		code := runSetSettings(st, cli.setSettings, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSettings {
		code := runListSettings(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listSettingsJSON {
		code := runListSettingsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.unsetSettings) > 0 {
		code := runUnsetSettings(st, cli.unsetSettings, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.saveQueuePlaylist != "" {
		code := runSaveQueuePlaylist(st, cli.saveQueuePlaylist, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.createPlaylist != "" {
		code := runCreatePlaylist(st, cli.createPlaylist, cli.playlistTrackPaths, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearQueue {
		code := runClearQueue(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if len(cli.queueRemove) > 0 {
		code := runQueueRemove(st, cli.queueRemove, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePrune {
		code := runQueuePrune(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueMove != "" {
		code := runQueueMove(st, cli.queueMove, cli.toIndex, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queueReverse {
		code := runQueueReverse(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.shuffleQueue {
		code := runShuffleQueue(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePlaylist != "" {
		code := runQueueFromPlaylist(st, cli.queuePlaylist, false, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.queuePlaylistNext != "" {
		code := runQueueFromPlaylist(st, cli.queuePlaylistNext, true, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearHistory {
		code := runClearHistory(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearStats {
		code := runClearStats(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsOffset != "" {
		code := runLyricsOffset(st, cli.lyricsOffset, cli.offsetMs, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsExport != "" {
		code := runLyricsExport(st, cli.lyricsExport, false, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.lyricsExportJSON != "" {
		code := runLyricsExport(st, cli.lyricsExportJSON, true, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearLyricsOffsets {
		code := runClearLyricsOffsets(st, cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearLyricsCache {
		code := runClearLyricsCache(cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.coverCacheInfo {
		code := runCoverCacheInfo(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.clearCoverCache {
		code := runClearCoverCache(cli.dryRun, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listLyricsOffsets {
		code := runListLyricsOffsets(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.listLyricsOffsetsJSON {
		code := runListLyricsOffsetsJSON(st, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.history {
		code := runHistory(st, cli.exportOut, cli.historySortField, cli.historyLimit, cli.absoluteExport, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.topPlayed {
		code := runTopPlayed(st, cli.exportOut, cli.historySortField, cli.historyLimit, cli.absoluteExport, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.historyJSON {
		code := runHistoryJSON(st, cli.historySortField, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.topPlayedJSON {
		code := runTopPlayedJSON(st, cli.historySortField, cli.historyLimit, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.syncLibrary {
		dir, _ := st.GetSetting(store.KeyMusicDir)
		if dir == "" {
			dir = resolveMusicDir(musicDirArg)
			_ = st.SetSetting(store.KeyMusicDir, dir)
		}
		code := runSync(st, dir, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}
	if cli.syncJSON {
		dir, _ := st.GetSetting(store.KeyMusicDir)
		if dir == "" {
			dir = resolveMusicDir(musicDirArg)
			_ = st.SetSetting(store.KeyMusicDir, dir)
		}
		code := runSyncJSON(st, dir, os.Stdout, os.Stderr)
		_ = st.Close()
		os.Exit(code)
	}

	// ── Load persisted settings ───────────────────────────────────────────
	musicDir, _ := st.GetSetting(store.KeyMusicDir)
	if musicDir == "" {
		musicDir = resolveMusicDir(musicDirArg)
		_ = st.SetSetting(store.KeyMusicDir, musicDir)
	}

	// ── Load tracks from DB ───────────────────────────────────────────────
	tracks, err := st.AllTracks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load tracks: %v\n", err)
		os.Exit(1)
	}

	// ── Restore last session ──────────────────────────────────────────────
	sess := loadSession(st)

	// ── Initialise audio player ───────────────────────────────────────────
	player, err := audio.NewPlayer()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialise audio: %v\n", err)
		os.Exit(1)
	}

	app := tui.NewApp(player, st, musicDir, tracks, sess)

	p := tea.NewProgram(
		app,
		tea.WithAltScreen(),
	)
	app.WithProgram(p)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error running program: %v\n", err)
		os.Exit(1)
	}

	app.Cleanup()
}

// loadSession reads all persisted playback state from the DB.
// Returns nil when there is no previous session to restore.
func loadSession(st *store.Store) *tui.SessionState {
	settings, _ := st.GetSettings(
		store.KeyLastTrackID, store.KeyLastPositionMs, store.KeyWasPlaying,
		store.KeyVolume, store.KeyPlayMode, store.KeyRetroIdx, store.KeyChip8Options,
		store.KeyQueueIDs,
	)
	get := func(key string) string {
		return settings[key]
	}
	atoi := func(s string, def int) int {
		if s == "" {
			return def
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return def
		}
		return n
	}
	atof := func(s string, def float64) float64 {
		if s == "" {
			return def
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return def
		}
		return f
	}

	queueIDs := parseQueueIDs(get(store.KeyQueueIDs))

	lastTrackID := get(store.KeyLastTrackID)
	if lastTrackID == "" {
		// No previous session.  -1 marks "volume not saved" so NewApp falls
		// back to 1.0; an explicit 0 (muted) is preserved.
		return &tui.SessionState{
			Volume:       atof(get(store.KeyVolume), -1),
			PlayMode:     atoi(get(store.KeyPlayMode), 0),
			RetroIdx:     atoi(get(store.KeyRetroIdx), 0),
			Chip8Options: get(store.KeyChip8Options),
			QueueIDs:     queueIDs,
		}
	}

	return &tui.SessionState{
		LastTrackID:    lastTrackID,
		LastPositionMs: int64(atoi(get(store.KeyLastPositionMs), 0)),
		WasPlaying:     get(store.KeyWasPlaying) == store.ValWasPlayingYes,
		Volume:         atof(get(store.KeyVolume), -1),
		PlayMode:       atoi(get(store.KeyPlayMode), 0),
		RetroIdx:       atoi(get(store.KeyRetroIdx), 0),
		Chip8Options:   get(store.KeyChip8Options),
		QueueIDs:       queueIDs,
	}
}

// parseQueueIDs decodes the persisted play-queue JSON array.  Malformed or
// empty values yield nil so the queue simply starts empty.
func parseQueueIDs(raw string) []string {
	if raw == "" {
		return nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return nil
	}
	out := ids[:0]
	for _, id := range ids {
		if id != "" {
			out = append(out, id)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// parseArgs parses command-line arguments. It returns run=false with an exit
// code when the process should exit without starting the TUI (version, help
// or an invalid option). On success musicDir is the optional positional
// music directory argument (empty when absent).
type cliArgs struct {
	run                   bool
	musicDir              string
	code                  int
	exportPlaylist        string   // playlist name for --export-playlist mode
	exportOut             string   // output path for --export-out
	exportQuery           string   // query filter for --export-playlist
	absoluteExport        bool     // write absolute track paths in exported M3U files
	importPlaylist        string   // M3U path for --import-playlist mode
	importName            string   // optional playlist name for --import-name
	listPlaylists         bool     // print playlists and exit
	listPlaylistsJSON     bool     // print playlists as JSON and exit
	queuePaths            []string // audio paths to append to the persisted queue
	searchQuery           string   // print matching tracks and exit
	searchQueue           string   // append matching tracks to the queue and exit
	searchJSON            string   // print matching tracks as JSON and exit
	trackInfo             string   // track path to describe and exit
	trackInfoJSON         string   // track path to describe as JSON and exit
	stats                 bool     // print library statistics and exit
	statsJSON             bool     // print library statistics as JSON and exit
	missingFiles          bool     // report library tracks whose files are missing and exit
	missingFilesJSON      bool     // report missing files as JSON and exit
	pruneMissing          bool     // remove library tracks whose files are missing and exit
	duplicateReport       bool     // report duplicate tracks and exit
	duplicateReportJSON   bool     // report duplicate tracks as JSON and exit
	exportQueue           string   // write the saved queue as M3U and exit
	queueTracks           bool     // print the saved queue's tracks and exit
	queueJSON             bool     // print the saved queue as JSON and exit
	renamePlaylist        string   // playlist name to rename
	renameTo              string   // new name for --rename-playlist
	deletePlaylist        string   // playlist name to delete
	importQueue           string   // M3U path whose tracks are appended to the saved queue
	syncLibrary           bool     // run an incremental library sync and exit
	syncJSON              bool     // run an incremental library sync and print JSON and exit
	playlistTracks        string   // print the named playlist's tracks and exit
	playlistTracksJSON    string   // print the named playlist's tracks as JSON and exit
	playlistAdd           string   // playlist name to append --track paths to
	playlistRemove        string   // playlist name to remove --track paths from
	playlistAddSearch     string   // playlist name to append query matches to
	playlistRemoveSearch  string   // playlist name to remove query matches from
	playlistQuery         string   // query for --playlist-add-search / --playlist-remove-search
	playlistTrackPaths    []string // audio paths for --playlist-add / --playlist-remove
	history               bool     // print recently played tracks (or export with --export-out)
	topPlayed             bool     // print most played tracks (or export with --export-out)
	historyJSON           bool     // print recently played tracks as JSON and exit
	historySortField      string   // field to sort --history / --top-played output by
	historyLimit          int      // max entries printed by --history / --top-played (0 = no limit)
	sessionInfo           bool     // print the saved playback session and exit
	sessionInfoJSON       bool     // print the saved playback session as JSON and exit
	scrobbleExport        bool     // export play history as oldest-first scrobble lines
	scrobbleExportJSON    bool     // export play history as oldest-first scrobble JSON
	topPlayedJSON         bool     // print most played tracks as JSON and exit
	sortPlaylist          string   // playlist name to sort
	sortQueue             bool     // sort the persisted play queue and exit
	shufflePlaylist       string   // playlist name to shuffle
	sortBy                string   // sort field for --sort-playlist
	copyPlaylist          string   // playlist name to duplicate
	copyTo                string   // optional new name for --copy-playlist
	mergePlaylist         string   // source playlist name for --merge-playlist
	playlistDiff          string   // source playlist name for --playlist-diff
	againstPlaylist       string   // target playlist name for --playlist-diff
	diffCommon            bool     // show common tracks for --playlist-diff
	diffOnlyInTarget      bool     // show tracks only in the target playlist for --playlist-diff
	playlistDiffJSON      string   // source playlist name for --playlist-diff-json
	intoPlaylist          string   // destination playlist name for --merge-playlist
	exportAllPlaylists    bool     // export every playlist as M3U and exit
	exportDir             string   // output directory for --export-all-playlists
	importAllPlaylists    string   // directory of M3U files to import as playlists
	clearQueue            bool     // clear the persisted play queue and exit
	queueRemove           []string // track paths to remove from the persisted queue
	queuePrune            bool     // remove dangling IDs from the persisted queue
	queueMove             string   // track path to move within the persisted queue
	toIndex               int      // zero-based target index for --queue-move
	queueReverse          bool     // reverse the persisted queue order
	shuffleQueue          bool     // shuffle the persisted queue order and exit
	toIndexSet            bool     // whether --to-index was explicitly provided
	clearHistory          bool     // clear the recently-played history and exit
	clearStats            bool     // clear cumulative play statistics and exit
	lyricsOffset          string   // track path to set a lyrics offset for
	lyricsExport          string   // track path to export local lyrics for
	lyricsExportJSON      string   // track path to export local lyrics as JSON
	offsetMs              int64    // lyrics offset in milliseconds for --lyrics-offset
	clearLyricsOffsets    bool     // delete every saved lyrics offset and exit
	clearLyricsCache      bool     // delete every cached online lyrics entry and exit
	coverCacheInfo        bool     // print cover cache file count and size
	clearCoverCache       bool     // delete every cached cover-art file
	dryRun                bool     // preview the effect of a clear/unset mode without changing data
	listLyricsOffsets     bool     // print every saved lyrics offset and exit
	listLyricsOffsetsJSON bool     // print every saved lyrics offset as JSON and exit
	exportBackup          string   // write a consistent database snapshot to this path
	importBackup          string   // replace the database with this backup file
	dedupePlaylist        string   // playlist name to deduplicate
	dedupeAllPlaylists    bool     // deduplicate every playlist and exit
	getSetting            string   // setting key to print
	listSettings          bool     // print all settings as key<TAB>value lines and exit
	listSettingsJSON      bool     // print all settings as a JSON object and exit
	printPaths            bool     // print resolved data directories and exit
	printPathsJSON        bool     // print resolved data directories as JSON and exit
	completionShell       string   // shell name for --completion and exit
	completionScript      string   // generated completion script printed before opening the database
	checkDB               bool     // run database integrity check and exit
	checkDBJSON           bool     // run database integrity check and print JSON and exit
	unsetSettings         []string // setting keys to delete
	setSettings           []string // key=value pairs to write
	saveQueuePlaylist     string   // playlist name for saving the persisted queue
	queuePlaylist         string   // playlist name to append to the saved queue
	queuePlaylistNext     string   // playlist name to insert at the front of the saved queue
	createPlaylist        string   // name of a new empty playlist to create
}

// stringListFlag collects repeated string flag values in order.
type stringListFlag []string

func (f *stringListFlag) String() string { return strings.Join(*f, ",") }
func (f *stringListFlag) Set(v string) error {
	*f = append(*f, v)
	return nil
}

func parseArgsFull(args []string, out, errOut io.Writer) cliArgs {
	fs := flag.NewFlagSet("music-tui", flag.ContinueOnError)
	fs.SetOutput(errOut)
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.BoolVar(showVersion, "v", false, "print version and exit")
	showHelp := fs.Bool("help", false, "print usage and exit")
	fs.BoolVar(showHelp, "h", false, "print usage and exit")
	exportPlaylist := fs.String("export-playlist", "", "export the named playlist to M3U and exit")
	exportOut := fs.String("export-out", "", "output path for --export-playlist")
	exportQuery := fs.String("query", "", "search query for --export-playlist / --playlist-add-search / --playlist-remove-search")
	importPlaylist := fs.String("import-playlist", "", "import an M3U file as a new playlist and exit")
	importName := fs.String("import-name", "", "playlist name for --import-playlist")
	listPlaylists := fs.Bool("list-playlists", false, "print playlists (name and track count) and exit")
	listPlaylistsJSON := fs.Bool("list-playlists-json", false, "print playlists as JSON and exit")
	var queuePaths stringListFlag
	fs.Var(&queuePaths, "queue", "append an audio file to the persisted play queue and exit (repeatable)")
	search := fs.String("search", "", "print tracks matching a query and exit")
	searchQueue := fs.String("search-queue", "", "append tracks matching a query to the saved queue and exit")
	searchJSON := fs.String("search-json", "", "print tracks matching a query as JSON and exit")
	trackInfo := fs.String("track-info", "", "print the metadata of the track at a path and exit")
	trackInfoJSON := fs.String("track-info-json", "", "print the metadata of the track at a path as JSON and exit")
	stats := fs.Bool("stats", false, "print library statistics and exit")
	statsJSON := fs.Bool("stats-json", false, "print library statistics as JSON and exit")
	missingFiles := fs.Bool("missing-files", false, "report library tracks whose files are missing and exit")
	missingFilesJSON := fs.Bool("missing-files-json", false, "report library tracks whose files are missing as JSON and exit")
	pruneMissing := fs.Bool("prune-missing", false, "remove library tracks whose files are missing and exit (with --dry-run)")
	duplicateReport := fs.Bool("duplicate-report", false, "report duplicate tracks and exit")
	duplicateReportJSON := fs.Bool("duplicate-report-json", false, "report duplicate tracks as JSON and exit")
	exportQueue := fs.String("export-queue", "", "export the saved play queue to M3U and exit")
	queueTracks := fs.Bool("queue-tracks", false, "print the saved play queue's tracks and exit")
	queueJSON := fs.Bool("queue-json", false, "print the saved play queue as JSON and exit")
	renamePlaylist := fs.String("rename-playlist", "", "rename the named playlist and exit")
	renameTo := fs.String("rename-to", "", "new name for --rename-playlist")
	deletePlaylist := fs.String("delete-playlist", "", "delete the named playlist and exit")
	importQueue := fs.String("import-queue", "", "append the tracks of an M3U file to the saved queue and exit")
	syncLibrary := fs.Bool("sync", false, "sync the music library and exit")
	syncJSON := fs.Bool("sync-json", false, "sync the music library and print the result as JSON and exit")
	history := fs.Bool("history", false, "print recently played tracks and exit")
	topPlayed := fs.Bool("top-played", false, "print most played tracks and exit")
	historyJSON := fs.Bool("history-json", false, "print recently played tracks as JSON and exit")
	historySortField := fs.String("sort-by-field", "", "field to sort --history / --top-played output by (title, artist, album, format, year, duration)")
	historyLimit := fs.Int("limit", 0, "limit --history / --top-played output to the first n entries")
	sessionInfo := fs.Bool("session", false, "print the saved playback session and exit")
	sessionInfoJSON := fs.Bool("session-json", false, "print the saved playback session as JSON and exit")
	scrobbleExport := fs.Bool("scrobble-export", false, "export play history as oldest-first online-scrobbler lines and exit")
	scrobbleExportJSON := fs.Bool("scrobble-export-json", false, "export play history as oldest-first scrobble JSON and exit")
	topPlayedJSON := fs.Bool("top-played-json", false, "print most played tracks as JSON and exit")
	sortPlaylist := fs.String("sort-playlist", "", "sort the named playlist's tracks and exit")
	shufflePlaylist := fs.String("shuffle-playlist", "", "shuffle the named playlist's tracks and exit")
	sortBy := fs.String("sort-by", "", "sort field for --sort-playlist / --sort-queue")
	sortQueue := fs.Bool("sort-queue", false, "sort the saved play queue and exit (with --sort-by)")
	copyPlaylist := fs.String("copy-playlist", "", "duplicate the named playlist and exit")
	copyTo := fs.String("copy-to", "", "new name for --copy-playlist")
	mergePlaylist := fs.String("merge-playlist", "", "append the named playlist's tracks into --into-playlist and exit")
	intoPlaylist := fs.String("into-playlist", "", "destination playlist for --merge-playlist")
	playlistDiff := fs.String("playlist-diff", "", "compare the named playlist against --against-playlist and exit")
	againstPlaylist := fs.String("against-playlist", "", "playlist to compare against --playlist-diff")
	diffCommon := fs.Bool("common", false, "with --playlist-diff print tracks present in both playlists")
	diffOnlyInTarget := fs.Bool("only-in-target", false, "with --playlist-diff print tracks only in --against-playlist")
	playlistDiffJSON := fs.String("playlist-diff-json", "", "compare the named playlist against --against-playlist and exit with JSON output")
	exportAllPlaylists := fs.Bool("export-all-playlists", false, "export every playlist to M3U files and exit")
	exportDir := fs.String("export-dir", "", "output directory for --export-all-playlists")
	exportAbsolute := fs.Bool("absolute", false, "write absolute track paths in exported M3U files")
	importAllPlaylists := fs.String("import-all-playlists", "", "import every M3U file in a directory as playlists and exit")
	clearQueue := fs.Bool("clear-queue", false, "clear the saved play queue and exit")
	var queueRemove stringListFlag
	fs.Var(&queueRemove, "queue-remove", "remove a track path from the saved play queue and exit (repeatable)")
	queuePrune := fs.Bool("queue-prune", false, "remove queue IDs no longer in the library and exit")
	queueMove := fs.String("queue-move", "", "move a track path within the saved play queue and exit")
	toIndex := fs.Int("to-index", 0, "zero-based target index for --queue-move")
	queueReverse := fs.Bool("queue-reverse", false, "reverse the saved play queue and exit")
	shuffleQueue := fs.Bool("shuffle-queue", false, "shuffle the saved play queue and exit")
	clearHistory := fs.Bool("clear-history", false, "clear the recently-played history and exit")
	clearStats := fs.Bool("clear-stats", false, "clear cumulative play statistics and exit")
	lyricsOffset := fs.String("lyrics-offset", "", "set the lyrics offset for a track path and exit")
	lyricsExport := fs.String("lyrics-export", "", "print the local lyrics for a track path and exit")
	lyricsExportJSON := fs.String("lyrics-export-json", "", "print the local lyrics for a track path as JSON and exit")
	offsetMs := fs.Int64("offset-ms", 0, "lyrics offset in milliseconds for --lyrics-offset")
	clearLyricsOffsets := fs.Bool("clear-lyrics-offsets", false, "clear every saved lyrics offset and exit")
	clearLyricsCache := fs.Bool("clear-lyrics-cache", false, "clear every cached online lyrics entry and exit")
	coverCacheInfo := fs.Bool("cover-cache-info", false, "print cover cache file count and size and exit")
	clearCoverCache := fs.Bool("clear-cover-cache", false, "clear every cached cover-art file and exit")
	dryRun := fs.Bool("dry-run", false, "with a clear or --unset-setting mode print what would change and exit")
	listLyricsOffsets := fs.Bool("list-lyrics-offsets", false, "print every saved lyrics offset and exit")
	listLyricsOffsetsJSON := fs.Bool("list-lyrics-offsets-json", false, "print every saved lyrics offset as JSON and exit")
	exportBackup := fs.String("export-backup", "", "write a consistent database snapshot to a path and exit")
	importBackup := fs.String("import-backup", "", "replace the database with a backup file and exit")
	dedupePlaylist := fs.String("dedupe-playlist", "", "remove duplicate tracks from the named playlist and exit")
	dedupeAllPlaylists := fs.Bool("dedupe-all-playlists", false, "remove duplicate tracks from every playlist and exit")
	getSetting := fs.String("get-setting", "", "print the value of a setting and exit")
	listSettings := fs.Bool("list-settings", false, "print all settings as key<TAB>value lines and exit")
	listSettingsJSON := fs.Bool("list-settings-json", false, "print all settings as a JSON object and exit")
	printPaths := fs.Bool("paths", false, "print resolved data, database and cache paths and exit")
	printPathsJSON := fs.Bool("paths-json", false, "print resolved data, database and cache paths as JSON and exit")
	completion := fs.String("completion", "", "print a shell completion script (bash, zsh or fish) and exit")
	checkDB := fs.Bool("check-db", false, "check database integrity and exit")
	checkDBJSON := fs.Bool("check-db-json", false, "check database integrity and print JSON and exit")
	var unsetSettings stringListFlag
	fs.Var(&unsetSettings, "unset-setting", "delete a setting key and exit (repeatable)")
	saveQueuePlaylist := fs.String("save-queue-playlist", "", "save the persisted queue as a new playlist and exit")
	queuePlaylist := fs.String("queue-playlist", "", "append the named playlist to the saved queue and exit")
	queuePlaylistNext := fs.String("queue-playlist-next", "", "insert the named playlist at the front of the saved queue and exit")
	createPlaylist := fs.String("create-playlist", "", "create an empty playlist and exit")
	var setSettings stringListFlag
	fs.Var(&setSettings, "set-setting", "write a setting as key=value and exit (repeatable)")
	playlistTracks := fs.String("playlist-tracks", "", "print the named playlist's tracks and exit")
	playlistTracksJSON := fs.String("playlist-tracks-json", "", "print the named playlist's tracks as JSON and exit")
	playlistAdd := fs.String("playlist-add", "", "append --track paths to the named playlist and exit")
	playlistRemove := fs.String("playlist-remove", "", "remove --track paths from the named playlist and exit")
	playlistAddSearch := fs.String("playlist-add-search", "", "append tracks matching --query to the named playlist and exit")
	playlistRemoveSearch := fs.String("playlist-remove-search", "", "remove tracks matching --query from the named playlist and exit")
	var playlistTrackPaths stringListFlag
	fs.Var(&playlistTrackPaths, "track", "audio file for --playlist-add / --playlist-remove (repeatable)")
	fs.Usage = func() {
		usage := "Usage: music-tui [music-dir]\n\n" +
			"Options:\n" +
			"  General:\n" +
			"    -h, --help                     print this help and exit\n" +
			"    -v, --version                  print version and exit\n" +
			"    --paths                        print resolved data, database and cache paths and exit\n" +
			"    --paths-json                   print resolved data, database and cache paths as JSON and exit\n" +
			"    --dry-run                      preview a write mode (clear, delete, sort, dedupe, queue, playlist...) without changing data\n" +
			"    --completion <shell>           print a shell completion script (bash, zsh or fish) and exit\n" +
			"  Library:\n" +
			"    --sync                         sync the music library and exit\n" +
			"    --sync-json                    sync the music library and print JSON and exit\n" +
			"    --search <query>               print tracks matching the TUI search query and exit\n" +
			"    --search-queue <query>         append matching tracks to the saved queue and exit\n" +
			"    --search-json <query>          print tracks matching a query as JSON and exit\n" +
			"    --track-info <path>            print the metadata of the track at a path and exit\n" +
			"    --track-info-json <path>       print the metadata of the track at a path as JSON and exit\n" +
			"    --stats                        print library statistics and exit\n" +
			"    --stats-json                   print library statistics as JSON and exit\n" +
			"    --missing-files                print library tracks whose files are missing and exit\n" +
			"    --missing-files-json           print library tracks whose files are missing as JSON and exit\n" +
			"    --prune-missing                remove library tracks whose files are missing and exit\n" +
			"    --duplicate-report             print duplicate tracks grouped by artist/album/title and exit\n" +
			"    --duplicate-report-json        print duplicate tracks grouped by artist/album/title as JSON and exit\n" +
			"  Playlists:\n" +
			"    --export-playlist <name>       export the named playlist to M3U and exit\n" +
			"    --export-out <path>            output path for --export-playlist or --search\n" +
			"    --absolute                     write absolute track paths in exported M3U files\n" +
			"    --import-playlist <path>       import an M3U file as a new playlist and exit\n" +
			"    --import-name <name>           playlist name for --import-playlist\n" +
			"    --list-playlists               print playlists (name and track count) and exit\n" +
			"    --list-playlists-json          print playlists as JSON and exit\n" +
			"    --playlist-tracks <name>       print the named playlist's tracks and exit\n" +
			"    --playlist-tracks-json <name>  print the named playlist's tracks as JSON and exit\n" +
			"    --rename-playlist <name>       rename the named playlist and exit\n" +
			"    --rename-to <name>             new name for --rename-playlist\n" +
			"    --delete-playlist <name>       delete the named playlist and exit\n" +
			"    --playlist-add <name>          append --track paths to the named playlist and exit\n" +
			"    --playlist-remove <name>       remove --track paths from the named playlist and exit\n" +
			"    --playlist-add-search <name>   append tracks matching --query to the named playlist and exit\n" +
			"    --playlist-remove-search <name> remove tracks matching --query from the named playlist and exit\n" +
			"    --query <query>                search query for --export-playlist / --playlist-add-search / --playlist-remove-search\n" +
			"    --track <path>                 audio file for --playlist-add / --playlist-remove / --create-playlist (repeatable)\n" +
			"    --sort-playlist <name>         sort the named playlist's tracks and exit\n" +
			"    --shuffle-playlist <name>      shuffle the named playlist's tracks and exit\n" +
			"    --sort-by <field>              sort field for --sort-playlist / --sort-queue (title, album, year, duration, format, added, artist_album)\n" +
			"    --copy-playlist <name>         duplicate the named playlist and exit\n" +
			"    --copy-to <name>               new name for --copy-playlist\n" +
			"    --merge-playlist <name>        append the named playlist's tracks into --into-playlist and exit\n" +
			"    --playlist-diff <name>         compare the named playlist against --against-playlist and exit\n" +
			"    --against-playlist <name>      playlist to compare against --playlist-diff\n" +
			"    --common                       with --playlist-diff print common tracks\n" +
			"    --only-in-target               with --playlist-diff print tracks only in --against-playlist\n" +
			"    --playlist-diff-json <name>    compare the named playlist against --against-playlist as JSON and exit\n" +
			"    --into-playlist <name>         destination playlist for --merge-playlist\n" +
			"    --export-all-playlists         export every playlist to M3U files and exit\n" +
			"    --export-dir <dir>             output directory for --export-all-playlists\n" +
			"    --import-all-playlists <dir>   import every M3U file in a directory as playlists and exit\n" +
			"    --dedupe-playlist <name>       remove duplicate tracks from the named playlist and exit\n" +
			"    --dedupe-all-playlists         remove duplicate tracks from every playlist and exit\n" +
			"    --create-playlist <name>       create an empty playlist and exit\n" +
			"    --save-queue-playlist <name>   save the persisted queue as a new playlist and exit\n" +
			"  Play queue:\n" +
			"    --queue <path>                 append an audio file to the saved queue (repeatable)\n" +
			"    --export-queue <path>          export the saved play queue to M3U and exit\n" +
			"    --queue-tracks                 print the saved play queue's tracks and exit\n" +
			"    --queue-json                   print the saved play queue as JSON and exit\n" +
			"    --import-queue <path>          append the tracks of an M3U file to the saved queue and exit\n" +
			"    --queue-remove <path>          remove a track path from the saved play queue (repeatable)\n" +
			"    --queue-prune                  remove queue IDs no longer in the library and exit\n" +
			"    --queue-move <path>            move a track path within the saved queue (with --to-index)\n" +
			"    --to-index <n>                 zero-based target index for --queue-move\n" +
			"    --queue-reverse                reverse the saved play queue and exit\n" +
			"    --shuffle-queue                shuffle the saved play queue and exit\n" +
			"    --queue-playlist <name>        append the named playlist to the saved queue and exit\n" +
			"    --queue-playlist-next <name>   insert the named playlist at the front of the saved queue and exit\n" +
			"    --sort-queue                   sort the saved play queue by --sort-by and exit\n" +
			"    --clear-queue                  clear the saved play queue and exit\n" +
			"  History & stats:\n" +
			"    --history                      print recently played tracks and exit\n" +
			"    --history-json                 print recently played tracks as JSON and exit\n" +
			"    --top-played                   print most played tracks and exit\n" +
			"    --top-played-json              print most played tracks as JSON and exit\n" +
			"    --sort-by-field <field>        sort --history / --top-played by title, artist, album, format, year or duration\n" +
			"    --limit <n>                    limit --history / --top-played output to the first n entries\n" +
			"    --clear-history                clear the recently-played history and exit\n" +
			"    --clear-stats                  clear cumulative play statistics and exit\n" +
			"    --session                      print the saved playback session and exit\n" +
			"    --session-json                 print the saved playback session as JSON and exit\n" +
			"    --scrobble-export              export play history as oldest-first scrobble lines and exit\n" +
			"    --scrobble-export-json         export play history as oldest-first scrobble JSON and exit\n" +
			"  Settings & data:\n" +
			"    --lyrics-offset <path>         set the lyrics offset for a track path and exit\n" +
			"    --lyrics-export <path>         print the local lyrics for a track path and exit\n" +
			"    --lyrics-export-json <path>    print the local lyrics for a track path as JSON and exit\n" +
			"    --offset-ms <ms>               lyrics offset in milliseconds for --lyrics-offset\n" +
			"    --clear-lyrics-offsets         clear every saved lyrics offset and exit\n" +
			"    --clear-lyrics-cache           clear every cached online lyrics entry and exit\n" +
			"    --cover-cache-info             print cover cache file count and size and exit\n" +
			"    --clear-cover-cache            clear every cached cover-art file and exit\n" +
			"    --list-lyrics-offsets          print every saved lyrics offset and exit\n" +
			"    --list-lyrics-offsets-json     print every saved lyrics offset as JSON and exit\n" +
			"    --get-setting <key>            print the value of a setting and exit\n" +
			"    --set-setting <key>=<val>      write a setting and exit (repeatable)\n" +
			"    --list-settings                print all settings as key<TAB>value lines and exit\n" +
			"    --list-settings-json           print all settings as a JSON object and exit\n" +
			"    --unset-setting <key>          delete a setting and exit (repeatable)\n" +
			"    --export-backup <path>         write a consistent database snapshot to a path and exit\n" +
			"    --check-db                     run a SQLite integrity check and exit\n" +
			"    --check-db-json                run a SQLite integrity check and print JSON and exit\n" +
			"    --import-backup <path>         replace the database with a backup file and exit\n"
		_, _ = io.WriteString(out, usage)
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return cliArgs{code: 0}
		}
		return cliArgs{code: 2}
	}
	if *showHelp {
		fs.Usage()
		return cliArgs{code: 0}
	}
	if *showVersion {
		_, _ = fmt.Fprintf(out, "music-tui %s\n", resolveVersion())
		return cliArgs{code: 0}
	}
	if flagProvided(fs, "completion") {
		otherMode := false
		fs.Visit(func(f *flag.Flag) {
			if f.Name != "completion" {
				otherMode = true
			}
		})
		if otherMode {
			_, _ = fmt.Fprintf(errOut, "music-tui: --completion cannot be combined with other modes\n")
			return cliArgs{code: 2}
		}
		if strings.TrimSpace(*completion) == "" {
			_, _ = fmt.Fprintf(errOut, "music-tui: --completion requires a shell name (bash, zsh or fish)\n")
			return cliArgs{code: 2}
		}
		var names []string
		fs.VisitAll(func(f *flag.Flag) {
			// Skip short-only aliases (h, v).
			if len(f.Name) < 2 {
				return
			}
			names = append(names, f.Name)
		})
		script, err := completionScript(*completion, names)
		if err != nil {
			_, _ = fmt.Fprintf(errOut, "music-tui: %v\n", err)
			return cliArgs{code: 2}
		}
		return cliArgs{run: true, code: 0, completionShell: *completion, completionScript: script}
	}
	searchProvided := flagProvided(fs, "search")
	exportPlaylistSet := flagProvided(fs, "export-playlist")
	if flagProvided(fs, "export-out") && strings.TrimSpace(*exportOut) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-out requires a path\n")
		return cliArgs{code: 2}
	}
	historySet := flagProvided(fs, "history")
	topPlayedSet := flagProvided(fs, "top-played")
	historyJSONSet := flagProvided(fs, "history-json")
	topPlayedJSONSet := flagProvided(fs, "top-played-json")
	historySortFieldSet := flagProvided(fs, "sort-by-field")
	historyLimitSet := flagProvided(fs, "limit")
	sessionInfoSet := flagProvided(fs, "session")
	sessionInfoJSONSet := flagProvided(fs, "session-json")
	scrobbleExportSet := flagProvided(fs, "scrobble-export")
	scrobbleExportJSONSet := flagProvided(fs, "scrobble-export-json")
	if *exportOut != "" && *exportPlaylist == "" && !searchProvided && !historySet && !topPlayedSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-out requires --export-playlist, --search, --history or --top-played\n")
		return cliArgs{code: 2}
	}
	if historySet && topPlayedSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --history cannot be combined with --top-played\n")
		return cliArgs{code: 2}
	}
	if historySortFieldSet {
		if !historySet && !topPlayedSet && !historyJSONSet && !topPlayedJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by-field requires --history, --history-json, --top-played or --top-played-json\n")
			return cliArgs{code: 2}
		}
		if !validHistorySortField(*historySortField) {
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by-field must be one of title, artist, album, format, year or duration\n")
			return cliArgs{code: 2}
		}
	}
	if historyLimitSet {
		if !historySet && !topPlayedSet && !historyJSONSet && !topPlayedJSONSet {
			_, _ = fmt.Fprintf(errOut, "music-tui: --limit requires --history, --history-json, --top-played or --top-played-json\n")
			return cliArgs{code: 2}
		}
		if *historyLimit <= 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --limit must be a positive number\n")
			return cliArgs{code: 2}
		}
	}
	sortPlaylistSet := flagProvided(fs, "sort-playlist")
	shufflePlaylistSet := flagProvided(fs, "shuffle-playlist")
	sortBySet := flagProvided(fs, "sort-by")
	sortQueueSet := flagProvided(fs, "sort-queue")
	copyPlaylistSet := flagProvided(fs, "copy-playlist")
	copyToSet := flagProvided(fs, "copy-to")
	if shufflePlaylistSet && strings.TrimSpace(*shufflePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && strings.TrimSpace(*sortPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && sortQueueSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist cannot be combined with --sort-queue\n")
		return cliArgs{code: 2}
	}
	if sortPlaylistSet && !sortBySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist requires --sort-by\n")
		return cliArgs{code: 2}
	}
	if sortQueueSet && !sortBySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-queue requires --sort-by\n")
		return cliArgs{code: 2}
	}
	if sortBySet && !sortPlaylistSet && !sortQueueSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --sort-by requires --sort-playlist or --sort-queue\n")
		return cliArgs{code: 2}
	}
	if sortBySet && !validSortByField(strings.TrimSpace(*sortBy)) {
		_, _ = fmt.Fprintf(errOut, "music-tui: unknown --sort-by field: %s\n", *sortBy)
		return cliArgs{code: 2}
	}
	if copyPlaylistSet && strings.TrimSpace(*copyPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if copyToSet && !copyPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-to requires --copy-playlist\n")
		return cliArgs{code: 2}
	}
	if copyToSet && strings.TrimSpace(*copyTo) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --copy-to requires a non-empty name\n")
		return cliArgs{code: 2}
	}
	mergeSet := flagProvided(fs, "merge-playlist")
	playlistDiffSet := flagProvided(fs, "playlist-diff")
	playlistDiffJSONSet := flagProvided(fs, "playlist-diff-json")
	againstPlaylistSet := flagProvided(fs, "against-playlist")
	diffCommonSet := flagProvided(fs, "common")
	diffOnlyInTargetSet := flagProvided(fs, "only-in-target")
	intoSet := flagProvided(fs, "into-playlist")
	if mergeSet && strings.TrimSpace(*mergePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist requires a source playlist name\n")
		return cliArgs{code: 2}
	}
	if mergeSet != intoSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist requires --into-playlist\n")
		return cliArgs{code: 2}
	}
	if intoSet && strings.TrimSpace(*intoPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --into-playlist requires a destination playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffSet && strings.TrimSpace(*playlistDiff) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffJSONSet && strings.TrimSpace(*playlistDiffJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff-json requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistDiffSet && playlistDiffJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff cannot be combined with --playlist-diff-json\n")
		return cliArgs{code: 2}
	}
	diffSet := playlistDiffSet || playlistDiffJSONSet
	if diffSet != againstPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff and --playlist-diff-json require --against-playlist\n")
		return cliArgs{code: 2}
	}
	if againstPlaylistSet && strings.TrimSpace(*againstPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --against-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (diffCommonSet || diffOnlyInTargetSet) && !diffSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --common/--only-in-target require --playlist-diff or --playlist-diff-json\n")
		return cliArgs{code: 2}
	}
	if diffCommonSet && diffOnlyInTargetSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --common cannot be combined with --only-in-target\n")
		return cliArgs{code: 2}
	}
	if mergeSet && strings.EqualFold(strings.TrimSpace(*mergePlaylist), strings.TrimSpace(*intoPlaylist)) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist and --into-playlist must differ\n")
		return cliArgs{code: 2}
	}
	exportAllSet := flagProvided(fs, "export-all-playlists")
	exportDirSet := flagProvided(fs, "export-dir")
	if exportDirSet && !exportAllSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-dir requires --export-all-playlists\n")
		return cliArgs{code: 2}
	}
	if exportDirSet && strings.TrimSpace(*exportDir) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-dir requires a non-empty path\n")
		return cliArgs{code: 2}
	}
	clearQueueSet := flagProvided(fs, "clear-queue")
	queueRemoveSet := flagProvided(fs, "queue-remove")
	queuePruneSet := flagProvided(fs, "queue-prune")
	queueMoveSet := flagProvided(fs, "queue-move")
	toIndexSet := flagProvided(fs, "to-index")
	queueReverseSet := flagProvided(fs, "queue-reverse")
	shuffleQueueSet := flagProvided(fs, "shuffle-queue")
	lyricsOffsetSet := flagProvided(fs, "lyrics-offset")
	lyricsExportSet := flagProvided(fs, "lyrics-export")
	lyricsExportJSONSet := flagProvided(fs, "lyrics-export-json")
	offsetMsSet := flagProvided(fs, "offset-ms")
	clearLyricsOffsetsSet := flagProvided(fs, "clear-lyrics-offsets")
	clearLyricsCacheSet := flagProvided(fs, "clear-lyrics-cache")
	coverCacheInfoSet := flagProvided(fs, "cover-cache-info")
	clearCoverCacheSet := flagProvided(fs, "clear-cover-cache")
	dryRunSet := flagProvided(fs, "dry-run")
	listLyricsOffsetsSet := flagProvided(fs, "list-lyrics-offsets")
	listLyricsOffsetsJSONSet := flagProvided(fs, "list-lyrics-offsets-json")
	createPlaylistSet := flagProvided(fs, "create-playlist")
	if createPlaylistSet && strings.TrimSpace(*createPlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --create-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	saveQueuePlaylistSet := flagProvided(fs, "save-queue-playlist")
	queuePlaylistSet := flagProvided(fs, "queue-playlist")
	queuePlaylistNextSet := flagProvided(fs, "queue-playlist-next")
	if queueRemoveSet {
		if len(queueRemove) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove requires a track path\n")
			return cliArgs{code: 2}
		}
		for _, path := range queueRemove {
			if strings.TrimSpace(path) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove requires a non-empty path\n")
				return cliArgs{code: 2}
			}
		}
	}
	if queueMoveSet && strings.TrimSpace(*queueMove) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move requires a track path\n")
		return cliArgs{code: 2}
	}
	if queueMoveSet != toIndexSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move requires --to-index\n")
		return cliArgs{code: 2}
	}
	if toIndexSet && *toIndex < 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --to-index must not be negative\n")
		return cliArgs{code: 2}
	}
	if queuePlaylistSet && strings.TrimSpace(*queuePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if queuePlaylistNextSet && strings.TrimSpace(*queuePlaylistNext) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-next requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if saveQueuePlaylistSet && strings.TrimSpace(*saveQueuePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --save-queue-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	getSettingSet := flagProvided(fs, "get-setting")
	listSettingsSet := flagProvided(fs, "list-settings")
	listSettingsJSONSet := flagProvided(fs, "list-settings-json")
	printPathsSet := flagProvided(fs, "paths")
	printPathsJSONSet := flagProvided(fs, "paths-json")
	completionSet := flagProvided(fs, "completion")
	checkDBSet := flagProvided(fs, "check-db")
	checkDBJSONSet := flagProvided(fs, "check-db-json")
	unsetSettingsSet := flagProvided(fs, "unset-setting")
	setSettingsSet := flagProvided(fs, "set-setting")
	if getSettingSet && strings.TrimSpace(*getSetting) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --get-setting requires a key\n")
		return cliArgs{code: 2}
	}
	if unsetSettingsSet {
		if len(unsetSettings) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting requires a key\n")
			return cliArgs{code: 2}
		}
		for _, key := range unsetSettings {
			if strings.TrimSpace(key) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting requires a non-empty key\n")
				return cliArgs{code: 2}
			}
		}
	}
	if setSettingsSet {
		if len(setSettings) == 0 {
			_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting requires key=value\n")
			return cliArgs{code: 2}
		}
		for _, pair := range setSettings {
			eq := strings.IndexByte(pair, '=')
			if eq < 0 || strings.TrimSpace(pair[:eq]) == "" {
				_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting requires key=value, got %q\n", pair)
				return cliArgs{code: 2}
			}
		}
	}
	dedupePlaylistSet := flagProvided(fs, "dedupe-playlist")
	dedupeAllPlaylistsSet := flagProvided(fs, "dedupe-all-playlists")
	if dedupePlaylistSet && strings.TrimSpace(*dedupePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	exportBackupSet := flagProvided(fs, "export-backup")
	importBackupSet := flagProvided(fs, "import-backup")
	if exportBackupSet && strings.TrimSpace(*exportBackup) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-backup requires a path\n")
		return cliArgs{code: 2}
	}
	if importBackupSet && strings.TrimSpace(*importBackup) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-backup requires a path\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetSet && strings.TrimSpace(*lyricsOffset) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset requires a track path\n")
		return cliArgs{code: 2}
	}
	if lyricsExportSet && strings.TrimSpace(*lyricsExport) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export requires a track path\n")
		return cliArgs{code: 2}
	}
	if lyricsExportJSONSet && strings.TrimSpace(*lyricsExportJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export-json requires a track path\n")
		return cliArgs{code: 2}
	}
	if offsetMsSet && !lyricsOffsetSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --offset-ms requires --lyrics-offset\n")
		return cliArgs{code: 2}
	}
	if lyricsOffsetSet && !offsetMsSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset requires --offset-ms\n")
		return cliArgs{code: 2}
	}
	clearHistorySet := flagProvided(fs, "clear-history")
	clearStatsSet := flagProvided(fs, "clear-stats")
	importAllSet := flagProvided(fs, "import-all-playlists")
	if importAllSet && strings.TrimSpace(*importAllPlaylists) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-all-playlists requires a directory\n")
		return cliArgs{code: 2}
	}
	if *importName != "" && *importPlaylist == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-name requires --import-playlist\n")
		return cliArgs{code: 2}
	}
	listPlaylistsJSONSet := flagProvided(fs, "list-playlists-json")
	if *listPlaylists && (*exportPlaylist != "" || *importPlaylist != "") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if *listPlaylists && listPlaylistsJSONSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists-json cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if len(queuePaths) > 0 && (*exportPlaylist != "" || *importPlaylist != "" || *listPlaylists) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --queue cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	searchSet := flagProvided(fs, "search")
	trackInfoSet := flagProvided(fs, "track-info")
	trackInfoJSONSet := flagProvided(fs, "track-info-json")
	searchQueueSet := flagProvided(fs, "search-queue")
	searchJSONSet := flagProvided(fs, "search-json")
	statsSet := flagProvided(fs, "stats")
	statsJSONSet := flagProvided(fs, "stats-json")
	missingFilesSet := flagProvided(fs, "missing-files")
	missingFilesJSONSet := flagProvided(fs, "missing-files-json")
	pruneMissingSet := flagProvided(fs, "prune-missing")
	duplicateReportSet := flagProvided(fs, "duplicate-report")
	duplicateReportJSONSet := flagProvided(fs, "duplicate-report-json")
	exportQueueSet := flagProvided(fs, "export-queue")
	queueTracksSet := flagProvided(fs, "queue-tracks")
	queueJSONSet := flagProvided(fs, "queue-json")
	renameSet := flagProvided(fs, "rename-playlist")
	renameToSet := flagProvided(fs, "rename-to")
	deleteSet := flagProvided(fs, "delete-playlist")
	importQueueSet := flagProvided(fs, "import-queue")
	syncSet := flagProvided(fs, "sync")
	syncJSONSet := flagProvided(fs, "sync-json")
	playlistTracksSet := flagProvided(fs, "playlist-tracks")
	playlistTracksJSONSet := flagProvided(fs, "playlist-tracks-json")
	playlistAddSet := flagProvided(fs, "playlist-add")
	playlistRemoveSet := flagProvided(fs, "playlist-remove")
	playlistAddSearchSet := flagProvided(fs, "playlist-add-search")
	playlistRemoveSearchSet := flagProvided(fs, "playlist-remove-search")
	playlistQuerySet := flagProvided(fs, "query")
	trackSet := flagProvided(fs, "track")
	if playlistTracksSet && strings.TrimSpace(*playlistTracks) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistTracksSet && (playlistAddSet || playlistRemoveSet || trackSet) {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks cannot be combined with other modes\n")
		return cliArgs{code: 2}
	}
	if playlistTracksJSONSet && strings.TrimSpace(*playlistTracksJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks-json requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistAddSet && playlistRemoveSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add cannot be combined with --playlist-remove\n")
		return cliArgs{code: 2}
	}
	if playlistAddSearchSet && playlistRemoveSearchSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search cannot be combined with --playlist-remove-search\n")
		return cliArgs{code: 2}
	}
	if playlistAddSearchSet && strings.TrimSpace(*playlistAddSearch) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistRemoveSearchSet && strings.TrimSpace(*playlistRemoveSearch) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove-search requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (playlistAddSearchSet || playlistRemoveSearchSet) && !playlistQuerySet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search and --playlist-remove-search require --query\n")
		return cliArgs{code: 2}
	}
	if playlistQuerySet && !playlistAddSearchSet && !playlistRemoveSearchSet && !exportPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --query requires --export-playlist, --playlist-add-search or --playlist-remove-search\n")
		return cliArgs{code: 2}
	}
	if playlistQuerySet && strings.TrimSpace(*exportQuery) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --query requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if flagProvided(fs, "absolute") {
		m3uMode := *exportPlaylist != "" || (searchProvided && strings.TrimSpace(*exportOut) != "") ||
			(historySet && strings.TrimSpace(*exportOut) != "") || (topPlayedSet && strings.TrimSpace(*exportOut) != "") ||
			exportQueueSet || exportAllSet
		if !m3uMode {
			_, _ = fmt.Fprintf(errOut, "music-tui: --absolute requires an M3U export mode (--export-playlist, --search with --export-out, --history with --export-out, --top-played with --export-out, --export-queue or --export-all-playlists)\n")
			return cliArgs{code: 2}
		}
	}
	if playlistAddSet && strings.TrimSpace(*playlistAdd) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if playlistRemoveSet && strings.TrimSpace(*playlistRemove) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if (playlistAddSet || playlistRemoveSet) && len(playlistTrackPaths) == 0 {
		_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add/--playlist-remove require at least one --track\n")
		return cliArgs{code: 2}
	}
	if trackSet && !playlistAddSet && !playlistRemoveSet && !createPlaylistSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track requires --playlist-add, --playlist-remove or --create-playlist\n")
		return cliArgs{code: 2}
	}
	if importQueueSet && strings.TrimSpace(*importQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue requires a path\n")
		return cliArgs{code: 2}
	}
	if renameToSet && !renameSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rename-to requires --rename-playlist\n")
		return cliArgs{code: 2}
	}
	if renameSet && (strings.TrimSpace(*renamePlaylist) == "" || strings.TrimSpace(*renameTo) == "") {
		_, _ = fmt.Fprintf(errOut, "music-tui: --rename-playlist requires non-empty names\n")
		return cliArgs{code: 2}
	}
	if deleteSet && strings.TrimSpace(*deletePlaylist) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --delete-playlist requires a playlist name\n")
		return cliArgs{code: 2}
	}
	if trackInfoSet && strings.TrimSpace(*trackInfo) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track-info requires a track path\n")
		return cliArgs{code: 2}
	}
	if trackInfoJSONSet && strings.TrimSpace(*trackInfoJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --track-info-json requires a track path\n")
		return cliArgs{code: 2}
	}
	if searchSet && strings.TrimSpace(*search) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if searchQueueSet && strings.TrimSpace(*searchQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search-queue requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if searchJSONSet && strings.TrimSpace(*searchJSON) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --search-json requires a non-empty query\n")
		return cliArgs{code: 2}
	}
	if exportQueueSet && strings.TrimSpace(*exportQueue) == "" {
		_, _ = fmt.Fprintf(errOut, "music-tui: --export-queue requires a path\n")
		return cliArgs{code: 2}
	}
	if dryRunSet && !clearQueueSet && !clearHistorySet && !clearStatsSet && !clearLyricsOffsetsSet && !clearLyricsCacheSet && !unsetSettingsSet && !pruneMissingSet &&
		!clearCoverCacheSet && !deleteSet && !queueRemoveSet && !queuePruneSet && !playlistAddSet && !playlistRemoveSet &&
		!sortPlaylistSet && !shufflePlaylistSet && !copyPlaylistSet && !mergeSet && !renameSet &&
		!dedupePlaylistSet && !dedupeAllPlaylistsSet && !queuePlaylistSet && !queuePlaylistNextSet &&
		!queueMoveSet && !queueReverseSet && !shuffleQueueSet && !sortQueueSet && !playlistAddSearchSet && !playlistRemoveSearchSet {
		_, _ = fmt.Fprintf(errOut, "music-tui: --dry-run requires a supported write mode (clear, unset, delete, sort, shuffle, copy, merge, rename, dedupe, queue or playlist mutation)\n")
		return cliArgs{code: 2}
	}
	modeCount := 0
	for _, set := range []bool{searchSet, searchQueueSet, searchJSONSet, trackInfoSet, trackInfoJSONSet, statsSet, statsJSONSet, listPlaylistsJSONSet, exportQueueSet, queueTracksSet, queueJSONSet, renameSet, deleteSet, importQueueSet, syncSet, syncJSONSet, playlistTracksSet, playlistTracksJSONSet, playlistAddSet, playlistRemoveSet, playlistAddSearchSet, playlistRemoveSearchSet, historySet, topPlayedSet, historyJSONSet, topPlayedJSONSet, missingFilesSet, missingFilesJSONSet, pruneMissingSet, duplicateReportSet, duplicateReportJSONSet, sessionInfoSet, sessionInfoJSONSet, scrobbleExportSet, scrobbleExportJSONSet, sortPlaylistSet, sortQueueSet, shufflePlaylistSet, copyPlaylistSet, mergeSet, playlistDiffSet, playlistDiffJSONSet, exportAllSet, importAllSet, clearQueueSet, queueRemoveSet, queuePruneSet, queueMoveSet, queueReverseSet, shuffleQueueSet, clearHistorySet, clearStatsSet, lyricsOffsetSet, lyricsExportSet, lyricsExportJSONSet, clearLyricsOffsetsSet, clearLyricsCacheSet, listLyricsOffsetsSet, listLyricsOffsetsJSONSet, coverCacheInfoSet, clearCoverCacheSet, exportBackupSet, importBackupSet, dedupePlaylistSet, dedupeAllPlaylistsSet, getSettingSet, setSettingsSet, listSettingsSet, listSettingsJSONSet, printPathsSet, printPathsJSONSet, completionSet, checkDBSet, checkDBJSONSet, unsetSettingsSet, saveQueuePlaylistSet, queuePlaylistSet, queuePlaylistNextSet, createPlaylistSet} {
		if set {
			modeCount++
		}
	}
	// Count the legacy modes once so any pairing of two one-shot modes fails.
	// --export-out is not a mode of its own: it modifies --export-playlist or
	// --search (search export), so it is excluded here.
	legacyCount := 0
	if *exportPlaylist != "" {
		legacyCount++
	}
	if *importPlaylist != "" || *importName != "" {
		legacyCount++
	}
	if *listPlaylists {
		legacyCount++
	}
	if len(queuePaths) > 0 {
		legacyCount++
	}
	if modeCount+legacyCount > 1 {
		switch {
		case searchSet || searchQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --search cannot be combined with other modes\n")
		case searchJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --search-json cannot be combined with other modes\n")
		case trackInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --track-info cannot be combined with other modes\n")
		case trackInfoJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --track-info-json cannot be combined with other modes\n")
		case statsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --stats cannot be combined with other modes\n")
		case statsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --stats-json cannot be combined with other modes\n")
		case missingFilesSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --missing-files cannot be combined with other modes\n")
		case missingFilesJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --missing-files-json cannot be combined with other modes\n")
		case pruneMissingSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --prune-missing cannot be combined with other modes\n")
		case duplicateReportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report cannot be combined with other modes\n")
		case duplicateReportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --duplicate-report-json cannot be combined with other modes\n")
		case sessionInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --session cannot be combined with other modes\n")
		case sessionInfoJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --session-json cannot be combined with other modes\n")
		case scrobbleExportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --scrobble-export cannot be combined with other modes\n")
		case scrobbleExportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --scrobble-export-json cannot be combined with other modes\n")
		case listPlaylistsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-playlists-json cannot be combined with other modes\n")
		case exportQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-queue cannot be combined with other modes\n")
		case queueTracksSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-tracks cannot be combined with other modes\n")
		case queueJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-json cannot be combined with other modes\n")
		case renameSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --rename-playlist cannot be combined with other modes\n")
		case deleteSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --delete-playlist cannot be combined with other modes\n")
		case importQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-queue cannot be combined with other modes\n")
		case syncSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sync cannot be combined with other modes\n")
		case syncJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sync-json cannot be combined with other modes\n")
		case playlistTracksSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks cannot be combined with other modes\n")
		case playlistTracksJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-tracks-json cannot be combined with other modes\n")
		case playlistAddSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add cannot be combined with other modes\n")
		case playlistRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove cannot be combined with other modes\n")
		case playlistAddSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-add-search cannot be combined with other modes\n")
		case playlistRemoveSearchSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-remove-search cannot be combined with other modes\n")
		case historySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --history cannot be combined with other modes\n")
		case topPlayedSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --top-played cannot be combined with other modes\n")
		case historyJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --history-json cannot be combined with other modes\n")
		case topPlayedJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --top-played-json cannot be combined with other modes\n")
		case sortPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --sort-playlist cannot be combined with other modes\n")
		case shufflePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-playlist cannot be combined with other modes\n")
		case copyPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --copy-playlist cannot be combined with other modes\n")
		case mergeSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --merge-playlist cannot be combined with other modes\n")
		case playlistDiffSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff cannot be combined with other modes\n")
		case playlistDiffJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --playlist-diff-json cannot be combined with other modes\n")
		case exportAllSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-all-playlists cannot be combined with other modes\n")
		case importAllSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-all-playlists cannot be combined with other modes\n")
		case clearQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-queue cannot be combined with other modes\n")
		case queueRemoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-remove cannot be combined with other modes\n")
		case queuePruneSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-prune cannot be combined with other modes\n")
		case queueMoveSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-move cannot be combined with other modes\n")
		case queueReverseSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-reverse cannot be combined with other modes\n")
		case shuffleQueueSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --shuffle-queue cannot be combined with other modes\n")
		case clearHistorySet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-history cannot be combined with other modes\n")
		case clearStatsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-stats cannot be combined with other modes\n")
		case lyricsOffsetSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-offset cannot be combined with other modes\n")
		case lyricsExportSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export cannot be combined with other modes\n")
		case lyricsExportJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --lyrics-export-json cannot be combined with other modes\n")
		case clearLyricsOffsetsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-lyrics-offsets cannot be combined with other modes\n")
		case clearLyricsCacheSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-lyrics-cache cannot be combined with other modes\n")
		case coverCacheInfoSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --cover-cache-info cannot be combined with other modes\n")
		case clearCoverCacheSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --clear-cover-cache cannot be combined with other modes\n")
		case listLyricsOffsetsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-lyrics-offsets cannot be combined with other modes\n")
		case listLyricsOffsetsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-lyrics-offsets-json cannot be combined with other modes\n")
		case exportBackupSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --export-backup cannot be combined with other modes\n")
		case importBackupSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --import-backup cannot be combined with other modes\n")
		case dedupePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-playlist cannot be combined with other modes\n")
		case dedupeAllPlaylistsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --dedupe-all-playlists cannot be combined with other modes\n")
		case getSettingSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --get-setting cannot be combined with other modes\n")
		case listSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-settings cannot be combined with other modes\n")
		case listSettingsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --list-settings-json cannot be combined with other modes\n")
		case printPathsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --paths cannot be combined with other modes\n")
		case printPathsJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --paths-json cannot be combined with other modes\n")
		case checkDBSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --check-db cannot be combined with other modes\n")
		case checkDBJSONSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --check-db-json cannot be combined with other modes\n")
		case unsetSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --unset-setting cannot be combined with other modes\n")
		case setSettingsSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --set-setting cannot be combined with other modes\n")
		case saveQueuePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --save-queue-playlist cannot be combined with other modes\n")
		case queuePlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist cannot be combined with other modes\n")
		case queuePlaylistNextSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --queue-playlist-next cannot be combined with other modes\n")
		case createPlaylistSet:
			_, _ = fmt.Fprintf(errOut, "music-tui: --create-playlist cannot be combined with other modes\n")
		default:
			_, _ = fmt.Fprintf(errOut, "music-tui: conflicting modes\n")
		}
		return cliArgs{code: 2}
	}
	rest := fs.Args()
	if len(rest) > 1 {
		_, _ = fmt.Fprintf(errOut, "music-tui: too many arguments\n")
		return cliArgs{code: 2}
	}
	musicDir := ""
	if len(rest) == 1 {
		musicDir = rest[0]
	}
	return cliArgs{run: true, musicDir: musicDir, code: 0, exportPlaylist: *exportPlaylist, exportOut: *exportOut, exportQuery: *exportQuery, absoluteExport: *exportAbsolute, importPlaylist: *importPlaylist, importName: *importName, listPlaylists: *listPlaylists, listPlaylistsJSON: *listPlaylistsJSON, queuePaths: queuePaths, searchQuery: *search, searchQueue: *searchQueue, searchJSON: *searchJSON, trackInfo: *trackInfo, trackInfoJSON: *trackInfoJSON, stats: *stats, statsJSON: *statsJSON, missingFiles: *missingFiles, missingFilesJSON: *missingFilesJSON, pruneMissing: *pruneMissing, duplicateReport: *duplicateReport, duplicateReportJSON: *duplicateReportJSON, exportQueue: *exportQueue, queueTracks: *queueTracks, queueJSON: *queueJSON, renamePlaylist: *renamePlaylist, renameTo: *renameTo, deletePlaylist: *deletePlaylist, importQueue: *importQueue, syncLibrary: *syncLibrary, syncJSON: *syncJSON, playlistTracks: *playlistTracks, playlistTracksJSON: *playlistTracksJSON, playlistAdd: *playlistAdd, playlistRemove: *playlistRemove, playlistAddSearch: *playlistAddSearch, playlistRemoveSearch: *playlistRemoveSearch, playlistQuery: *exportQuery, playlistTrackPaths: playlistTrackPaths, history: *history, topPlayed: *topPlayed, historyJSON: *historyJSON, topPlayedJSON: *topPlayedJSON, historySortField: *historySortField, historyLimit: *historyLimit, sessionInfo: *sessionInfo, sessionInfoJSON: *sessionInfoJSON, scrobbleExport: *scrobbleExport, scrobbleExportJSON: *scrobbleExportJSON, dryRun: *dryRun, sortPlaylist: *sortPlaylist, sortQueue: *sortQueue, shufflePlaylist: *shufflePlaylist, sortBy: *sortBy, copyPlaylist: *copyPlaylist, copyTo: *copyTo, mergePlaylist: *mergePlaylist, intoPlaylist: *intoPlaylist, playlistDiff: *playlistDiff, playlistDiffJSON: *playlistDiffJSON, againstPlaylist: *againstPlaylist, diffCommon: *diffCommon, diffOnlyInTarget: *diffOnlyInTarget, exportAllPlaylists: *exportAllPlaylists, exportDir: *exportDir, importAllPlaylists: *importAllPlaylists, clearQueue: *clearQueue, queueRemove: queueRemove, queuePrune: *queuePrune, queueMove: *queueMove, toIndex: *toIndex, toIndexSet: toIndexSet, queueReverse: *queueReverse, shuffleQueue: *shuffleQueue, clearHistory: *clearHistory, clearStats: *clearStats, lyricsOffset: *lyricsOffset, lyricsExport: *lyricsExport, lyricsExportJSON: *lyricsExportJSON, offsetMs: *offsetMs, clearLyricsOffsets: *clearLyricsOffsets, clearLyricsCache: *clearLyricsCache, coverCacheInfo: *coverCacheInfo, clearCoverCache: *clearCoverCache, listLyricsOffsets: *listLyricsOffsets, listLyricsOffsetsJSON: *listLyricsOffsetsJSON, exportBackup: *exportBackup, importBackup: *importBackup, dedupePlaylist: *dedupePlaylist, dedupeAllPlaylists: *dedupeAllPlaylists, getSetting: *getSetting, setSettings: setSettings, listSettings: *listSettings, listSettingsJSON: *listSettingsJSON, printPaths: *printPaths, printPathsJSON: *printPathsJSON, checkDB: *checkDB, checkDBJSON: *checkDBJSON, unsetSettings: unsetSettings, saveQueuePlaylist: *saveQueuePlaylist, queuePlaylist: *queuePlaylist, queuePlaylistNext: *queuePlaylistNext, createPlaylist: *createPlaylist}
}

// flagProvided reports whether name was explicitly passed on the command line.
// completionScript renders a shell completion script listing every long flag
// name (without the leading dashes) for the given shell.
func completionScript(shell string, names []string) (string, error) {
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	var sb strings.Builder
	switch shell {
	case "bash":
		words := make([]string, 0, len(sorted)*2)
		for _, n := range sorted {
			words = append(words, "--"+n)
		}
		sb.WriteString("# bash completion for music-tui\n")
		sb.WriteString("_music_tui_complete() {\n")
		sb.WriteString("  local cur=\"${COMP_WORDS[COMP_CWORD]}\"\n")
		sb.WriteString("  COMPREPLY=( $(compgen -W \"" + strings.Join(words, " ") + "\" -- \"$cur\") )\n")
		sb.WriteString("}\n")
		sb.WriteString("complete -F _music_tui_complete music-tui\n")
	case "zsh":
		sb.WriteString("#compdef music-tui\n")
		sb.WriteString("_music_tui() {\n")
		sb.WriteString("  local -a opts\n")
		sb.WriteString("  opts=(" + strings.Join(prefixFlags(sorted), " ") + ")\n")
		sb.WriteString("  _describe 'option' opts\n")
		sb.WriteString("}\n")
		sb.WriteString("compdef _music_tui music-tui\n")
	case "fish":
		sb.WriteString("# fish completion for music-tui\n")
		for _, n := range sorted {
			_, _ = fmt.Fprintf(&sb, "complete -c music-tui -l %s\n", n)
		}
	default:
		return "", fmt.Errorf("--completion supports bash, zsh or fish, not %q", shell)
	}
	return sb.String(), nil
}

func prefixFlags(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = "'--" + n + "'"
	}
	return out
}

func flagProvided(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}

func parseArgs(args []string, out, errOut io.Writer) (run bool, musicDir string, code int) {
	res := parseArgsFull(args, out, errOut)
	return res.run, res.musicDir, res.code
}

// defaultExportPath mirrors the TUI export location:
// <data dir>/exports/<sanitized playlist name>.m3u.
func defaultExportPath(name string) string {
	dir, err := store.DataDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "exports", library.SanitizeFilename(name)+".m3u")
}

// runQueueTracks appends the library tracks matching paths to the persisted
// play queue (skipping IDs already queued, keeping parameter order).  Any
// unknown or unsupported path fails the whole command without writing.
func runQueueTracks(st *store.Store, paths []string, stdout, stderr io.Writer) int {
	cleanPaths := make([]string, len(paths))
	for i, p := range paths {
		cleanPaths[i] = filepath.Clean(strings.TrimSpace(p))
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(cleanPaths))
	for i, p := range cleanPaths {
		if p == "" || !library.IsSupportedAudio(p) {
			_, _ = fmt.Fprintf(stderr, "music-tui: not an audio file: %s\n", paths[i])
			return 1
		}
		id, ok := byPath[p]
		if !ok {
			_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", paths[i])
			return 1
		}
		ids = append(ids, id)
	}

	added, err := appendQueueIDs(st, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// appendQueueIDs appends ids to the persisted play queue in order, skipping
// IDs already queued, and returns how many were added.
func appendQueueIDs(st *store.Store, ids []string) (int, error) {
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(ids))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	added := 0
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		existing = append(existing, id)
		added++
	}
	if added > 0 {
		encoded, err := json.Marshal(existing)
		if err != nil {
			return 0, fmt.Errorf("encode queue: %w", err)
		}
		if err := st.SetSetting(store.KeyQueueIDs, string(encoded)); err != nil {
			return 0, fmt.Errorf("save queue: %w", err)
		}
	}
	return added, nil
}

// runImportQueue appends the library tracks listed in the M3U file at path to
// the persisted play queue, in file order.  Paths that do not match a library
// track are skipped silently.
func runImportQueue(st *store.Store, path string, stdout, stderr io.Writer) int {
	paths, err := library.ParseM3U(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: read m3u: %v\n", err)
		return 1
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(paths))
	for _, p := range paths {
		if id, ok := byPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			ids = append(ids, id)
		}
	}
	added, err := appendQueueIDs(st, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// matchLibraryTracks returns the library tracks matching query in library
// order using the shared search semantics.
func matchLibraryTracks(st *store.Store, query string) ([]library.Track, error) {
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, err
	}
	tokens := library.TokenizeSearch(query)
	flags := library.TokenASCIIFlags(tokens)
	matched := make([]library.Track, 0)
	for i := range tracks {
		if library.TrackMatchesTokens(tracks[i], tokens, flags) {
			matched = append(matched, tracks[i])
		}
	}
	return matched, nil
}

// searchJSONTrack is the per-track object printed by --search-json.
type searchJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Album    string `json:"album"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
}

// runSearchJSON prints the tracks matching query (same semantics and order as
// --search) as a JSON array; no match prints [].
func runSearchJSON(st *store.Store, query string, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	out := make([]searchJSONTrack, 0, len(matched))
	for i := range matched {
		tr := &matched[i]
		out = append(out, searchJSONTrack{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: search: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// absoluteTrackPaths returns a copy of tracks whose non-empty paths are
// resolved to absolute paths with filepath.Abs.  A path that cannot be
// resolved is kept unchanged.  The input slice and the stored tracks are not
// modified.
func absoluteTrackPaths(tracks []library.Track) []library.Track {
	out := make([]library.Track, len(tracks))
	copy(out, tracks)
	for i := range out {
		p := strings.TrimSpace(out[i].Path)
		if p == "" {
			continue
		}
		if abs, err := filepath.Abs(p); err == nil {
			out[i].Path = abs
		}
	}
	return out
}

// filterTracksByQuery keeps the tracks matching the shared search query
// semantics in their original order.  A blank query keeps every track.
func filterTracksByQuery(tracks []library.Track, query string) []library.Track {
	tokens := library.TokenizeSearch(query)
	if len(tokens) == 0 {
		return tracks
	}
	flags := library.TokenASCIIFlags(tokens)
	out := make([]library.Track, 0, len(tracks))
	for i := range tracks {
		if library.TrackMatchesTokens(tracks[i], tokens, flags) {
			out = append(out, tracks[i])
		}
	}
	return out
}

// trackExporter holds the display labels used in export error messages and
// the shared export options.
type trackExporter struct {
	label    string
	absolute bool
}

// writeM3U writes tracks to path, applying --absolute path resolution first.
func writeM3U(e trackExporter, path string, tracks []library.Track) error {
	if e.absolute {
		tracks = absoluteTrackPaths(tracks)
	}
	return library.WriteM3U(path, tracks)
}

// runSearchExport writes the tracks matching query as an extended M3U file
// at path and prints a one-line summary.
func runSearchExport(st *store.Store, query, path string, absolute bool, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	if err := writeM3U(trackExporter{label: "search", absolute: absolute}, path, matched); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export search: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", len(matched), path)
	return 0
}

// runSearchTracks matches the library against a TUI search query.  In print
// mode it writes one "artist<TAB>title<TAB>path" line per matching track in
// library order followed by "Matched N tracks"; with queue set it appends
// the matching track IDs to the persisted play queue (skipping IDs already
// queued) and prints "Queued N tracks".
func runSearchTracks(st *store.Store, query string, queue bool, stdout, stderr io.Writer) int {
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	if !queue {
		for i := range matched {
			tr := &matched[i]
			artist := ""
			if tr.Artist != "" {
				artist = library.SanitizeDisplayText(tr.Artist)
			} else if tr.AlbumArtist != "" {
				artist = library.SanitizeDisplayText(tr.AlbumArtist)
			}
			_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", artist, tr.DisplayTitle(), tr.Path)
		}
		_, _ = fmt.Fprintf(stdout, "Matched %d tracks\n", len(matched))
		return 0
	}
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(matched))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	added := 0
	for i := range matched {
		id := matched[i].ID
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		existing = append(existing, id)
		added++
	}
	if added > 0 {
		encoded, err := json.Marshal(existing)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: encode queue: %v\n", err)
			return 1
		}
		if err := st.SetSetting(store.KeyQueueIDs, string(encoded)); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks\n", added)
	return 0
}

// formatTotalDuration renders a duration as H:MM:SS with the hours
// unpadded and minutes/seconds two digits.
func formatTotalDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int64(d / time.Second)
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	return fmt.Sprintf("%d:%02d:%02d", h, m, s)
}

// lookupTrackByPath finds the first library track whose cleaned path matches.
// It reports a readable error on stderr and ok=false when the path is unknown.
func lookupTrackByPath(st *store.Store, path string, stderr io.Writer) (library.Track, bool) {
	clean := filepath.Clean(strings.TrimSpace(path))
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return library.Track{}, false
	}
	for i := range tracks {
		if filepath.Clean(tracks[i].Path) == clean {
			return tracks[i], true
		}
	}
	_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", path)
	return library.Track{}, false
}

// runTrackInfo prints a track's metadata as "Label: value" lines.
func runTrackInfo(st *store.Store, path string, stdout, stderr io.Writer) int {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return 1
	}
	stats, _ := st.TrackPlayStats(t.ID)
	added := ""
	if !t.AddedAt.IsZero() {
		added = t.AddedAt.UTC().Format(time.RFC3339)
	}
	lastPlayed := ""
	if !stats.LastPlayedAt.IsZero() {
		lastPlayed = stats.LastPlayedAt.UTC().Format(time.RFC3339)
	}
	rows := [][2]string{
		{"Title", t.DisplayTitle()},
		{"Artist", cliTrackArtist(&t)},
		{"Album artist", library.SanitizeDisplayText(t.AlbumArtist)},
		{"Album", library.SanitizeDisplayText(t.Album)},
		{"Year", t.Year},
		{"Track", t.TrackNumber},
		{"Genre", library.SanitizeDisplayText(t.Genre)},
		{"Format", jsonTrackFormat(&t)},
		{"Duration", formatTotalDuration(t.Duration)},
		{"Size", library.FormatFileSize(t.Size)},
		{"Audio", library.FormatAudioInfo(&t)},
		{"ID", t.ID},
		{"Path", t.Path},
		{"Added", added},
		{"Play count", strconv.Itoa(stats.PlayCount)},
		{"Last played", lastPlayed},
	}
	for _, r := range rows {
		_, _ = fmt.Fprintf(stdout, "%s: %s\n", r[0], r[1])
	}
	return 0
}

// trackInfoJSON is the object printed by --track-info-json.
type trackInfoJSON struct {
	ID            string  `json:"id"`
	Artist        string  `json:"artist"`
	AlbumArtist   string  `json:"album_artist"`
	Title         string  `json:"title"`
	Album         string  `json:"album"`
	Year          string  `json:"year"`
	TrackNumber   string  `json:"track_number"`
	Genre         string  `json:"genre"`
	Path          string  `json:"path"`
	Format        string  `json:"format"`
	DurationMs    int64   `json:"duration_ms"`
	SizeBytes     int64   `json:"size_bytes"`
	SampleRate    int     `json:"sample_rate"`
	Channels      int     `json:"channels"`
	BitsPerSample int     `json:"bits_per_sample"`
	AddedAt       *string `json:"added_at"`
	PlayCount     int     `json:"play_count"`
	LastPlayedAt  *string `json:"last_played_at"`
}

// runTrackInfoJSON prints a track's metadata as a single JSON object.
func runTrackInfoJSON(st *store.Store, path string, stdout, stderr io.Writer) int {
	t, ok := lookupTrackByPath(st, path, stderr)
	if !ok {
		return 1
	}
	stats, _ := st.TrackPlayStats(t.ID)
	lastPlayed := jsonTimePtr(stats.LastPlayedAt)
	res := trackInfoJSON{
		ID:            t.ID,
		Artist:        cliTrackArtist(&t),
		AlbumArtist:   library.SanitizeDisplayText(t.AlbumArtist),
		Title:         t.DisplayTitle(),
		Album:         library.SanitizeDisplayText(t.Album),
		Year:          t.Year,
		TrackNumber:   t.TrackNumber,
		Genre:         library.SanitizeDisplayText(t.Genre),
		Path:          t.Path,
		Format:        jsonTrackFormat(&t),
		DurationMs:    t.Duration.Milliseconds(),
		SizeBytes:     t.Size,
		SampleRate:    t.SampleRate,
		Channels:      t.Channels,
		BitsPerSample: t.BitsPerSample,
		AddedAt:       jsonTimePtr(t.AddedAt),
		PlayCount:     stats.PlayCount,
		LastPlayedAt:  lastPlayed,
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: track info: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runSync performs an incremental library sync of dir and prints a one-line
// summary.  A missing or non-directory root fails without touching the
// database.  Non-fatal parse errors are reported as warnings and the sync
// still exits 0.
func runSync(st *store.Store, dir string, stdout, stderr io.Writer) int {
	added, updated, removed, syncErr, ok := syncLibraryCore(st, dir, stderr)
	if !ok {
		return 1
	}
	if syncErr != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync warning: %v\n", syncErr)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Synced %d tracks (%d added, %d updated, %d removed)\n", len(tracks), added, updated, removed)
	return 0
}

// syncLibraryCore validates dir and runs one incremental sync.  ok is false
// when the directory is invalid or the sync could not run (already reported
// on stderr); syncErr is the first non-fatal scan error, if any.
func syncLibraryCore(st *store.Store, dir string, stderr io.Writer) (added, updated, deleted int, syncErr error, ok bool) {
	info, err := os.Stat(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 0, 0, 0, nil, false
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %s is not a directory\n", dir)
		return 0, 0, 0, nil, false
	}
	coverDir, _ := store.CoverCacheDir()
	added, updated, deleted, syncErr = store.SyncDir(context.Background(), dir, st, coverDir, nil)
	return added, updated, deleted, syncErr, true
}

// syncJSONResult is the JSON shape printed by --sync-json.
type syncJSONResult struct {
	Added   int     `json:"added"`
	Updated int     `json:"updated"`
	Deleted int     `json:"deleted"`
	Error   *string `json:"error"`
}

// runSyncJSON runs the same incremental sync as --sync and prints the counts
// as a single JSON object.  Fatal directory errors exit 1 with no JSON.
func runSyncJSON(st *store.Store, dir string, stdout, stderr io.Writer) int {
	added, updated, deleted, syncErr, ok := syncLibraryCore(st, dir, stderr)
	if !ok {
		return 1
	}
	res := syncJSONResult{Added: added, Updated: updated, Deleted: deleted}
	if syncErr != nil {
		msg := syncErr.Error()
		res.Error = &msg
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sync: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// cliTrackArtist returns the sanitised artist label used in CLI listings,
// falling back to the album artist when the track has none.
func cliTrackArtist(tr *library.Track) string {
	if tr.Artist != "" {
		return library.SanitizeDisplayText(tr.Artist)
	}
	if tr.AlbumArtist != "" {
		return library.SanitizeDisplayText(tr.AlbumArtist)
	}
	return ""
}

// validSortByField reports whether field is one of the library sort order keys.
func validSortByField(field string) bool {
	switch field {
	case "artist_album", "title", "album", "year", "duration", "format", "added":
		return true
	}
	return false
}

// runSortPlaylist reorders the named playlist's tracks with the shared
// library sort semantics and persists the new order.
func runSortPlaylist(st *store.Store, name, field string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would sort %d tracks in %s by %s\n", len(tracks), pl.Name, field)
		return 0
	}
	if len(tracks) > 1 {
		library.SortTracks(tracks, library.ParseSortOrder(field))
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		if err := st.ReorderPlaylist(pl.ID, ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sort playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Sorted %d tracks in %s by %s\n", len(tracks), pl.Name, field)
	return 0
}

// runSortQueue stably sorts the persisted queue's library-present entries by
// field using the shared library sort semantics.  Missing entries keep their
// original queue positions, matching the TUI queue.sort behaviour.
func runSortQueue(st *store.Store, field string, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: sort queue: %v\n", err)
		return 1
	}
	present := make([]library.Track, 0, len(ids))
	slots := make([]int, 0, len(ids))
	for i, id := range ids {
		if tr, ok := byID[id]; ok {
			present = append(present, tr)
			slots = append(slots, i)
		}
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would sort %d queued tracks\n", len(present))
		return 0
	}
	if len(present) > 1 {
		library.SortTracks(present, library.ParseSortOrder(field))
		sorted := append([]string(nil), ids...)
		for k, slot := range slots {
			sorted[slot] = present[k].ID
		}
		if err := saveQueueIDs(st, sorted); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: sort queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Sorted %d queued tracks\n", len(present))
	return 0
}

// runShufflePlaylist shuffles the named playlist's library tracks with the
// same Fisher-Yates semantics as the TUI and prints a one-line summary.
func runShufflePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	display := pl.Name
	if pl.ID == store.FavoritesPlaylistID {
		display = "Favorites"
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would shuffle %d tracks in %s\n", len(tracks), display)
		return 0
	}
	if err := st.ShufflePlaylist(pl.ID); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: shuffle playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Shuffled %d tracks in %s\n", len(tracks), display)
	return 0
}

// runDedupePlaylist removes duplicate songs from the named playlist using the
// lowercase artist/album/title identity of the lossless-first filter, keeping
// the highest-quality copy of each song (first occurrence on ties).
func runDedupePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	display := pl.Name
	if pl.ID == store.FavoritesPlaylistID {
		display = "Favorites"
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: dedupe playlist: %v\n", err)
		return 1
	}
	type dedupeSlot struct {
		pos     int
		quality int
	}
	kept := make(map[string]dedupeSlot, len(tracks))
	keyOf := func(tr *library.Track) string {
		return library.DuplicateIdentity(*tr)
	}
	for i := range tracks {
		key := keyOf(&tracks[i])
		q := library.QualityOf(tracks[i].Format())
		slot, ok := kept[key]
		if !ok {
			kept[key] = dedupeSlot{pos: i, quality: q}
			continue
		}
		if q > slot.quality {
			kept[key] = dedupeSlot{pos: i, quality: q}
		}
	}
	keepPos := make(map[int]bool, len(kept))
	for _, slot := range kept {
		keepPos[slot.pos] = true
	}
	ids := make([]string, 0, len(kept))
	for i := range tracks {
		if keepPos[i] {
			ids = append(ids, tracks[i].ID)
		}
	}
	removed := len(tracks) - len(ids)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would deduplicate %s: remove %d tracks\n", display, removed)
		return 0
	}
	if removed > 0 {
		if err := st.RewritePlaylistTracks(pl.ID, ids); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: dedupe playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Deduplicated %s: removed %d tracks\n", display, removed)
	return 0
}

// dedupePlaylistTracks computes the deduplicated track-ID order for one
// playlist using the shared identity (lower-case artist, album, title, keeping
// the highest-quality copy and the first occurrence on ties).  It returns the
// kept IDs in their original relative order and the number of removed tracks.
func dedupePlaylistTracks(tracks []library.Track) (ids []string, removed int) {
	type dedupeSlot struct {
		pos     int
		quality int
	}
	kept := make(map[string]dedupeSlot, len(tracks))
	for i := range tracks {
		key := library.DuplicateIdentity(tracks[i])
		q := library.QualityOf(tracks[i].Format())
		slot, ok := kept[key]
		if !ok {
			kept[key] = dedupeSlot{pos: i, quality: q}
			continue
		}
		if q > slot.quality {
			kept[key] = dedupeSlot{pos: i, quality: q}
		}
	}
	keepPos := make(map[int]bool, len(kept))
	for _, slot := range kept {
		keepPos[slot.pos] = true
	}
	ids = make([]string, 0, len(kept))
	for i := range tracks {
		if keepPos[i] {
			ids = append(ids, tracks[i].ID)
		}
	}
	return ids, len(tracks) - len(ids)
}

// runDedupeAllPlaylists removes duplicate songs from every playlist (Favorites
// first, in list order), printing one summary line per playlist followed by a
// grand total.
func runDedupeAllPlaylists(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
		return 1
	}
	totalRemoved := 0
	for _, pl := range pls {
		display := pl.Name
		if pl.ID == store.FavoritesPlaylistID {
			display = "Favorites"
		}
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
			return 1
		}
		ids, removed := dedupePlaylistTracks(tracks)
		if dryRun {
			totalRemoved += removed
			_, _ = fmt.Fprintf(stdout, "Would deduplicate %s: remove %d tracks\n", display, removed)
			continue
		}
		if removed > 0 {
			if err := st.RewritePlaylistTracks(pl.ID, ids); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: dedupe all playlists: %v\n", err)
				return 1
			}
		}
		totalRemoved += removed
		_, _ = fmt.Fprintf(stdout, "Deduplicated %s: removed %d tracks\n", display, removed)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would deduplicate %d playlists: remove %d tracks\n", len(pls), totalRemoved)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Deduplicated %d playlists: removed %d tracks\n", len(pls), totalRemoved)
	return 0
}

// runCopyPlaylist duplicates the named playlist, optionally under copyTo.
func runCopyPlaylist(st *store.Store, name, copyTo string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		// The built-in favorites row may not exist yet; make sure it does
		// and use its stored name for the copy.  Dry-run never creates it.
		if !dryRun {
			if err := st.EnsureFavorites(); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
				return 1
			}
		}
		pl.Name = store.FavoritesPlaylistID
	} else if stored, err := st.GetPlaylistByName(name); err == nil {
		// Look up the stored row so the copy uses the real stored name.
		pl = stored
	}
	if dryRun {
		var (
			newName string
			err     error
		)
		if pl.ID == store.FavoritesPlaylistID {
			if _, lookupErr := st.GetPlaylistByName(store.FavoritesPlaylistID); lookupErr != nil {
				// Favorites row absent: resolve the name without creating it.
				newName, err = st.CopyNameFor(store.FavoritesPlaylistID, copyTo)
			} else {
				newName, err = st.UniqueCopyName(pl.ID, copyTo)
			}
		} else {
			newName, err = st.UniqueCopyName(pl.ID, copyTo)
		}
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would copy %s to %s\n", pl.Name, newName)
		return 0
	}
	cp, err := st.DuplicatePlaylistNamed(pl.ID, copyTo)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: copy playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Copied %s to %s\n", pl.Name, cp.Name)
	return 0
}

// playlistDiffResult is the computed comparison of two playlists.
type playlistDiffResult struct {
	source string          // resolved source display name
	target string          // resolved target display name
	mode   string          // "source_only", "common" or "target_only"
	tracks []library.Track // matching tracks in the documented order
}

// computePlaylistDiff loads both playlists, validates them and returns the
// tracks selected by the comparison mode.  Errors are reported on stderr and
// ok is false.
func computePlaylistDiff(st *store.Store, srcName, targetName string, common, onlyInTarget bool, stderr io.Writer) (playlistDiffResult, bool) {
	src, ok := lookupPlaylistForCLI(st, srcName, stderr)
	if !ok {
		return playlistDiffResult{}, false
	}
	target, ok := lookupPlaylistForCLI(st, targetName, stderr)
	if !ok {
		return playlistDiffResult{}, false
	}
	srcTracks, err := st.GetPlaylistTracks(src.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return playlistDiffResult{}, false
	}
	targetTracks, err := st.GetPlaylistTracks(target.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return playlistDiffResult{}, false
	}
	inTarget := make(map[string]struct{}, len(targetTracks))
	for i := range targetTracks {
		inTarget[targetTracks[i].ID] = struct{}{}
	}
	inSrc := make(map[string]struct{}, len(srcTracks))
	for i := range srcTracks {
		inSrc[srcTracks[i].ID] = struct{}{}
	}
	res := playlistDiffResult{source: playlistDisplayName(src), target: playlistDisplayName(target)}
	switch {
	case common:
		res.mode = "common"
		for i := range srcTracks {
			if _, ok := inTarget[srcTracks[i].ID]; ok {
				res.tracks = append(res.tracks, srcTracks[i])
			}
		}
	case onlyInTarget:
		res.mode = "target_only"
		for i := range targetTracks {
			if _, ok := inSrc[targetTracks[i].ID]; !ok {
				res.tracks = append(res.tracks, targetTracks[i])
			}
		}
	default:
		res.mode = "source_only"
		for i := range srcTracks {
			if _, ok := inTarget[srcTracks[i].ID]; !ok {
				res.tracks = append(res.tracks, srcTracks[i])
			}
		}
	}
	return res, true
}

// runPlaylistDiff compares two playlists by library track ID.  By default it
// prints the source-only tracks followed by "<N> tracks in <src> only"; with
// common set it prints the common tracks and "<N> common tracks"; with
// onlyInTarget set it prints the tracks only in the target playlist (in target
// order) and "<N> tracks in <target> only".
func runPlaylistDiff(st *store.Store, srcName, targetName string, common, onlyInTarget bool, stdout, stderr io.Writer) int {
	res, ok := computePlaylistDiff(st, srcName, targetName, common, onlyInTarget, stderr)
	if !ok {
		return 1
	}
	for i := range res.tracks {
		tr := &res.tracks[i]
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path)
	}
	var summary string
	switch res.mode {
	case "common":
		summary = fmt.Sprintf("%d common tracks", len(res.tracks))
	case "target_only":
		summary = fmt.Sprintf("%d tracks in %s only", len(res.tracks), res.target)
	default:
		summary = fmt.Sprintf("%d tracks in %s only", len(res.tracks), res.source)
	}
	_, _ = fmt.Fprintf(stdout, "%s\n", summary)
	return 0
}

// playlistDiffJSONResult is the JSON shape printed by --playlist-diff-json.
type playlistDiffJSONResult struct {
	Source string              `json:"source"`
	Target string              `json:"target"`
	Mode   string              `json:"mode"`
	Count  int                 `json:"count"`
	Tracks []playlistTrackJSON `json:"tracks"`
}

// runPlaylistDiffJSON prints the same comparison as --playlist-diff as a
// single JSON object.  An empty selection prints "tracks": [].
func runPlaylistDiffJSON(st *store.Store, srcName, targetName string, common, onlyInTarget bool, stdout, stderr io.Writer) int {
	res, ok := computePlaylistDiff(st, srcName, targetName, common, onlyInTarget, stderr)
	if !ok {
		return 1
	}
	out := playlistDiffJSONResult{
		Source: res.source,
		Target: res.target,
		Mode:   res.mode,
		Count:  len(res.tracks),
		Tracks: make([]playlistTrackJSON, 0, len(res.tracks)),
	}
	for i := range res.tracks {
		out.Tracks = append(out.Tracks, playlistTrackJSONFrom(&res.tracks[i]))
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist diff: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// playlistTrackJSONFrom converts a track to the shared playlist track JSON
// shape used by --playlist-tracks-json and --playlist-diff-json.
func playlistTrackJSONFrom(tr *library.Track) playlistTrackJSON {
	return playlistTrackJSON{
		ID:       tr.ID,
		Artist:   cliTrackArtist(tr),
		Title:    tr.DisplayTitle(),
		Path:     tr.Path,
		Duration: tr.Duration.Milliseconds(),
		Format:   jsonTrackFormat(tr),
	}
}

// runMergePlaylist appends the source playlist's tracks (still in the
// library, in source order) to the destination playlist, skipping tracks
// already there. When the destination does not exist it is created under
// that name (unique suffix on collision) with all source tracks.
func runMergePlaylist(st *store.Store, srcName, dstName string, dryRun bool, stdout, stderr io.Writer) int {
	src, ok := lookupPlaylistForCLI(st, srcName, stderr)
	if !ok {
		return 1
	}
	if !dryRun && src.ID == store.FavoritesPlaylistID {
		if err := st.EnsureFavorites(); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
	}
	srcTracks, err := st.GetPlaylistTracks(src.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	dstNameTrim := strings.TrimSpace(dstName)
	if strings.EqualFold(dstNameTrim, store.FavoritesPlaylistID) {
		dst := store.Playlist{ID: store.FavoritesPlaylistID, Name: store.FavoritesPlaylistID}
		if dryRun {
			// The built-in favorites row may not exist yet; without it there
			// are no tracks to skip.
			added := len(srcTracks)
			if _, err := st.GetPlaylistByName(store.FavoritesPlaylistID); err == nil {
				added = countMissingPlaylistTracks(st, dst.ID, srcTracks)
				if added < 0 {
					_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
					return 1
				}
			}
			_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", added, dst.Name)
			return 0
		}
		if err := st.EnsureFavorites(); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
		added := appendMissingPlaylistTracks(st, dst.ID, srcTracks)
		if added < 0 {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", added, dst.Name)
		return 0
	}
	dst, ok := lookupPlaylistForCLI(st, dstNameTrim, stderr)
	if !ok {
		if dryRun {
			unique, err := st.UniquePlaylistName(dstNameTrim)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
				return 1
			}
			_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", len(srcTracks), unique)
			return 0
		}
		// Create a new playlist with all source tracks under the requested
		// name (numeric suffix when taken).
		ids := make([]string, len(srcTracks))
		for i := range srcTracks {
			ids[i] = srcTracks[i].ID
		}
		pl, count, err := st.CreatePlaylistFromTrackIDs(dstNameTrim, ids)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", count, pl.Name)
		return 0
	}
	if dryRun {
		added := countMissingPlaylistTracks(st, dst.ID, srcTracks)
		if added < 0 {
			_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would merge %d tracks into %s\n", added, dst.Name)
		return 0
	}
	added := appendMissingPlaylistTracks(st, dst.ID, srcTracks)
	if added < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: merge playlist: write failed\n")
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Merged %d tracks into %s\n", added, dst.Name)
	return 0
}

// appendMissingPlaylistTracks appends tracks not yet in playlistID to its end
// and returns how many were added, or -1 on a database error.
func appendMissingPlaylistTracks(st *store.Store, playlistID string, tracks []library.Track) int {
	added := 0
	for i := range tracks {
		id := tracks[i].ID
		in, err := st.IsTrackInPlaylist(playlistID, id)
		if err != nil {
			return -1
		}
		if in {
			continue
		}
		count, _ := st.PlaylistTrackCount(playlistID)
		if err := st.AddTrackToPlaylist(playlistID, id, count); err != nil {
			return -1
		}
		added++
	}
	return added
}

// countMissingPlaylistTracks returns how many of tracks are not yet in
// playlistID, or -1 on a database error.  It performs the same lookups as
// appendMissingPlaylistTracks without writing anything (used by --dry-run).
func countMissingPlaylistTracks(st *store.Store, playlistID string, tracks []library.Track) int {
	added := 0
	for i := range tracks {
		in, err := st.IsTrackInPlaylist(playlistID, tracks[i].ID)
		if err != nil {
			return -1
		}
		if !in {
			added++
		}
	}
	return added
}

// uniqueCLIExportPath returns path unchanged when free, otherwise path with
// "-2", "-3", ... inserted before the extension (mirrors the TUI batch export).
func uniqueCLIExportPath(path string) string {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s-%d%s", base, n, ext)
		if _, err := os.Stat(cand); os.IsNotExist(err) {
			return cand
		}
	}
}

// runExportAllPlaylists writes every playlist as its own M3U file under dir
// (default: <data dir>/exports), never overwriting existing files.
func runExportAllPlaylists(st *store.Store, dir string, absolute bool, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
		return 1
	}
	if strings.TrimSpace(dir) == "" {
		if d, err := store.DataDir(); err == nil {
			dir = filepath.Join(d, "exports")
		} else {
			dir = filepath.Join(os.TempDir(), "exports")
		}
	} else {
		dir = filepath.Clean(strings.TrimSpace(dir))
	}
	count := 0
	for i := range pls {
		pl := pls[i]
		tracks, err := st.GetPlaylistTracks(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
			return 1
		}
		name := pl.Name
		if pl.ID == store.FavoritesPlaylistID {
			name = "Favorites"
		}
		path := uniqueCLIExportPath(filepath.Join(dir, library.SanitizeFilename(name)+".m3u"))
		if err := writeM3U(trackExporter{label: "playlists", absolute: absolute}, path, tracks); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export playlists: %v\n", err)
			return 1
		}
		count++
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d playlists to %s\n", count, dir)
	return 0
}

// runImportAllPlaylists imports every .m3u file directly in dir (file-name
// order, non-recursive) as a new playlist named after the file base name.
func runImportAllPlaylists(st *store.Store, dir string, stdout, stderr io.Writer) int {
	info, err := os.Stat(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %v\n", err)
		return 1
	}
	if !info.IsDir() {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %s is not a directory\n", dir)
		return 1
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlists: %v\n", err)
		return 1
	}
	playlists, tracks := 0, 0
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".m3u") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		paths, err := library.ParseM3U(path)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: read m3u %s: %v\n", e.Name(), err)
			return 1
		}
		_, count, err := st.ImportPlaylist(library.M3UImportName(path), paths)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: import playlist %s: %v\n", e.Name(), err)
			return 1
		}
		playlists++
		tracks += count
	}
	_, _ = fmt.Fprintf(stdout, "Imported %d playlists (%d tracks)\n", playlists, tracks)
	return 0
}

// runExportBackup writes a consistent snapshot of st to path.
func runExportBackup(st *store.Store, path string, stdout, stderr io.Writer) int {
	if err := st.VacuumInto(path); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export backup: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Backed up database to %s\n", path)
	return 0
}

// runImportBackup validates backupPath and atomically replaces the database
// file at dbPath with it, printing the restored track count.
func runImportBackup(dbPath, backupPath string, stdout, stderr io.Writer) int {
	tracks, err := store.CheckBackupFile(backupPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import backup: %v\n", err)
		return 1
	}
	if err := store.ReplaceDatabase(dbPath, backupPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import backup: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Restored database from %s (%d tracks)\n", backupPath, tracks)
	return 0
}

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
func runSetSettings(st *store.Store, pairs []string, stdout, stderr io.Writer) int {
	merged := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		eq := strings.IndexByte(pair, '=')
		key := strings.TrimSpace(pair[:eq])
		merged[key] = pair[eq+1:]
	}
	if err := st.SetSettings(merged); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: set settings: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Set %d settings\n", len(merged))
	return 0
}

// runListSettings prints every setting as "key<TAB>value" lines sorted by key.
func runListSettings(st *store.Store, stdout, stderr io.Writer) int {
	all, err := st.AllSettings()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list settings: %v\n", err)
		return 1
	}
	keys := make([]string, 0, len(all))
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_, _ = fmt.Fprintf(stdout, "%s\t%s\n", k, all[k])
	}
	return 0
}

// runListSettingsJSON prints every setting as a JSON object ({} when empty).
func runListSettingsJSON(st *store.Store, stdout, stderr io.Writer) int {
	all, err := st.AllSettings()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list settings: %v\n", err)
		return 1
	}
	data, err := json.MarshalIndent(all, "", "  ")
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
func runCreatePlaylist(st *store.Store, name string, paths []string, stdout, stderr io.Writer) int {
	if strings.EqualFold(strings.TrimSpace(name), store.FavoritesPlaylistID) {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot create the reserved name %s\n", store.FavoritesPlaylistID)
		return 1
	}
	var ids []string
	if len(paths) > 0 {
		var ok bool
		ids, ok = resolveCLITrackIDs(st, paths, stderr)
		if !ok {
			return 1
		}
	}
	pl, err := st.CreateUniquePlaylist(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: create playlist: %v\n", err)
		return 1
	}
	added := 0
	if len(ids) > 0 {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			if err := st.AddTrackToPlaylist(pl.ID, id, added); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: create playlist: %v\n", err)
				return 1
			}
			added++
		}
	}
	if len(paths) > 0 {
		_, _ = fmt.Fprintf(stdout, "Created playlist %s (%d tracks)\n", pl.Name, added)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "Created playlist %s\n", pl.Name)
	return 0
}

// runSaveQueuePlaylist saves the persisted play queue as a new playlist in
// queue order; missing tracks are skipped and name collisions get a numeric
// suffix. The queue itself is not modified.
func runSaveQueuePlaylist(st *store.Store, name string, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	pl, count, err := st.CreatePlaylistFromTrackIDs(name, ids)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Saved %d tracks to %s\n", count, pl.Name)
	return 0
}

// runClearQueue clears the persisted play queue and prints how many entries
// were removed.  History, stats and playlists are untouched.
func runClearQueue(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue: %v\n", err)
		return 1
	}
	n := len(parseQueueIDs(raw))
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d queued tracks\n", n)
		return 0
	}
	if err := st.SetSetting(store.KeyQueueIDs, "[]"); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear queue: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d queued tracks\n", n)
	return 0
}

// saveQueueIDs persists ids as the JSON queue_ids setting, storing an empty
// array rather than null when ids is empty.
func saveQueueIDs(st *store.Store, ids []string) error {
	if ids == nil {
		ids = []string{}
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return fmt.Errorf("encode queue: %w", err)
	}
	return st.SetSetting(store.KeyQueueIDs, string(encoded))
}

// runQueueRemove drops every queued entry whose track path matches one of
// paths (cleaned comparison against the library).  Paths that match no library
// track or are not queued are skipped silently.  The printed count is the
// number of queue entries removed.
func runQueueRemove(st *store.Store, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue remove: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	drop := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		if id, ok := idByPath[filepath.Clean(strings.TrimSpace(p))]; ok {
			drop[id] = struct{}{}
		}
	}
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, ok := drop[id]; ok {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d tracks from the queue\n", removed)
		return 0
	}
	if removed > 0 {
		if err := saveQueueIDs(st, kept); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d tracks from the queue\n", removed)
	return 0
}

// runQueuePrune removes queued IDs that no longer exist in the library while
// keeping the remaining entries in order.
func runQueuePrune(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue prune: %v\n", err)
		return 1
	}
	kept := make([]string, 0, len(ids))
	removed := 0
	for _, id := range ids {
		if _, ok := byID[id]; !ok {
			removed++
			continue
		}
		kept = append(kept, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would remove %d missing tracks from the queue\n", removed)
		return 0
	}
	if removed > 0 {
		if err := saveQueueIDs(st, kept); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d missing tracks from the queue\n", removed)
	return 0
}

// runQueueMove moves the first queued entry matching path to the zero-based
// target index (clamped to the queue bounds) and persists the new order.  It
// prints a one-line summary with the track title and 1-based position.
func runQueueMove(st *store.Store, path string, toIndex int, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	idByPath := make(map[string]string, len(tracks))
	for i := range tracks {
		idByPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	targetID, ok := idByPath[filepath.Clean(strings.TrimSpace(path))]
	if !ok {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: track not in library: %s\n", path)
		return 1
	}
	from := -1
	for i, id := range ids {
		if id == targetID {
			from = i
			break
		}
	}
	if from < 0 {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue move: track not in queue: %s\n", path)
		return 1
	}
	to := toIndex
	if to > len(ids)-1 {
		to = len(ids) - 1
	}
	if to < 0 {
		to = 0
	}
	if dryRun {
		title := ""
		for i := range tracks {
			if tracks[i].ID == targetID {
				title = tracks[i].DisplayTitle()
				break
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would move %s to position %d\n", title, to+1)
		return 0
	}
	moved := ids[from]
	rest := make([]string, 0, len(ids)-1)
	rest = append(rest, ids[:from]...)
	rest = append(rest, ids[from+1:]...)
	reordered := make([]string, 0, len(ids))
	reordered = append(reordered, rest[:to]...)
	reordered = append(reordered, moved)
	reordered = append(reordered, rest[to:]...)
	if err := saveQueueIDs(st, reordered); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
		return 1
	}
	title := ""
	for i := range tracks {
		if tracks[i].ID == targetID {
			title = tracks[i].DisplayTitle()
			break
		}
	}
	_, _ = fmt.Fprintf(stdout, "Moved %s to position %d\n", title, to+1)
	return 0
}

// runQueueReverse reverses the persisted queue order and prints how many
// entries it contains.
func runQueueReverse(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue reverse: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would reverse %d queued tracks\n", len(ids))
		return 0
	}
	if len(ids) > 1 {
		rev := make([]string, len(ids))
		for i := range ids {
			rev[len(ids)-1-i] = ids[i]
		}
		if err := saveQueueIDs(st, rev); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: save queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Reversed %d queued tracks\n", len(ids))
	return 0
}

// shuffleIDsWithRand shuffles ids in place with Fisher-Yates using intn as
// the random source (nil falls back to math/rand.Intn), matching the TUI
// queue.shuffle semantics.  Slices of length < 2 are untouched.
func shuffleIDsWithRand(ids []string, intn func(int) int) {
	if len(ids) < 2 {
		return
	}
	if intn == nil {
		intn = rand.Intn
	}
	for i := len(ids) - 1; i > 0; i-- {
		j := intn(i + 1)
		if j < 0 || j > i {
			j = i
		}
		ids[i], ids[j] = ids[j], ids[i]
	}
}

// runShuffleQueue randomly reorders every persisted queue entry (dangling IDs
// included) using the same Fisher-Yates semantics as the TUI queue.shuffle.
// With dryRun it only prints how many entries would be shuffled.
func runShuffleQueue(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: shuffle queue: %v\n", err)
		return 1
	}
	ids := parseQueueIDs(raw)
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would shuffle %d queued tracks\n", len(ids))
		return 0
	}
	if len(ids) > 1 {
		shuffled := append([]string(nil), ids...)
		shuffleIDsWithRand(shuffled, rand.Intn)
		if err := saveQueueIDs(st, shuffled); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: shuffle queue: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Shuffled %d queued tracks\n", len(ids))
	return 0
}

// playlistDisplayName returns the user-facing name for a playlist, mapping
// the built-in favorites ID to "Favorites".
func playlistDisplayName(pl store.Playlist) string {
	if pl.ID == store.FavoritesPlaylistID {
		return "Favorites"
	}
	return pl.Name
}

// runQueueFromPlaylist queues the named playlist's tracks in playlist order,
// skipping IDs already queued.  front=false appends to the tail; front=true
// inserts the fresh IDs (in playlist order) at the head of the queue.  It
// prints "Queued N tracks from <name>".
func runQueueFromPlaylist(st *store.Store, name string, front bool, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if !front {
		ids := make([]string, len(tracks))
		for i := range tracks {
			ids[i] = tracks[i].ID
		}
		if dryRun {
			raw, err := st.GetSetting(store.KeyQueueIDs)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
				return 1
			}
			seen := map[string]struct{}{}
			for _, id := range parseQueueIDs(raw) {
				seen[id] = struct{}{}
			}
			added := 0
			for _, id := range ids {
				if _, dup := seen[id]; dup {
					continue
				}
				seen[id] = struct{}{}
				added++
			}
			_, _ = fmt.Fprintf(stdout, "Would queue %d tracks from %s\n", added, playlistDisplayName(pl))
			return 0
		}
		added, err := appendQueueIDs(st, ids)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Queued %d tracks from %s\n", added, playlistDisplayName(pl))
		return 0
	}
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
		return 1
	}
	existing := parseQueueIDs(raw)
	seen := make(map[string]struct{}, len(existing)+len(tracks))
	for _, id := range existing {
		seen[id] = struct{}{}
	}
	fresh := make([]string, 0, len(tracks))
	for i := range tracks {
		id := tracks[i].ID
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		fresh = append(fresh, id)
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would queue %d tracks from %s\n", len(fresh), playlistDisplayName(pl))
		return 0
	}
	if len(fresh) > 0 {
		combined := append(fresh, existing...)
		if err := saveQueueIDs(st, combined); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: queue playlist: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Queued %d tracks from %s\n", len(fresh), playlistDisplayName(pl))
	return 0
}

// runClearHistory removes every play-history row and prints how many entries
// were removed.  Cumulative play statistics are untouched.
func runClearHistory(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	n, err := st.HistoryCount()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear history: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d history entries\n", n)
		return 0
	}
	if err := st.ClearHistory(); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear history: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d history entries\n", n)
	return 0
}

// runClearStats removes cumulative play statistics and prints how many
// tracks had recorded plays.  Play history is untouched.
func runClearStats(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear stats: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d play stats\n", len(entries))
		return 0
	}
	if err := st.ClearPlayStats(); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear stats: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d play stats\n", len(entries))
	return 0
}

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
type lyricsExportJSON struct {
	ID     string             `json:"id"`
	Title  string             `json:"title"`
	Artist string             `json:"artist"`
	Path   string             `json:"path"`
	Synced bool               `json:"synced"`
	Lines  []lyricsExportLine `json:"lines"`
}

// lyricsExportLine is one lyric line in --lyrics-export-json.
type lyricsExportLine struct {
	TimeMS int64  `json:"time_ms"`
	Text   string `json:"text"`
}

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
type lyricsOffsetEntry struct {
	TrackID  string
	Path     string
	OffsetMs int64
}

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
type lyricsOffsetJSON struct {
	TrackID  string  `json:"track_id"`
	Path     *string `json:"path"`
	OffsetMs int64   `json:"offset_ms"`
}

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
func validHistorySortField(f string) bool {
	switch strings.TrimSpace(f) {
	case "title", "artist", "album", "format", "year", "duration":
		return true
	}
	return false
}

// compareHistoryTracks compares two tracks by the shared recent / top-played
// overlay sort field, matching the TUI comparators in internal/tui.
func compareHistoryTracks(field string, a, b library.Track) int {
	switch strings.TrimSpace(field) {
	case "title":
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.DisplayTitle())), strings.ToLower(library.SanitizeDisplayText(b.DisplayTitle())))
	case "artist":
		aa, ab := a.Artist, b.Artist
		if aa == "" {
			aa = a.AlbumArtist
		}
		if ab == "" {
			ab = b.AlbumArtist
		}
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(aa)), strings.ToLower(library.SanitizeDisplayText(ab)))
	case "album":
		return strings.Compare(strings.ToLower(library.SanitizeDisplayText(a.Album)), strings.ToLower(library.SanitizeDisplayText(b.Album)))
	case "format":
		return strings.Compare(a.Format(), b.Format())
	case "year":
		ya, yb := strings.TrimSpace(a.Year), strings.TrimSpace(b.Year)
		if ya == yb {
			return 0
		}
		if ya == "" {
			return 1
		}
		if yb == "" {
			return -1
		}
		return strings.Compare(ya, yb)
	case "duration":
		switch {
		case a.Duration < b.Duration:
			return -1
		case a.Duration > b.Duration:
			return 1
		}
	}
	return 0
}

// sortHistoryEntries stably sorts entries by field in place; an empty field
// leaves the default order untouched.
func sortHistoryEntries(entries []store.RecentEntry, field string) {
	if strings.TrimSpace(field) == "" {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return compareHistoryTracks(field, entries[i].Track, entries[j].Track) < 0
	})
}

// sortTopPlayedEntries stably sorts entries by field in place.
func sortTopPlayedEntries(entries []store.PlayStatEntry, field string) {
	if strings.TrimSpace(field) == "" {
		return
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return compareHistoryTracks(field, entries[i].Track, entries[j].Track) < 0
	})
}

// runHistory prints the recently-played history newest first (or exports it
// as M3U with --export-out).  A non-empty sortField re-orders entries by
// that shared field first.
func runHistory(st *store.Store, outPath, sortField string, limit int, absolute bool, stdout, stderr io.Writer) int {
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	sortHistoryEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	if outPath != "" {
		if err := writeM3U(trackExporter{label: "history", absolute: absolute}, outPath, tracks); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export history: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", len(tracks), outPath)
		return 0
	}
	for i := range entries {
		tr := &entries[i].Track
		played := "-"
		if !entries[i].PlayedAt.IsZero() {
			played = entries[i].PlayedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path, played)
	}
	_, _ = fmt.Fprintf(stdout, "%d history entries\n", len(entries))
	return 0
}

// runTopPlayed prints the most-played tracks ordered by play count (or
// exports them as M3U with --export-out).
func runTopPlayed(st *store.Store, outPath, sortField string, limit int, absolute bool, stdout, stderr io.Writer) int {
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	sortTopPlayedEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	tracks := make([]library.Track, len(entries))
	for i := range entries {
		tracks[i] = entries[i].Track
	}
	if outPath != "" {
		if err := writeM3U(trackExporter{label: "top played", absolute: absolute}, outPath, tracks); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: export top played: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", len(tracks), outPath)
		return 0
	}
	for i := range entries {
		tr := &entries[i].Track
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%d\n", cliTrackArtist(tr), tr.DisplayTitle(), tr.Path, entries[i].PlayCount)
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", len(entries))
	return 0
}

// historyJSONEntry is the per-track object printed by --history-json.
type historyJSONEntry struct {
	ID       string  `json:"id"`
	Artist   string  `json:"artist"`
	Title    string  `json:"title"`
	Path     string  `json:"path"`
	Duration int64   `json:"duration_ms"`
	Format   string  `json:"format"`
	PlayedAt *string `json:"played_at"`
}

// topPlayedJSONEntry is the per-track object printed by --top-played-json.
type topPlayedJSONEntry struct {
	ID           string  `json:"id"`
	Artist       string  `json:"artist"`
	Title        string  `json:"title"`
	Path         string  `json:"path"`
	Duration     int64   `json:"duration_ms"`
	Format       string  `json:"format"`
	PlayCount    int     `json:"play_count"`
	LastPlayedAt *string `json:"last_played_at"`
}

// jsonTrackFormat returns the track format for JSON output, using "Unknown"
// when the format cannot be determined.
func jsonTrackFormat(tr *library.Track) string {
	if f := tr.Format(); f != "" {
		return f
	}
	return "Unknown"
}

// jsonTimePtr renders a non-zero time as UTC RFC3339, or nil for zero times.
func jsonTimePtr(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// runHistoryJSON prints the recently played tracks as a JSON array in the
// same newest-first order as --history.  An empty history prints [].
func runHistoryJSON(st *store.Store, sortField string, limit int, stdout, stderr io.Writer) int {
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	sortHistoryEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	out := make([]historyJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, historyJSONEntry{
			ID:       tr.ID,
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(tr),
			PlayedAt: jsonTimePtr(entries[i].PlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: history: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runTopPlayedJSON prints the most-played tracks as a JSON array in the same
// play-count-descending order as --top-played.  No statistics prints [].
func runTopPlayedJSON(st *store.Store, sortField string, limit int, stdout, stderr io.Writer) int {
	entries, err := st.TopPlayedTracks(0)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	sortTopPlayedEntries(entries, sortField)
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	out := make([]topPlayedJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, topPlayedJSONEntry{
			ID:           tr.ID,
			Artist:       cliTrackArtist(tr),
			Title:        tr.DisplayTitle(),
			Path:         tr.Path,
			Duration:     tr.Duration.Milliseconds(),
			Format:       jsonTrackFormat(tr),
			PlayCount:    entries[i].PlayCount,
			LastPlayedAt: jsonTimePtr(entries[i].LastPlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: top played: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// scrobbleEntries returns the play history ordered oldest-first.
func scrobbleEntries(st *store.Store) ([]store.RecentEntry, error) {
	entries, err := st.RecentTrackEntries(0)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].PlayedAt.Before(entries[j].PlayedAt)
	})
	return entries, nil
}

// runScrobbleExport prints one "artist<TAB>title<TAB>album<TAB>played_at"
// line per history entry ordered oldest-first, followed by "<N> plays".
func runScrobbleExport(st *store.Store, stdout, stderr io.Writer) int {
	entries, err := scrobbleEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	for i := range entries {
		tr := &entries[i].Track
		played := "-"
		if !entries[i].PlayedAt.IsZero() {
			played = entries[i].PlayedAt.UTC().Format(time.RFC3339)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", cliTrackArtist(tr), tr.DisplayTitle(), library.SanitizeDisplayText(tr.Album), played)
	}
	_, _ = fmt.Fprintf(stdout, "%d plays\n", len(entries))
	return 0
}

// scrobbleJSONEntry is one history entry printed by --scrobble-export-json.
type scrobbleJSONEntry struct {
	Artist   string  `json:"artist"`
	Title    string  `json:"title"`
	Album    string  `json:"album"`
	PlayedAt *string `json:"played_at"`
}

// runScrobbleExportJSON prints the history entries as a JSON array ordered
// oldest-first; empty history prints [].
func runScrobbleExportJSON(st *store.Store, stdout, stderr io.Writer) int {
	entries, err := scrobbleEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	out := make([]scrobbleJSONEntry, 0, len(entries))
	for i := range entries {
		tr := &entries[i].Track
		out = append(out, scrobbleJSONEntry{
			Artist:   cliTrackArtist(tr),
			Title:    tr.DisplayTitle(),
			Album:    library.SanitizeDisplayText(tr.Album),
			PlayedAt: jsonTimePtr(entries[i].PlayedAt),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: scrobble export: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// sessionJSONTrack is the resolved last-played track object in --session-json.
type sessionJSONTrack struct {
	ID     string `json:"id"`
	Artist string `json:"artist"`
	Title  string `json:"title"`
	Path   string `json:"path"`
}

// sessionSummary is the resolved playback session printed by --session and
// --session-json.
type sessionSummary struct {
	State      *tui.SessionState
	Track      *library.Track
	WasPlaying bool
	QueueCount int
}

// resolveSession loads the saved session state and resolves the last track
// against the current library (nil when absent or removed).
func resolveSession(st *store.Store) (sessionSummary, error) {
	out := sessionSummary{State: loadSession(st)}
	out.QueueCount = len(out.State.QueueIDs)
	if out.State.LastTrackID != "" {
		tracks, err := st.AllTracks()
		if err != nil {
			return out, err
		}
		for i := range tracks {
			if tracks[i].ID == out.State.LastTrackID {
				tr := tracks[i]
				out.Track = &tr
				break
			}
		}
	}
	raw, _ := st.GetSetting(store.KeyWasPlaying)
	out.WasPlaying = raw == store.ValWasPlayingYes
	return out, nil
}

// runSessionInfo prints the saved playback session summary.
func runSessionInfo(st *store.Store, stdout, stderr io.Writer) int {
	sum, err := resolveSession(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	trackLine := "-"
	if sum.Track != nil {
		trackLine = fmt.Sprintf("%s - %s (%s)", cliTrackArtist(sum.Track), sum.Track.DisplayTitle(), sum.Track.Path)
	}
	wasPlaying := "no"
	if sum.WasPlaying {
		wasPlaying = "yes"
	}
	volume := "-"
	if sum.State.Volume >= 0 {
		volume = strconv.FormatFloat(sum.State.Volume, 'f', -1, 64)
	}
	chip := sum.State.Chip8Options
	if chip == "" {
		chip = "-"
	}
	_, _ = fmt.Fprintf(stdout, "Last track: %s\n", trackLine)
	_, _ = fmt.Fprintf(stdout, "Position: %s\n", formatTotalDuration(time.Duration(sum.State.LastPositionMs)*time.Millisecond))
	_, _ = fmt.Fprintf(stdout, "Was playing: %s\n", wasPlaying)
	_, _ = fmt.Fprintf(stdout, "Volume: %s\n", volume)
	_, _ = fmt.Fprintf(stdout, "Play mode: %d\n", sum.State.PlayMode)
	_, _ = fmt.Fprintf(stdout, "Lo-fi: %d\n", sum.State.RetroIdx)
	_, _ = fmt.Fprintf(stdout, "Chip options: %s\n", chip)
	_, _ = fmt.Fprintf(stdout, "Queue: %d tracks\n", sum.QueueCount)
	return 0
}

// sessionJSON is the JSON shape printed by --session-json.
type sessionJSON struct {
	LastTrackID  string            `json:"last_track_id"`
	LastTrack    *sessionJSONTrack `json:"last_track"`
	PositionMs   int64             `json:"position_ms"`
	WasPlaying   bool              `json:"was_playing"`
	Volume       *float64          `json:"volume"`
	PlayMode     int               `json:"play_mode"`
	RetroIdx     int               `json:"retro_idx"`
	Chip8Options string            `json:"chip8_options"`
	QueueCount   int               `json:"queue_count"`
}

// runSessionInfoJSON prints the saved playback session as one JSON object.
func runSessionInfoJSON(st *store.Store, stdout, stderr io.Writer) int {
	sum, err := resolveSession(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	res := sessionJSON{
		LastTrackID:  sum.State.LastTrackID,
		PositionMs:   sum.State.LastPositionMs,
		WasPlaying:   sum.WasPlaying,
		PlayMode:     sum.State.PlayMode,
		RetroIdx:     sum.State.RetroIdx,
		Chip8Options: sum.State.Chip8Options,
		QueueCount:   sum.QueueCount,
	}
	if sum.State.Volume >= 0 {
		v := sum.State.Volume
		res.Volume = &v
	}
	if sum.Track != nil {
		res.LastTrack = &sessionJSONTrack{
			ID:     sum.Track.ID,
			Artist: cliTrackArtist(sum.Track),
			Title:  sum.Track.DisplayTitle(),
			Path:   sum.Track.Path,
		}
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: session: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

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
type duplicateReportJSONGroup struct {
	Artist     string                     `json:"artist"`
	Album      string                     `json:"album"`
	Title      string                     `json:"title"`
	BestFormat string                     `json:"best_format"`
	Tracks     []duplicateReportJSONTrack `json:"tracks"`
}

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
type statsJSONResult struct {
	Tracks          int            `json:"tracks"`
	TotalDurationMs int64          `json:"total_duration_ms"`
	TotalSizeBytes  int64          `json:"total_size_bytes"`
	Formats         map[string]int `json:"formats"`
	Playlists       int            `json:"playlists"`
	HistoryEntries  int            `json:"history_entries"`
}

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
func runExportQueue(st *store.Store, path string, absolute bool, stdout, stderr io.Writer) int {
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export queue: %v\n", err)
		return 1
	}
	byID := make(map[string]library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = tracks[i]
	}
	queue := make([]library.Track, 0, len(ids))
	for _, id := range ids {
		if tr, ok := byID[id]; ok {
			queue = append(queue, tr)
		}
	}
	if err := writeM3U(trackExporter{label: "queue", absolute: absolute}, path, queue); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export queue: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", len(queue), path)
	return 0
}

// queueTrackEntries returns the persisted queue IDs in order together with a
// by-ID map of library tracks.  IDs missing from the library stay in the
// returned slice but have no map entry.
func queueTrackEntries(st *store.Store) ([]string, map[string]library.Track, error) {
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		return nil, nil, err
	}
	ids := parseQueueIDs(raw)
	tracks, err := st.AllTracks()
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[string]library.Track, len(tracks))
	for i := range tracks {
		byID[tracks[i].ID] = tracks[i]
	}
	return ids, byID, nil
}

// runQueueTracksList prints the persisted queue's library-present tracks in
// queue order as "artist<TAB>title<TAB>path" lines followed by "<N> tracks".
func runQueueTracksList(st *store.Store, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue tracks: %v\n", err)
		return 1
	}
	n := 0
	for _, id := range ids {
		tr, ok := byID[id]
		if !ok {
			continue
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", cliTrackArtist(&tr), tr.DisplayTitle(), tr.Path)
		n++
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", n)
	return 0
}

// queueJSONTrack is a library-present queue slot printed by --queue-json.
type queueJSONTrack struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
	Missing  bool   `json:"missing"`
}

// queueJSONMissing is a dangling queue ID: only id and missing=true are kept.
type queueJSONMissing struct {
	ID      string `json:"id"`
	Missing bool   `json:"missing"`
}

// runQueueJSON prints the persisted queue as a JSON array in queue order.
// Dangling IDs are kept with only id and missing=true.
func runQueueJSON(st *store.Store, stdout, stderr io.Writer) int {
	ids, byID, err := queueTrackEntries(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue json: %v\n", err)
		return 1
	}
	out := make([]any, 0, len(ids))
	for _, id := range ids {
		tr, ok := byID[id]
		if !ok {
			out = append(out, queueJSONMissing{ID: id, Missing: true})
			continue
		}
		out = append(out, queueJSONTrack{
			ID:       id,
			Artist:   cliTrackArtist(&tr),
			Title:    tr.DisplayTitle(),
			Path:     tr.Path,
			Duration: tr.Duration.Milliseconds(),
			Format:   jsonTrackFormat(&tr),
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: queue json: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runListPlaylists prints one tab-separated "name<TAB>track count" line per
// playlist in display order (Favorites first) and returns the exit code.
func runListPlaylists(st *store.Store, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	for _, pl := range pls {
		_, _ = fmt.Fprintf(stdout, "%s\t%d\n", pl.Name, pl.TrackCount)
	}
	return 0
}

// playlistJSON is the per-playlist object printed by --list-playlists-json.
type playlistJSON struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Tracks    int    `json:"tracks"`
	Duration  int64  `json:"duration_ms"`
	Favorites bool   `json:"favorites"`
}

// runListPlaylistsJSON prints every playlist (Favorites first) as a JSON array.
func runListPlaylistsJSON(st *store.Store, stdout, stderr io.Writer) int {
	pls, err := st.GetPlaylists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	out := make([]playlistJSON, 0, len(pls))
	for _, pl := range pls {
		out = append(out, playlistJSON{
			ID:        pl.ID,
			Name:      pl.Name,
			Tracks:    pl.TrackCount,
			Duration:  pl.TotalDuration.Milliseconds(),
			Favorites: pl.ID == store.FavoritesPlaylistID,
		})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: list playlists: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runImportPlaylist parses the M3U file at path and creates a new playlist
// (named name, or derived from the file name when empty), printing a
// one-line summary.  It returns the process exit code.
func runImportPlaylist(st *store.Store, path, name string, stdout, stderr io.Writer) int {
	paths, err := library.ParseM3U(path)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: read m3u: %v\n", err)
		return 1
	}
	if strings.TrimSpace(name) == "" {
		name = library.M3UImportName(path)
	}
	pl, count, err := st.ImportPlaylist(name, paths)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: import playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Imported %d tracks into %s\n", count, pl.Name)
	return 0
}

// runPlaylistSearchMutation adds (add=true) or removes tracks matching query
// in library default order to/from the named playlist, printing the change
// count.  Already-present tracks are skipped when adding and absent tracks are
// skipped when removing.
func runPlaylistSearchMutation(st *store.Store, name, query string, add, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	matched, err := matchLibraryTracks(st, query)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return 1
	}
	count, err := st.PlaylistTrackCount(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	changed := 0
	for i := range matched {
		id := matched[i].ID
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
			return 1
		}
		if add {
			if in {
				continue
			}
			if dryRun {
				changed++
				continue
			}
			if err := st.AddTrackToPlaylist(pl.ID, id, count); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
				return 1
			}
			count++
			changed++
			continue
		}
		if !in {
			continue
		}
		if dryRun {
			changed++
			continue
		}
		if err := st.RemoveTrackFromPlaylist(pl.ID, id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist search: %v\n", err)
			return 1
		}
		changed++
	}
	if dryRun {
		verb, prep := "remove", "from"
		if add {
			verb, prep = "add", "to"
		}
		_, _ = fmt.Fprintf(stdout, "Would %s %d tracks %s %s\n", verb, changed, prep, playlistDisplayName(pl))
		return 0
	}
	verb, prep := "Removed", "from"
	if add {
		verb, prep = "Added", "to"
	}
	_, _ = fmt.Fprintf(stdout, "%s %d tracks %s %s\n", verb, changed, prep, playlistDisplayName(pl))
	return 0
}

// runExportPlaylist writes the named playlist to a M3U file and prints a
// one-line summary.  It returns the process exit code.  The lookup accepts
// the built-in Favorites name ("favorites") in addition to stored names.
// lookupPlaylistForCLI resolves a playlist by name for the one-shot CLI
// modes.  The literal name "favorites" (case-insensitive) maps to the built-in
// favorites playlist.  Returns ok=false (already reported on stderr) when no
// playlist matches.
func lookupPlaylistForCLI(st *store.Store, name string, stderr io.Writer) (store.Playlist, bool) {
	if strings.EqualFold(name, store.FavoritesPlaylistID) {
		return store.Playlist{ID: store.FavoritesPlaylistID, Name: store.FavoritesPlaylistID}, true
	}
	pl, err := st.GetPlaylistByName(name)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist not found: %s\n", name)
		return store.Playlist{}, false
	}
	return pl, true
}

// runRenamePlaylist renames a user playlist and prints a one-line summary.
// The built-in favorites playlist and the reserved name "favorites" as the
// new name are rejected.
func runRenamePlaylist(st *store.Store, oldName, newName string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, oldName, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename the built-in favorites playlist\n")
		return 1
	}
	newName = strings.TrimSpace(newName)
	if strings.EqualFold(newName, store.FavoritesPlaylistID) {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename a playlist to the reserved name %s\n", newName)
		return 1
	}
	if newName == "" {
		_, _ = fmt.Fprintf(stderr, "music-tui: --rename-to requires a non-empty name\n")
		return 1
	}
	// Dry-run validates the target name exactly like a real rename: renaming
	// to another playlist's name is rejected without printing a preview.
	if existing, err := st.GetPlaylistByName(newName); err == nil && existing.ID != pl.ID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot rename playlist to an existing name: %s\n", newName)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would rename %s to %s\n", pl.Name, newName)
		return 0
	}
	if err := st.RenamePlaylist(pl.ID, newName); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: rename playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Renamed %s to %s\n", pl.Name, newName)
	return 0
}

// runDeletePlaylist deletes a user playlist and prints a one-line summary.
func runDeletePlaylist(st *store.Store, name string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	if pl.ID == store.FavoritesPlaylistID {
		_, _ = fmt.Fprintf(stderr, "music-tui: cannot delete the built-in favorites playlist\n")
		return 1
	}
	if dryRun {
		count, err := st.PlaylistTrackCount(pl.ID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: delete playlist: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Would delete playlist %s with %d tracks\n", pl.Name, count)
		return 0
	}
	if err := st.DeletePlaylist(pl.ID); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: delete playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Deleted playlist %s\n", pl.Name)
	return 0
}

// resolveCLITrackIDs maps the --track paths to library track IDs in parameter
// order using the same path rules as --queue.  Any invalid, unsupported or
// unknown path aborts the whole command (reported on stderr) before anything
// is written.
func resolveCLITrackIDs(st *store.Store, paths []string, stderr io.Writer) ([]string, bool) {
	tracks, err := st.AllTracks()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
		return nil, false
	}
	byPath := make(map[string]string, len(tracks))
	for i := range tracks {
		byPath[filepath.Clean(tracks[i].Path)] = tracks[i].ID
	}
	ids := make([]string, 0, len(paths))
	for _, raw := range paths {
		p := filepath.Clean(strings.TrimSpace(raw))
		if p == "" || p == "." || !library.IsSupportedAudio(p) {
			_, _ = fmt.Fprintf(stderr, "music-tui: not an audio file: %s\n", raw)
			return nil, false
		}
		id, ok := byPath[p]
		if !ok {
			_, _ = fmt.Fprintf(stderr, "music-tui: track not in library: %s\n", raw)
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

// runPlaylistTracks prints the tracks of the named playlist one
// "artist<TAB>title<TAB>path" line each, followed by "<N> tracks".
func runPlaylistTracks(st *store.Store, name string, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	for i := range tracks {
		tr := &tracks[i]
		artist := ""
		if tr.Artist != "" {
			artist = library.SanitizeDisplayText(tr.Artist)
		} else if tr.AlbumArtist != "" {
			artist = library.SanitizeDisplayText(tr.AlbumArtist)
		}
		_, _ = fmt.Fprintf(stdout, "%s\t%s\t%s\n", artist, tr.DisplayTitle(), tr.Path)
	}
	_, _ = fmt.Fprintf(stdout, "%d tracks\n", len(tracks))
	return 0
}

// playlistTrackJSON is the per-track object printed by --playlist-tracks-json.
type playlistTrackJSON struct {
	ID       string `json:"id"`
	Artist   string `json:"artist"`
	Title    string `json:"title"`
	Path     string `json:"path"`
	Duration int64  `json:"duration_ms"`
	Format   string `json:"format"`
}

// runPlaylistTracksJSON prints the named playlist's tracks as a JSON array in
// playlist order.  An empty playlist prints [].
func runPlaylistTracksJSON(st *store.Store, name string, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	out := make([]playlistTrackJSON, 0, len(tracks))
	for i := range tracks {
		out = append(out, playlistTrackJSONFrom(&tracks[i]))
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: playlist tracks: %v\n", err)
		return 1
	}
	_, _ = stdout.Write(append(data, '\n'))
	return 0
}

// runPlaylistAddTracks appends the tracks matching paths to the named
// playlist in parameter order, skipping tracks already in the playlist.
func runPlaylistAddTracks(st *store.Store, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	added := 0
	if dryRun {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			in, err := st.IsTrackInPlaylist(pl.ID, id)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
				return 1
			}
			if !in {
				added++
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would add %d tracks to %s\n", added, pl.Name)
		return 0
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
			return 1
		}
		if in {
			continue
		}
		count, _ := st.PlaylistTrackCount(pl.ID)
		if err := st.AddTrackToPlaylist(pl.ID, id, count); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist add: %v\n", err)
			return 1
		}
		added++
	}
	_, _ = fmt.Fprintf(stdout, "Added %d tracks to %s\n", added, pl.Name)
	return 0
}

// runPlaylistRemoveTracks removes the tracks matching paths from the named
// playlist, skipping tracks that are not in it.
func runPlaylistRemoveTracks(st *store.Store, name string, paths []string, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	removed := 0
	if dryRun {
		seen := make(map[string]struct{}, len(ids))
		for _, id := range ids {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			in, err := st.IsTrackInPlaylist(pl.ID, id)
			if err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
				return 1
			}
			if in {
				removed++
			}
		}
		_, _ = fmt.Fprintf(stdout, "Would remove %d tracks from %s\n", removed, pl.Name)
		return 0
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		in, err := st.IsTrackInPlaylist(pl.ID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
			return 1
		}
		if !in {
			continue
		}
		if err := st.RemoveTrackFromPlaylist(pl.ID, id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: playlist remove: %v\n", err)
			return 1
		}
		removed++
	}
	_, _ = fmt.Fprintf(stdout, "Removed %d tracks from %s\n", removed, pl.Name)
	return 0
}

func runExportPlaylist(st *store.Store, name, outPath, query string, absolute bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: load playlist: %v\n", err)
		return 1
	}
	if strings.TrimSpace(query) != "" {
		tracks = filterTracksByQuery(tracks, query)
	}
	if outPath == "" {
		outPath = defaultExportPath(name)
	}
	if err := writeM3U(trackExporter{label: "playlist", absolute: absolute}, outPath, tracks); err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: export playlist: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "Exported %d tracks to %s\n", len(tracks), outPath)
	return 0
}

// resolveMusicDir returns a sensible default music directory.
func resolveMusicDir(arg string) string {
	if arg != "" {
		return arg
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	musicPath := filepath.Join(home, "Music")
	if info, err := os.Stat(musicPath); err == nil && info.IsDir() {
		return musicPath
	}
	return "."
}
