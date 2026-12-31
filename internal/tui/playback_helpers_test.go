package tui

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/music-tui/internal/audio"
	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

// writePCMTestWAV writes a minimal valid 16-bit mono PCM WAV file and
// returns its path.  The file is decoded by the same LocalSource decoder
// used in production, so a zero-value audio.Player can load it without an
// audio device (speaker is not initialised; mixer operations are no-ops).
func writePCMTestWAV(t *testing.T, samples, sampleRate int) string {
	t.Helper()
	const (
		channels   = 1
		bitsPer    = 16
		blockAlign = channels * bitsPer / 8
	)
	dataSize := samples * blockAlign
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(36+dataSize))
	b.WriteString("WAVE")
	b.WriteString("fmt ")
	_ = binary.Write(&b, binary.LittleEndian, uint32(16))
	_ = binary.Write(&b, binary.LittleEndian, uint16(1))
	_ = binary.Write(&b, binary.LittleEndian, uint16(channels))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&b, binary.LittleEndian, uint32(sampleRate*blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(blockAlign))
	_ = binary.Write(&b, binary.LittleEndian, uint16(bitsPer))
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(dataSize))
	for i := 0; i < samples; i++ {
		_ = binary.Write(&b, binary.LittleEndian, int16(0))
	}
	path := filepath.Join(t.TempDir(), "tone.wav")
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatalf("write wav: %v", err)
	}
	return path
}

// loadedTestPlayer returns a zero-value audio.Player with path loaded as a
// two-second 44.1 kHz stream.
func loadedTestPlayer(t *testing.T, path string) *audio.Player {
	t.Helper()
	p := &audio.Player{}
	if err := p.PlaySource(audio.LocalSource{Path: path}); err != nil {
		t.Fatalf("PlaySource: %v", err)
	}
	return p
}

func TestCmdSeekClampsAndReports(t *testing.T) {
	wav := writePCMTestWAV(t, 88200, 44100) // 2 seconds
	a := &App{player: loadedTestPlayer(t, wav)}

	// Forward seek within range.
	msg, ok := a.cmdSeek(time.Second)().(seekDoneMsg)
	if !ok {
		t.Fatal("cmdSeek did not return seekDoneMsg")
	}
	if msg.pos != time.Second || msg.dur != 2*time.Second {
		t.Fatalf("seek +1s = %+v, want pos 1s dur 2s", msg)
	}
	// Backward past the start clamps to 0.
	msg = a.cmdSeek(-5 * time.Second)().(seekDoneMsg)
	if msg.pos != 0 {
		t.Fatalf("seek -5s = %v, want 0", msg.pos)
	}
	// Forward past the end clamps to duration.
	msg = a.cmdSeek(10 * time.Second)().(seekDoneMsg)
	if msg.pos != 2*time.Second || msg.dur != 2*time.Second {
		t.Fatalf("seek +10s = %+v, want pos=dur=2s", msg)
	}
}

func TestCmdSeekWithoutStreamReportsTarget(t *testing.T) {
	// Zero player: Position/Duration are 0 and Seek is a nil-stream no-op, so
	// target is not clamped by a zero duration.
	a := &App{player: &audio.Player{}}
	msg, ok := a.cmdSeek(seekStep)().(seekDoneMsg)
	if !ok {
		t.Fatal("cmdSeek did not return seekDoneMsg")
	}
	if msg.pos != seekStep || msg.dur != 0 {
		t.Fatalf("seek = %+v, want pos %v dur 0", msg, seekStep)
	}
}

func TestCmdSeekAndResumeResumesPaused(t *testing.T) {
	wav := writePCMTestWAV(t, 88200, 44100)
	p := loadedTestPlayer(t, wav)
	p.Pause()
	if p.State() != audio.StatePaused {
		t.Fatalf("state = %v, want paused", p.State())
	}
	a := &App{player: p}
	if _, ok := a.cmdSeekAndResume(500 * time.Millisecond)().(noopMsg); !ok {
		t.Fatal("cmdSeekAndResume did not return noopMsg")
	}
	if p.State() != audio.StatePlaying {
		t.Fatalf("state = %v, want playing after seek-and-resume", p.State())
	}
	if got := p.Position(); got != 500*time.Millisecond {
		t.Fatalf("position = %v, want 500ms", got)
	}
	// A stopped player is not resumed.
	stopped := &audio.Player{}
	b := &App{player: stopped}
	if _, ok := b.cmdSeekAndResume(time.Second)().(noopMsg); !ok {
		t.Fatal("cmdSeekAndResume on stopped player did not return noopMsg")
	}
	if stopped.State() != audio.StateStopped {
		t.Fatalf("stopped player state = %v, want stopped", stopped.State())
	}
}

