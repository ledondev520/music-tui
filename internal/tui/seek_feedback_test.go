package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/audio"
)

func TestCmdSeekEmitsPositionMessage(t *testing.T) {
	a := &App{}
	cmd := a.cmdSeek(seekStep)
	if cmd == nil {
		t.Fatal("cmdSeek returned nil")
	}
	if _, ok := cmd().(noopMsg); !ok {
		t.Fatal("nil player should return noopMsg")
	}
}

func TestFormatSeekStatus(t *testing.T) {
	old := ActiveLang()
	defer SetLang(old)
	SetLang(LangEN)
	if got := formatSeekStatus(15*time.Second, 3*time.Minute+20*time.Second); got != "Seeked to 00:15 / 03:20" {
		t.Fatalf("EN = %q", got)
	}
	SetLang(LangZH)
	if got := formatSeekStatus(0, time.Minute); got != "已定位到 00:00 / 01:00" {
		t.Fatalf("ZH = %q", got)
	}
}

func TestSeekDoneMsgSetsTransientStatus(t *testing.T) {
	a := badgeTestApp()
	a.framePlayback.state = audio.StatePlaying
	a.Update(seekDoneMsg{pos: 15 * time.Second, dur: 3*time.Minute + 20*time.Second})
	if a.statusMsg != formatSeekStatus(15*time.Second, 3*time.Minute+20*time.Second) {
		t.Fatalf("statusMsg = %q", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("statusMsgExpiry not set")
	}
	bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(bar, "00:15 / 03:20") {
		t.Fatalf("status bar missing seek message: %q", bar)
	}
}

func TestSeekStatusShownAtBoundary(t *testing.T) {
	a := badgeTestApp()
	a.framePlayback.state = audio.StatePlaying
	// Already at the start: seeking back keeps position 0 and still reports.
	a.Update(seekDoneMsg{pos: 0, dur: 3 * time.Minute})
	bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if !strings.Contains(bar, "00:00 / 03:00") {
		t.Fatalf("boundary seek status missing: %q", bar)
	}
}

func TestSeekStatusTruncatesOnNarrowTerminal(t *testing.T) {
	a := badgeTestApp()
	a.W = 40
	a.Update(seekDoneMsg{pos: 10 * time.Second, dur: time.Hour})
	bar := auditANSI.ReplaceAllString(a.renderStatusBar(), "")
	if got := strWidth(bar); got > a.W {
		t.Fatalf("status bar width %d > %d: %q", got, a.W, bar)
	}
}
