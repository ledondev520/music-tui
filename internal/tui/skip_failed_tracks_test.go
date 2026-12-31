package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
)

func skipFailTestApp() *App {
	a := testApp(
		library.Track{ID: "a", Title: "A", Path: "/missing/a.mp3"},
		library.Track{ID: "b", Title: "B", Path: "/missing/b.mp3"},
		library.Track{ID: "c", Title: "C", Path: "/missing/c.mp3"},
	)
	a.currentTrack = &a.tracks[0]
	// The zero-value Player fails PlaySource on the missing files above.
	a.player = &audio.Player{}
	return a
}

func TestAutoAdvanceSkipsFailedTracks(t *testing.T) {
	a := skipFailTestApp()
	// First failure (a): chain advances automatically, since b and c remain.
	res := playResultMsg{err: errPlay{}, trackID: "a", auto: true}
	_, cmd := a.Update(res)
	if cmd == nil {
		t.Fatal("no follow-up command after automatic failure")
	}
	msg := cmd()
	pr, ok := msg.(playResultMsg)
	if !ok {
		t.Fatalf("follow-up msg = %T, want playResultMsg", msg)
	}
	if pr.trackID != "b" || !pr.auto {
		t.Fatalf("follow-up = %+v, want auto attempt of b", pr)
	}
	if a.statusMsg != "" {
		t.Fatalf("intermediate failure showed status: %q", a.statusMsg)
	}
	// Second failure (b) skips to c.
	_, cmd = a.Update(pr)
	if cmd == nil {
		t.Fatal("no follow-up after b failure")
	}
	pr2 := cmd().(playResultMsg)
	if pr2.trackID != "c" || !pr2.auto {
		t.Fatalf("follow-up = %+v, want auto attempt of c", pr2)
	}
	// c fails too: chain exhausted, show localized error and clear state.
	_, cmd = a.Update(pr2)
	if cmd != nil {
		t.Fatalf("exhausted chain issued command %v", cmd)
	}
	if a.statusMsg != T("playback_error")+": boom" && a.statusMsg == "" {
		t.Fatalf("status = %q, want playback error", a.statusMsg)
	}
	if a.playFailTried != nil {
		t.Fatal("failure record not cleared after exhaustion")
	}
}

func TestAutoAdvanceSingleModeDoesNotRetrySameTrack(t *testing.T) {
	a := skipFailTestApp()
	a.playMode = playModeSingle
	a.currentTrack = &a.tracks[0]
	pr := playResultMsg{err: errPlay{}, trackID: "a", auto: true}
	_, cmd := a.Update(pr)
	if cmd != nil {
		t.Fatal("single play mode retried the failed track")
	}
	if a.playFailTried != nil {
		t.Fatal("failure record not cleared")
	}
	if a.statusMsg == "" {
		t.Fatal("missing error status")
	}
}

func TestAutoAdvanceSkipsBadQueueEntryAndKeepsRest(t *testing.T) {
	a := skipFailTestApp()
	a.ids = []string{"a", "c"}
	a.activeOvl = overlayQueue
	// Queue head "a" fails: it is dropped and "c" is tried next.
	pr := playResultMsg{err: errPlay{}, trackID: "a", auto: true}
	_, cmd := a.Update(pr)
	if cmd == nil {
		t.Fatal("no follow-up after bad queue head")
	}
	next := cmd().(playResultMsg)
	if next.trackID != "c" || !next.auto {
		t.Fatalf("next = %+v, want auto c", next)
	}
	// The popped queue head "c" is now playing; the queue is empty.
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want empty", a.ids)
	}
}

func TestManualPlayFailureDoesNotSkip(t *testing.T) {
	a := skipFailTestApp()
	pr := playResultMsg{err: errPlay{}, trackID: "a", auto: false}
	_, cmd := a.Update(pr)
	if cmd != nil {
		t.Fatal("manual failure triggered automatic skip")
	}
	if a.playFailTried != nil {
		t.Fatal("manual failure recorded skipped tracks")
	}
	if a.statusMsg == "" {
		t.Fatal("missing error status")
	}
}

func TestSuccessfulPlayClearsFailureRecord(t *testing.T) {
	a := skipFailTestApp()
	a.playFailTried = map[string]bool{"a": true}
	tr := a.tracks[1]
	a.Update(playResultMsg{track: &tr, trackID: "b"})
	if a.playFailTried != nil {
		t.Fatal("successful play did not clear failure record")
	}
}

// errPlay is a tiny error type for failure-chain tests.
type errPlay struct{}

func (errPlay) Error() string { return "boom" }

func TestAutoPlayCommandMarksResultAuto(t *testing.T) {
	a := skipFailTestApp()
	cmd := a.cmdPlayTrackValueAuto(a.tracks[1], true)
	if cmd == nil {
		t.Fatal("nil command")
	}
	msg, ok := cmd().(playResultMsg)
	if !ok {
		t.Skip("environment opened a player source successfully; skipping")
	}
	if msg.trackID != "b" || !msg.auto {
		t.Fatalf("msg = %+v, want auto failure for b", msg)
	}
}