func TestCmdTogglePauseCyclesState(t *testing.T) {
	if cmd := (&App{}).cmdTogglePause(); cmd != nil {
		t.Fatal("nil player should return nil command")
	}
	wav := writePCMTestWAV(t, 44100, 44100)
	p := loadedTestPlayer(t, wav)
	a := &App{player: p}
	if _, ok := a.cmdTogglePause()().(noopMsg); !ok {
		t.Fatal("toggle did not return noopMsg")
	}
	if p.State() != audio.StatePaused {
		t.Fatalf("state = %v, want paused", p.State())
	}
	a.cmdTogglePause()()
	if p.State() != audio.StatePlaying {
		t.Fatalf("state = %v, want playing", p.State())
	}
}

func TestCmdPlayPrevOrder(t *testing.T) {
	if cmd := testApp().cmdPlayPrev(); cmd != nil {
		t.Fatal("empty list should return nil")
	}
	wav := writePCMTestWAV(t, 44100, 44100)
	tracks := []library.Track{
		{ID: "a", Title: "A", Path: wav},
		{ID: "b", Title: "B", Path: wav},
		{ID: "c", Title: "C", Path: wav},
	}
	a := testApp(tracks...)
	a.player = &audio.Player{}
	// From the first track, prev wraps to the last.
	a.currentTrack = &a.tracks[0]
	msg, ok := a.cmdPlayPrev()().(playResultMsg)
	if !ok || msg.trackID != "c" {
		t.Fatalf("prev from first = %+v, want c", msg)
	}
	// From the last track, prev is the middle one.
	a.currentTrack = &a.tracks[2]
	msg = a.cmdPlayPrev()().(playResultMsg)
	if msg.trackID != "b" {
		t.Fatalf("prev from last = %q, want b", msg.trackID)
	}
	// Current track hidden by filter: prev starts from the top and wraps.
	a.currentTrack = &library.Track{ID: "hidden", Title: "H", Path: wav}
	msg = a.cmdPlayPrev()().(playResultMsg)
	if msg.trackID != "c" {
		t.Fatalf("prev for hidden track = %q, want c", msg.trackID)
	}
}

func TestNextUntriedCandidateByMode(t *testing.T) {
	wav := writePCMTestWAV(t, 44100, 44100)
	mk := func() *App {
		a := testApp(
			library.Track{ID: "a", Title: "A", Path: wav},
			library.Track{ID: "b", Title: "B", Path: wav},
			library.Track{ID: "c", Title: "C", Path: wav},
		)
		a.player = &audio.Player{}
		a.playFailTried = map[string]bool{}
		return a
	}
	// Empty list and single mode never advance.
	if cmd, ok := testApp().nextUntriedCandidate("a"); ok || cmd != nil {
		t.Fatal("empty list should return no candidate")
	}
	a := mk()
	a.playMode = playModeSingle
	if _, ok := a.nextUntriedCandidate("a"); ok {
		t.Fatal("single mode should not retry")
	}
	// Sequential: next after failed, skipping tried; unknown failed starts at top.
	a = mk()
	a.playFailTried["b"] = true
	if _, ok := a.nextUntriedCandidate("a"); !ok {
		t.Fatal("sequential should pick c after skipping b")
	}
	a.playFailTried["c"] = true
	if _, ok := a.nextUntriedCandidate("a"); ok {
		t.Fatal("sequential should exhaust after a, b, c")
	}
	a = mk()
	if _, ok := a.nextUntriedCandidate("unknown"); !ok {
		t.Fatal("sequential with unknown failedID should start at the top")
	}
	// Loop wraps around to the first untried track.
	a = mk()
	a.playMode = playModeLoop
	a.playFailTried["a"] = false
	if _, ok := a.nextUntriedCandidate("c"); !ok {
		t.Fatal("loop should wrap to a")
	}
	// Loop never retries the failed track itself: with b failed only its
	// next and previous neighbours are candidates (c then a).
	a = mk()
	a.playMode = playModeLoop
	a.playFailTried = map[string]bool{"b": true}
	cmd, ok := a.nextUntriedCandidate("b")
	if !ok || cmd().(playResultMsg).trackID != "c" {
		t.Fatal("loop should try c after b failed")
	}
	a.playFailTried = map[string]bool{"b": true, "c": true}
	if _, ok := a.nextUntriedCandidate("b"); !ok {
		t.Fatal("loop should wrap to a when c is tried")
	}
	a.playFailTried = map[string]bool{"a": true, "b": true, "c": true}
	if _, ok := a.nextUntriedCandidate("b"); ok {
		t.Fatal("loop should exhaust when all others tried")
	}
	// Random uses the shuffle order, starting after failedID.
	a = mk()
	a.playMode = playModeRandom
	a.shuffleIDs = []string{"c", "a", "b"}
	cmd, ok = a.nextUntriedCandidate("a")
	if !ok {
		t.Fatal("random should pick next shuffled track")
	}
	msg := cmd().(playResultMsg)
	if msg.trackID != "b" {
		t.Fatalf("random candidate = %+v, want b", msg)
	}
	a.playFailTried = map[string]bool{"b": true}
	a.shuffleIDs = []string{"a", "b", "c"}
	cmd, ok = a.nextUntriedCandidate("a")
	if !ok || cmd().(playResultMsg).trackID != "c" {
		t.Fatal("random should skip tried tracks")
	}
	a.playFailTried = map[string]bool{"a": true, "b": true, "c": true}
	if _, ok := a.nextUntriedCandidate("a"); ok {
		t.Fatal("random should exhaust when all tried")
	}
	// Empty shuffle order is rebuilt from the visible list.
	a = mk()
	a.playMode = playModeRandom
	a.shuffleIDs = nil
	if _, ok := a.nextUntriedCandidate("a"); !ok {
		t.Fatal("random with empty shuffle order should rebuild and pick")
	}
}

