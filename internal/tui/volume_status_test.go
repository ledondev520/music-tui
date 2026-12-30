package tui

import (
	"testing"
	"time"
)

func TestVolumeStatusFeedback(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)

	a := testApp()
	a.volume = 0.8
	a.statusMsg = ""
	a.statusMsgExpiry = time.Time{}

	a.adjustVolume(+volumeStep)
	if a.statusMsg != "Volume 90%" {
		t.Fatalf("statusMsg after raise = %q, want %q", a.statusMsg, "Volume 90%")
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("statusMsgExpiry not set after volume change")
	}

	// Unity-gain max reports the boost marker, matching the control bar.
	a.volume = 1.0
	a.adjustVolume(+volumeStep)
	if a.statusMsg != "Volume 100%+" {
		t.Fatalf("statusMsg above unity = %q, want %q", a.statusMsg, "Volume 100%+")
	}

	a.toggleMute()
	if a.volume != 0 {
		t.Fatalf("volume after mute = %v", a.volume)
	}
	if a.statusMsg != "Muted" {
		t.Fatalf("statusMsg after mute = %q, want Muted", a.statusMsg)
	}
}

func TestVolumeStatusLoweringWhileMutedIsSilent(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)

	a := testApp()
	a.volume = 0.8
	a.toggleMute()
	a.statusMsg = "previous"
	a.statusMsgExpiry = time.Time{}

	a.adjustVolume(-volumeStep)
	if a.volume != 0 {
		t.Fatalf("volume lowered while muted = %v, want 0", a.volume)
	}
	if a.statusMsg != "previous" {
		t.Fatalf("statusMsg changed on muted no-op: %q", a.statusMsg)
	}
	if !a.statusMsgExpiry.IsZero() {
		t.Fatal("statusMsgExpiry changed on muted no-op")
	}

	// Raising while muted restores the pre-mute level and reports it.
	a.adjustVolume(+volumeStep)
	if a.volume != 0.8 {
		t.Fatalf("volume after raise while muted = %v, want 0.8", a.volume)
	}
	if a.statusMsg != "Volume 80%" {
		t.Fatalf("statusMsg after unmute-raise = %q, want Volume 80%%", a.statusMsg)
	}
}

func TestVolumeStatusLocalised(t *testing.T) {
	SetLang(LangZH)
	defer SetLang(LangEN)

	a := testApp()
	a.volume = 0.5
	if got := a.volumeStatusText(); got != "音量 50%" {
		t.Fatalf("ZH volume status = %q", got)
	}
	a.volume = 0
	if got := a.volumeStatusText(); got != "静音" {
		t.Fatalf("ZH muted status = %q", got)
	}
}
