package audio

import (
	"errors"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

var (
	playerOnce sync.Once
	sharedPl   *Player
	playerErr  error
)

// testTrack returns a playable fixture or skips the test.
func testTrack(t *testing.T) library.Track {
	t.Helper()
	path := os.Getenv("MUSIC_TUI_TEST_MP3")
	if path == "" {
		t.Skip("set MUSIC_TUI_TEST_MP3 to a local audio file to run playback tests")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("test audio file unavailable (set MUSIC_TUI_TEST_MP3): %v", err)
	}
	return library.Track{ID: path, Path: path}
}

// getTestPlayer initialises the shared player once and skips when no audio
// device is available.
func getTestPlayer(t *testing.T) *Player {
	t.Helper()
	playerOnce.Do(func() {
		sharedPl, playerErr = NewPlayer()
	})
	if playerErr != nil {
		t.Skipf("audio device unavailable: %v", playerErr)
	}
	return sharedPl
}

// TestPlayStop verifies Play→Pause→Resume→Stop without deadlock.
func TestPlayStop(t *testing.T) {
	p := getTestPlayer(t)
	track := testTrack(t)

	if err := p.Play(track); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if p.State() != StatePlaying {
		t.Fatalf("expected StatePlaying, got %v", p.State())
	}

	time.Sleep(200 * time.Millisecond)

	pos := p.Position()
	if pos == 0 {
		t.Error("Position() returned 0 after 200ms of playback")
	}
	t.Logf("position after 200ms: %v", pos)

	p.Pause()
	if p.State() != StatePaused {
		t.Errorf("expected StatePaused, got %v", p.State())
	}

	p.Resume()
	if p.State() != StatePlaying {
		t.Errorf("expected StatePlaying, got %v", p.State())
	}

	// Stop must return promptly.
	stopDone := make(chan struct{})
	go func() { p.Stop(); close(stopDone) }()
	select {
	case <-stopDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop() did not return within 2s — possible deadlock")
	}

	if p.State() != StateStopped {
		t.Errorf("expected StateStopped after Stop(), got %v", p.State())
	}
}

// TestTogglePause verifies pause/resume cycling.
func TestTogglePause(t *testing.T) {
	p := getTestPlayer(t)
	track := testTrack(t)

	if err := p.Play(track); err != nil {
		t.Fatalf("Play: %v", err)
	}
	defer p.Stop()

	p.TogglePause()
	if p.State() != StatePaused {
		t.Errorf("after first toggle: want StatePaused, got %v", p.State())
	}

	p.TogglePause()
	if p.State() != StatePlaying {
		t.Errorf("after second toggle: want StatePlaying, got %v", p.State())
	}
}

// ── Pure-logic unit tests (no audio device or file fixtures required) ────────

// sliceStreamer is a minimal beep.Streamer that fills samples from a slice.
type sliceStreamer struct {
	data []float64
	pos  int
	err  error
}

func (s *sliceStreamer) Stream(samples [][2]float64) (int, bool) {
	n := 0
	for i := range samples {
		if s.pos >= len(s.data) {
			return n, false
		}
		v := s.data[s.pos]
		s.pos++
		samples[i][0], samples[i][1] = v, -v
		n++
	}
	return n, true
}

func (s *sliceStreamer) Err() error { return s.err }

func TestRetroParamsBounds(t *testing.T) {
	cases := []struct {
		name       string
		output     int
		target     int
		wantHold   int
		wantBypass bool // alpha == 1.0
	}{
		{"zero target", 44100, 0, 1, true},
		{"negative target", 44100, -5, 1, true},
		{"target equal output", 44100, 44100, 1, true},
		{"target above output", 44100, 48000, 1, true},
		{"hold length one", 44100, 44100 / 1, 1, true},
		{"normal preset", 44100, 11025, 4, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hold, alpha := retroParams(tc.output, tc.target)
			if hold != tc.wantHold {
				t.Errorf("holdLen = %d, want %d", hold, tc.wantHold)
			}
			if tc.wantBypass && alpha != 1.0 {
				t.Errorf("alpha = %v, want bypass 1.0", alpha)
			}
			if !tc.wantBypass && !(alpha > 0 && alpha < 1) {
				t.Errorf("alpha = %v, want in (0,1)", alpha)
			}
		})
	}
}

