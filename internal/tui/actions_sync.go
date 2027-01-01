package tui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// ── Library sync ──────────────────────────────────────────────────────────────

// cmdSyncLibrary runs an incremental sync of a.musicDir against the database,
// then reloads the full track list and sends a scanDoneMsg.
// Any sync error is surfaced in the status bar via scanDoneMsg.err.
func (a *App) cmdSyncLibrary() tea.Cmd {
	if a.st == nil || a.musicDir == "" {
		return nil
	}
	dir := a.musicDir
	st := a.st
	send := a.scanSend

	// Cancel any previous scan before starting a new one.
	if a.scanCancel != nil {
		a.scanCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.scanCancel = cancel

	return func() tea.Msg {
		defer cancel()
		coverDir, _ := store.CoverCacheDir()
		var lastSend time.Time
		onProgress := func(done, total int) {
			if send == nil {
				return
			}
			now := time.Now()
			if done < total && !lastSend.IsZero() && now.Sub(lastSend) < scanProgressInterval {
				return
			}
			lastSend = now
			send(scanProgressMsg{done: done, total: total})
		}
		_, _, _, syncErr := store.SyncDir(ctx, dir, st, coverDir, onProgress)
		tracks, dbErr := st.AllTracks()
		if dbErr != nil {
			return scanDoneMsg{err: dbErr}
		}
		// Return tracks even when syncErr is non-nil: we show whatever is in
		// the DB and surface the sync error in the status bar.
		if len(tracks) == 0 {
			tracks = []library.Track{} // always non-nil slice
		}
		return scanDoneMsg{tracks: tracks, err: syncErr}
	}
}

// cmdPruneMissingFiles removes library tracks whose file path is empty or
// missing from disk, then reloads the full track list through scanDoneMsg
// with a localized summary (or the no-missing-files notice).
func (a *App) cmdPruneMissingFiles() tea.Cmd {
	if a.st == nil {
		return nil
	}
	st := a.st
	tracks := append([]library.Track(nil), a.tracks...)
	return func() tea.Msg {
		existing := make(map[string]struct{}, len(tracks))
		missing := 0
		for i := range tracks {
			p := strings.TrimSpace(tracks[i].Path)
			if p == "" {
				missing++
				continue
			}
			if _, err := os.Stat(p); err != nil {
				missing++
				continue
			}
			existing[tracks[i].Path] = struct{}{}
		}
		if missing == 0 {
			return scanDoneMsg{tracks: tracks, statusMsg: T("prune_missing_none")}
		}
		removed, err := st.PruneMissing(existing)
		if err != nil {
			return scanDoneMsg{tracks: tracks, err: err}
		}
		all, dbErr := st.AllTracks()
		if dbErr != nil {
			return scanDoneMsg{err: dbErr}
		}
		if all == nil {
			all = []library.Track{}
		}
		return scanDoneMsg{tracks: all, statusMsg: fmt.Sprintf(T("prune_missing_removed"), removed)}
	}
}

// scanProgressInterval throttles scan progress messages so large libraries do
// not flood the update loop.
const scanProgressInterval = 200 * time.Millisecond

// scanProgressMsg reports how many files the active scan has processed.
type scanProgressMsg struct {
	done  int
	total int
}
