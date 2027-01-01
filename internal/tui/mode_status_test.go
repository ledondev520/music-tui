package tui

import (
	"testing"
)

func TestPlayModeStatusFeedback(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)

	a := testApp()
	a.Update(playModeChangedMsg{mode: playModeSequential})
	if a.statusMsg != "Sequential" {
		t.Fatalf("statusMsg = %q, want Sequential", a.statusMsg)
	}
	if a.statusMsgExpiry.IsZero() {
		t.Fatal("statusMsgExpiry not set after mode change")
	}
	for mode, want := range map[playMode]string{
		playModeLoop:     "Loop",
		playModeSingle:   "Repeat one",
		playModeRandom:   "Shuffle",
		playModeWeighted: "Weighted shuffle",
	} {
		a.Update(playModeChangedMsg{mode: mode})
		if a.statusMsg != want {
			t.Fatalf("mode %v statusMsg = %q, want %q", mode, a.statusMsg, want)
		}
	}
}

func TestRetroStatusFeedback(t *testing.T) {
	SetLang(LangEN)
	defer SetLang(LangEN)

	a := testApp()
	a.Update(retroChangedMsg{idx: 1})
	if a.statusMsg != "Lo-Fi "+retroLabel(1) {
		t.Fatalf("statusMsg = %q, want Lo-Fi %s", a.statusMsg, retroLabel(1))
	}
	a.Update(retroChangedMsg{idx: 0})
	if a.statusMsg != "Lo-Fi off" {
		t.Fatalf("statusMsg off = %q, want Lo-Fi off", a.statusMsg)
	}

	SetLang(LangZH)
	a.Update(playModeChangedMsg{mode: playModeLoop})
	if a.statusMsg != "列表循环" {
		t.Fatalf("ZH statusMsg = %q, want 列表循环", a.statusMsg)
	}
}
