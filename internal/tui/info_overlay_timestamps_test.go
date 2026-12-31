package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func infoTimestampsApp(t *testing.T, track library.Track) *App {
	restoreLangIcons(t)
	SetLang(LangEN)
	a := testApp(track)
	a.W, a.H = 100, 40
	a.activeTab = tabLocal
	a.view = libraryViewTracks
	a.activeOvl = overlayInfo
	a.infoOverlayTrackID = track.ID
	a.infoStatsTrackID = track.ID
	return a
}

func TestInfoOverlayShowsAddedTimestamp(t *testing.T) {
	added := time.Date(2026, 1, 2, 3, 4, 0, 0, time.Local)
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", AddedAt: added})
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_added")) || !strings.Contains(out, "2026-01-02 03:04") {
		t.Fatalf("info overlay missing added timestamp:\n%s", out)
	}
	SetLang(LangZH)
	out = auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, "添加时间") || !strings.Contains(out, "2026-01-02 03:04") {
		t.Fatalf("zh info overlay missing added timestamp:\n%s", out)
	}
}

func TestInfoOverlayOmitsZeroAddedTimestamp(t *testing.T) {
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_added")) {
		t.Fatalf("zero AddedAt still rendered a row:\n%s", out)
	}
}

func TestInfoOverlayLastPlayedShowsRelativeAndAbsolute(t *testing.T) {
	last := time.Now().Add(-2 * time.Hour).Truncate(time.Minute)
	a := infoTimestampsApp(t, library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One"})
	a.infoStats = store.PlayStat{PlayCount: 4, LastPlayedAt: last}
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	wantAbs := last.Local().Format("2006-01-02 15:04")
	if !strings.Contains(out, T("label_last_played")) || !strings.Contains(out, "("+wantAbs+")") {
		t.Fatalf("last played row missing absolute time %q:\n%s", wantAbs, out)
	}
	if !strings.Contains(out, formatRelativePlayedAt(last, time.Now(), LangEN)) {
		t.Fatalf("last played row missing relative time:\n%s", out)
	}
}

func TestFormatInfoTimestampZeroAndLocal(t *testing.T) {
	if got := formatInfoTimestamp(time.Time{}); got != "" {
		t.Fatalf("zero timestamp = %q, want empty", got)
	}
	ts := time.Date(2025, 12, 31, 23, 59, 0, 0, time.Local)
	if got := formatInfoTimestamp(ts); got != "2025-12-31 23:59" {
		t.Fatalf("timestamp = %q, want 2025-12-31 23:59", got)
	}
}
