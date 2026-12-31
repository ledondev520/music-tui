package store

import (
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
)

func lsTrack(id, title string, dur time.Duration) library.Track {
	return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: "Artist", Album: "Album", FileFormat: "MP3", Duration: dur}
}

func TestStoreListeningStatsAggregatesPlayLog(t *testing.T) {
	st := openHistoryStore(t)
	if err := st.UpsertTrack(lsTrack("a", "Alpha", time.Minute), 1); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(lsTrack("b", "Beta", 2*time.Minute), 2); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertTrack(lsTrack("c", "Gamma", 3*time.Minute), 3); err != nil {
		t.Fatal(err)
	}
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{{"a", t1}, {"a", t1.Add(time.Hour)}, {"b", t2}, {"c", t1.Add(2 * time.Hour)}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
		}
	}
	// Unknown track IDs are ignored rather than failing the aggregation.
	if err := st.RecordPlayAt("ghost", t1); err != nil {
		t.Fatal(err)
	}
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalPlays != 4 || res.TotalDurationMs != int64(7*time.Minute/time.Millisecond) {
		t.Fatalf("totals = %d / %d", res.TotalPlays, res.TotalDurationMs)
	}
	if res.BusiestDay == nil || *res.BusiestDay != "2026-12-30" {
		t.Fatalf("busiest = %v", res.BusiestDay)
	}
	if len(res.Days) != 2 || res.Days[0].Date != "2026-12-31" || res.Days[1].Plays != 3 || res.Days[1].DurationMs != int64(5*time.Minute/time.Millisecond) {
		t.Fatalf("days = %+v", res.Days)
	}
	// Top tracks sorted by plays desc then title asc; tie breaks on title.
	if len(res.TopTracks) != 3 || res.TopTracks[0].ID != "a" || res.TopTracks[0].Plays != 2 {
		t.Fatalf("top = %+v", res.TopTracks)
	}
	// Query restricts to matching tracks; limit truncates days only.
	filtered, err := st.ListeningStats("s:artist", 1)
	if err != nil {
		t.Fatal(err)
	}
	if filtered.TotalPlays != 4 || len(filtered.Days) != 1 || filtered.Days[0].Date != "2026-12-31" {
		t.Fatalf("limited = %+v", filtered)
	}
	noMatch, err := st.ListeningStats("nomatchxyz", 0)
	if err != nil {
		t.Fatal(err)
	}
	if noMatch.TotalPlays != 0 || noMatch.BusiestDay != nil || len(noMatch.Days) != 0 || len(noMatch.TopTracks) != 0 {
		t.Fatalf("empty = %+v", noMatch)
	}
}

func TestStoreListeningStatsCapsTopTracksAtFive(t *testing.T) {
	st := openHistoryStore(t)
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 7; i++ {
		id := string(rune('a' + i))
		if err := st.UpsertTrack(lsTrack(id, "T"+id, time.Minute), int64(i+1)); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.TopTracks) != ListeningStatsTopLimit {
		t.Fatalf("top tracks = %d, want %d", len(res.TopTracks), ListeningStatsTopLimit)
	}
}

func TestFormatListeningStatsDuration(t *testing.T) {
	cases := map[int64]string{0: "0:00:00", 1000: "0:00:01", 61000: "0:01:01", 3661000: "1:01:01", -5: "0:00:00"}
	for ms, want := range cases {
		if got := FormatListeningStatsDuration(ms); got != want {
			t.Errorf("format(%d) = %q, want %q", ms, got, want)
		}
	}
}

func TestStoreListeningStatsTracksOrderAndFilter(t *testing.T) {
	st := openHistoryStore(t)
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/music/a.mp3", Title: "Alpha", Artist: "Miles", Duration: time.Minute},
		{ID: "b", Path: "/music/b.mp3", Title: "Beta", Artist: "Bill", Duration: time.Minute},
		{ID: "c", Path: "/music/c.mp3", Title: "Gamma", Artist: "Miles", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	for i, call := range []struct {
		id string
		at time.Time
	}{{"a", at}, {"a", at.Add(time.Minute)}, {"b", at.Add(2 * time.Minute)}, {"c", at.Add(3 * time.Minute)}, {"ghost", at}} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatalf("play %d: %v", i, err)
		}
	}
	rows, err := st.PlayLogRows()
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := st.AllTracks()
	if err != nil {
		t.Fatal(err)
	}
	got := ListeningStatsTracks(rows, tracks, "")
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	// a has 2 plays; b and c tie at 1 and sort by title (Beta before Gamma).
	if len(got) != 3 || ids[0] != "a" || ids[1] != "b" || ids[2] != "c" {
		t.Fatalf("order = %v, want [a b c]", ids)
	}
	filtered := ListeningStatsTracks(rows, tracks, "s:miles")
	if len(filtered) != 2 || filtered[0].ID != "a" || filtered[1].ID != "c" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if none := ListeningStatsTracks(rows, tracks, "nomatchxyz"); len(none) != 0 {
		t.Fatalf("no-match = %+v", none)
	}
}
