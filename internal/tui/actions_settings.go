package tui

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lonsty/music-tui/internal/library"
)

// ── Volume ────────────────────────────────────────────────────────────────────

// volumeStep is the amount by which volume changes on each key press.
const volumeStep = 0.1

// maxVolume is the upper limit of the volume knob (2.0 = +6 dB boost above unity gain).
const maxVolume = 2.0

// clampVolume keeps v in [0.0, maxVolume].
func clampVolume(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > maxVolume {
		return maxVolume
	}
	return v
}

// applyVolume writes the already-clamped volume to the player (when present).
func (a *App) applyVolume() {
	if a.player != nil {
		a.player.SetVolume(a.volume)
	}
}

// adjustVolume changes the volume by delta, clamps it, and applies it to the player.
// When muted with a saved pre-mute level, raising the volume restores that
// level in one step (and clears the saved value so a later unmute does not
// jump to a stale value); lowering while muted is a no-op.
func (a *App) adjustVolume(delta float64) {
	if a.volume == 0 && a.preMuteVolume > 0 {
		if delta <= 0 {
			return
		}
		a.volume = clampVolume(a.preMuteVolume)
		a.preMuteVolume = 0
		a.applyVolume()
		a.showVolumeStatus()
		return
	}
	a.volume = clampVolume(a.volume + delta)
	a.applyVolume()
	a.showVolumeStatus()
}

// toggleMute mutes playback (volume → 0) or restores the volume saved before
// muting. When the volume is already 0 without a saved level, it restores the
// default 1.0 so the action always has a visible effect.
func (a *App) toggleMute() {
	if a.volume > 0 {
		a.preMuteVolume = a.volume
		a.volume = 0
	} else {
		if a.preMuteVolume > 0 {
			a.volume = clampVolume(a.preMuteVolume)
		} else {
			a.volume = 1.0
		}
		a.preMuteVolume = 0
	}
	a.applyVolume()
	a.showVolumeStatus()
}

// volumeStatusText returns the localised transient status-bar text for the
// current volume: "Muted" at 0, otherwise "Volume NN%" (or "Volume 100%+"
// above unity gain).  Both languages use the same percent scale as the
// control-bar volume readout.
func (a *App) volumeStatusText() string {
	if a.volume <= 0 {
		return T("volume_muted_status")
	}
	return fmt.Sprintf(T("volume_status"), formatVolumePercent(a.volume))
}

// showVolumeStatus sets the transient status-bar volume feedback for the
// standard status-message window.
func (a *App) showVolumeStatus() {
	a.statusMsg = a.volumeStatusText()
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// ── Lyrics ────────────────────────────────────────────────────────────────────

// lyricsNetTimeout is the maximum time allowed for an online lyrics fetch.
// Local file lookups complete immediately; this guard applies to HTTP calls.
const lyricsNetTimeout = 10 * time.Second

// cmdLoadLyrics asynchronously loads lyrics for track using the configured
// provider chain (local files → cached lrclib.net).
//
// Any in-flight request started by a previous call is cancelled before the new
// one begins, preventing stale responses from polluting the current track state.
// The result is delivered via lyricsLoadedMsg; lines is nil when nothing found.
func (a *App) cmdLoadLyrics(track library.Track) tea.Cmd {
	// Cancel the previous in-flight request before starting a new one.
	if a.netCancel != nil {
		a.netCancel()
	}
	if a.provider == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), lyricsNetTimeout)
	a.netCancel = cancel

	id := track.ID
	gen := a.lyricsGen
	p := a.provider // capture; safe — provider is read-only after NewApp
	st := a.st
	return func() tea.Msg {
		defer cancel()
		lines, err := p.Fetch(ctx, track)
		return lyricsLoadedMsg{
			gen:     gen,
			trackID: id,
			lines:   lines,
			offset:  loadLyricsOffset(st, id),
			err:     err,
		}
	}
}