func TestRetroProcessorBypass(t *testing.T) {
	rp := &retroProcessor{
		Streamer: &sliceStreamer{data: []float64{0.1, 0.2, 0.3}},
		holdLen:  1,
		alpha:    1,
	}
	buf := make([][2]float64, 3)
	n, ok := rp.Stream(buf)
	if n != 3 || !ok {
		t.Fatalf("Stream = (%d,%v), want (3,true)", n, ok)
	}
	for i, want := range []float64{0.1, 0.2, 0.3} {
		if buf[i][0] != want || buf[i][1] != -want {
			t.Errorf("sample %d = %v, want %v", i, buf[i], [2]float64{want, -want})
		}
	}
}

func TestRetroProcessorSampleAndHold(t *testing.T) {
	// A ramp through an IIR filter must produce a staircase with holdLen=4.
	data := make([]float64, 8)
	for i := range data {
		data[i] = float64(i+1) / 10
	}
	rp := &retroProcessor{
		Streamer: &sliceStreamer{data: data},
		holdLen:  4,
		alpha:    0.5,
	}
	buf := make([][2]float64, 8)
	n, ok := rp.Stream(buf)
	if n != 8 || !ok {
		t.Fatalf("Stream = (%d,%v), want (8,true)", n, ok)
	}
	// First four output frames hold the first filtered sample; next four hold
	// the sample captured at index 4.
	for i := 0; i < 4; i++ {
		if buf[i] != buf[0] {
			t.Errorf("frame %d = %v, want same as frame 0 %v", i, buf[i], buf[0])
		}
	}
	for i := 4; i < 8; i++ {
		if buf[i] != buf[4] {
			t.Errorf("frame %d = %v, want same as frame 4 %v", i, buf[i], buf[4])
		}
	}
	if buf[4] == buf[0] {
		t.Errorf("expected ramp to advance between hold periods, got %v", buf[0])
	}
	// Held left channel must be the IIR-filtered first sample: 0.5*0.1.
	if got, want := buf[0][0], 0.05; got < want-1e-9 || got > want+1e-9 {
		t.Errorf("first held sample = %v, want %v", got, want)
	}
}

func TestRetroProcessorErr(t *testing.T) {
	want := errors.New("boom")
	rp := &retroProcessor{Streamer: &sliceStreamer{err: want}}
	if !errors.Is(rp.Err(), want) {
		t.Fatalf("Err() = %v, want %v", rp.Err(), want)
	}
}

func TestVolumeDB(t *testing.T) {
	cases := []struct {
		v    float64
		want float64
	}{
		{0, -3},
		{0.5, -2},
		{1.0, -1},
		{2.0, 1},
	}
	for _, tc := range cases {
		if got := volumeDB(tc.v); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("volumeDB(%v) = %v, want %v", tc.v, got, tc.want)
		}
	}
}

func TestRetroPresetRates(t *testing.T) {
	if RetroPresetCount != len(retroPresets) {
		t.Fatalf("RetroPresetCount = %d, want %d", RetroPresetCount, len(retroPresets))
	}
	if got := RetroPresetRate(0); got != 0 {
		t.Errorf("RetroPresetRate(0) = %d, want 0", got)
	}
	if got := RetroPresetRate(1); got != 11025 {
		t.Errorf("RetroPresetRate(1) = %d, want 11025", got)
	}
	for _, idx := range []int{-1, RetroPresetCount, 999} {
		if got := RetroPresetRate(idx); got != 0 {
			t.Errorf("RetroPresetRate(%d) = %d, want 0", idx, got)
		}
	}
}
