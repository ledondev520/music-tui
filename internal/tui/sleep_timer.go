package tui

import (
	"fmt"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
)

// sleepTimerPresets lists the sleep-timer steps in minutes.  Index 0 means
// the timer is off; cycling advances through 15, 30 and 60 minutes and wraps
// back to off.
var sleepTimerPresets = [4]time.Duration{
	0,
	15 * time.Minute,
	30 * time.Minute,
	60 * time.Minute,
}

// cycleSleepTimer advances to the next sleep-timer preset.  Setting a preset
// arms an absolute deadline; returning to off clears it.  A localised status
// message confirms the new state for two seconds.
func (a *App) cycleSleepTimer() {
	next := (a.sleepPresetIdx + 1) % len(sleepTimerPresets)
	d := sleepTimerPresets[next]
	now := time.Now()
	if d == 0 {
		a.sleepPresetIdx = 0
		a.sleepEnd = time.Time{}
		a.statusMsg = T("sleep_timer_off")
	} else {
		a.sleepPresetIdx = next
		a.sleepEnd = now.Add(d)
		a.statusMsg = fmt.Sprintf(T("sleep_timer_set"), formatSleepRemaining(d))
	}
	a.statusMsgExpiry = now.Add(statusMsgDuration)
}

// cancelSleepTimer clears an active sleep timer and shows a confirmation.
// Playback state is left untouched.
func (a *App) cancelSleepTimer() {
	a.clearSleepTimer()
	a.statusMsg = T("sleep_timer_cancelled")
	a.statusMsgExpiry = time.Now().Add(statusMsgDuration)
}

// clearSleepTimer drops the timer state without touching the status bar.
func (a *App) clearSleepTimer() {
	a.sleepPresetIdx = 0
	a.sleepEnd = time.Time{}
}

// checkSleepTimer pauses playback when an armed sleep timer has reached its
// deadline.  It is called from the tickMsg handler so no extra goroutine or
// timer is needed.  If playback is not active the timer is still cleared and
// the expired notice is shown.
func (a *App) checkSleepTimer(now time.Time) {
	if a.sleepEnd.IsZero() || now.Before(a.sleepEnd) {
		return
	}
	a.clearSleepTimer()
	if a.player != nil && a.player.State() == audio.StatePlaying {
		a.player.Pause()
	}
	a.statusMsg = T("sleep_timer_done")
	a.statusMsgExpiry = now.Add(statusMsgDuration)
}

// sleepTimerActive reports whether a sleep timer is currently armed.
func (a *App) sleepTimerActive() bool {
	return !a.sleepEnd.IsZero()
}

// formatSleepRemaining renders d as a whole-minute countdown rounded up so a
// freshly armed 15-minute timer reads "15m" until the first minute elapses.
func formatSleepRemaining(d time.Duration) string {
	if d <= 0 {
		return "0m"
	}
	mins := int((d + time.Minute - 1) / time.Minute)
	return fmt.Sprintf("%dm", mins)
}

// sleepTimerChip returns the padded countdown text (" Sleep 14m ") for the
// active timer at now, or "" when no timer is armed.
func (a *App) sleepTimerChip(now time.Time) string {
	if !a.sleepTimerActive() {
		return ""
	}
	return " " + fmt.Sprintf(T("sleep_timer_chip"), formatSleepRemaining(a.sleepEnd.Sub(now))) + " "
}
