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

func TestFormatAudioInfo(t *testing.T) {
	cases := []struct {
		name string
		tr   library.Track
		want string
	}{
		{"cd", library.Track{SampleRate: 44100, Channels: 2, BitsPerSample: 16}, "44.1 kHz · Stereo · 16-bit"},
		{"48k", library.Track{SampleRate: 48000, Channels: 1, BitsPerSample: 24}, "48 kHz · Mono · 24-bit"},
		{"multi", library.Track{SampleRate: 96000, Channels: 6}, "96 kHz · 6 ch"},
		{"unknown", library.Track{}, ""},
		{"partial", library.Track{BitsPerSample: 16}, "16-bit"},
	}
	for _, tc := range cases {
		if got := formatAudioInfo(&tc.tr); got != tc.want {
			t.Errorf("%s: formatAudioInfo = %q, want %q", tc.name, got, tc.want)
		}
	}
	if formatAudioInfo(nil) != "" {
		t.Error("formatAudioInfo(nil) should be empty")
	}
}

func TestInfoOverlayShowsAudioRow(t *testing.T) {
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "FLAC", SampleRate: 44100, Channels: 2, BitsPerSample: 16}
	a := infoTimestampsApp(t, tr)
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_audio")) || !strings.Contains(out, "44.1 kHz · Stereo · 16-bit") {
		t.Fatalf("info overlay missing audio row:\n%s", out)
	}
	// Unknown properties omit the row entirely.
	b := infoTimestampsApp(t, library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"})
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_audio")) {
		t.Fatalf("info overlay should omit audio row when unknown:\n%s", out)
	}
}

func TestFormatFileSize(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, ""}, {-5, ""}, {512, "512 B"}, {1023, "1023 B"}, {1024, "1 KB"},
		{2048, "2 KB"}, {1536, "1.5 KB"}, {4194304, "4 MB"}, {3670016, "3.5 MB"},
		{1073741824, "1 GB"}, {5 * 1024 * 1024 * 1024, "5 GB"},
	}
	for _, tc := range cases {
		if got := formatFileSize(tc.n); got != tc.want {
			t.Errorf("formatFileSize(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}
}

func TestInfoOverlayShowsFileSize(t *testing.T) {
	tr := library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "FLAC", Size: 3670016}
	a := infoTimestampsApp(t, tr)
	out := auditANSI.ReplaceAllString(a.renderInfoOverlay(), "")
	if !strings.Contains(out, T("label_file_size")) || !strings.Contains(out, "3.5 MB") {
		t.Fatalf("info overlay missing file size row:\n%s", out)
	}
	// Size 0 omits the row.
	b := infoTimestampsApp(t, library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"})
	out = auditANSI.ReplaceAllString(b.renderInfoOverlay(), "")
	if strings.Contains(out, T("label_file_size")) {
		t.Fatalf("info overlay should omit file size when unknown:\n%s", out)
	}
}