func TestApplyVolumeAndStopPlayerWithPlayer(t *testing.T) {
	wav := writePCMTestWAV(t, 44100, 44100)
	p := loadedTestPlayer(t, wav)
	a := &App{player: p}
	a.volume = 0.5
	a.applyVolume()
	// No assertion on the unexported volume field; ensure no panic and the
	// player remains usable.
	if p.State() != audio.StatePlaying {
		t.Fatalf("state = %v, want playing", p.State())
	}
	a.stopPlayer()
	if p.State() != audio.StateStopped {
		t.Fatalf("state after stopPlayer = %v, want stopped", p.State())
	}
	// Nil player paths are no-ops.
	nilApp := &App{}
	nilApp.applyVolume()
	nilApp.stopPlayer()
}

func TestCmdQuitSavesSessionThenStops(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "session.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	wav := writePCMTestWAV(t, 44100, 44100)
	p := loadedTestPlayer(t, wav)
	tr := library.Track{ID: "t1", Title: "T", Path: wav}
	a := &App{player: p, st: st}
	a.currentTrack = &tr
	a.volume = 0.9
	a.playMode = playModeLoop
	cmd := a.cmdQuit()
	if cmd == nil {
		t.Fatal("cmdQuit returned nil")
	}
	// tea.Sequence returns an unexported batch type; reflect over the
	// slice of commands it carries.
	batch := reflect.ValueOf(cmd())
	if batch.Kind() != reflect.Slice || batch.Len() != 2 {
		t.Fatalf("cmdQuit msg = %T (len %d), want 2-step batch", cmd(), batch.Len())
	}
	steps := make([]tea.Cmd, 0, batch.Len())
	for i := 0; i < batch.Len(); i++ {
		steps = append(steps, batch.Index(i).Interface().(tea.Cmd))
	}
	steps[0]()
	if p.State() != audio.StateStopped {
		t.Fatalf("player state after quit = %v, want stopped", p.State())
	}
	was, err := st.GetSetting(store.KeyWasPlaying)
	if err != nil || was != store.ValWasPlayingYes {
		t.Fatalf("was_playing = %q err=%v, want %q", was, err, store.ValWasPlayingYes)
	}
	lastID, _ := st.GetSetting(store.KeyLastTrackID)
	if lastID != "t1" {
		t.Fatalf("last_track_id = %q, want t1", lastID)
	}
	if _, ok := steps[1]().(tea.QuitMsg); !ok {
		t.Fatal("second quit step did not return tea.QuitMsg")
	}
}
