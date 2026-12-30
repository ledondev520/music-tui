// Command music-tui is a terminal music player for local audio files.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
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
	run, musicDirArg, code := parseArgs(os.Args[1:], os.Stdout, os.Stderr)
	if !run {
		os.Exit(code)
	}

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
	st, err := store.Open(filepath.Join(dataDir, "music-tui.db"))
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open database: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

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
func parseArgs(args []string, out, errOut io.Writer) (run bool, musicDir string, code int) {
	fs := flag.NewFlagSet("music-tui", flag.ContinueOnError)
	fs.SetOutput(errOut)
	showVersion := fs.Bool("version", false, "print version and exit")
	fs.BoolVar(showVersion, "v", false, "print version and exit")
	showHelp := fs.Bool("help", false, "print usage and exit")
	fs.BoolVar(showHelp, "h", false, "print usage and exit")
	fs.Usage = func() {
		usage := "Usage: music-tui [music-dir]\n\n" +
			"Options:\n" +
			"  -h, --help       print this help and exit\n" +
			"  -v, --version    print version and exit\n"
		_, _ = io.WriteString(out, usage)
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return false, "", 0
		}
		return false, "", 2
	}
	if *showHelp {
		fs.Usage()
		return false, "", 0
	}
	if *showVersion {
		_, _ = fmt.Fprintf(out, "music-tui %s\n", resolveVersion())
		return false, "", 0
	}
	rest := fs.Args()
	if len(rest) > 1 {
		_, _ = fmt.Fprintf(errOut, "music-tui: too many arguments\n")
		return false, "", 2
	}
	if len(rest) == 1 {
		musicDir = rest[0]
	}
	return true, musicDir, 0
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
