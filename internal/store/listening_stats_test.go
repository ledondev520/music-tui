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

func TestStoreListeningStatsArtistTracks(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, title, artist string) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: artist, FileFormat: "MP3", Duration: time.Minute}
	}
	for i, tr := range []library.Track{
		mk("a", "Alpha", "Miles"),
		mk("b", "Beta", "miles"),
		mk("c", "Gamma", "Bill"),
		mk("d", "Delta", "Miles"),
		mk("e", "Epsilon", ""),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Miles: a x2, d x1 (b has no plays); Bill: c x3; no-artist e x1.
	for i, id := range []string{"a", "c", "d", "c", "a", "c", "e"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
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
	got := ListeningStatsArtistTracks(rows, tracks, "")
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	// Bill ranks first (3 plays), then Miles (a x2, d x1); unplayed b and
	// artist-less e are left out.
	want := []string{"c", "a", "d"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
	filtered := ListeningStatsArtistTracks(rows, tracks, "s:miles")
	if len(filtered) != 2 || filtered[0].ID != "a" || filtered[1].ID != "d" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if none := ListeningStatsArtistTracks(rows, tracks, "nomatchxyz"); len(none) != 0 {
		t.Fatalf("no-match = %+v", none)
	}
	if none := ListeningStatsArtistTracks(nil, tracks, ""); len(none) != 0 {
		t.Fatalf("empty log = %+v", none)
	}
}

func TestStoreListeningStatsAlbumTracks(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, title, artist, album string) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: artist, Album: album, FileFormat: "MP3", Duration: time.Minute}
	}
	for i, tr := range []library.Track{
		mk("a", "Alpha", "Miles", "Kind"),
		mk("b", "Beta", "miles", "kind"),
		mk("c", "Gamma", "Bill", "Portrait"),
		mk("d", "Delta", "Miles", "Kind"),
		mk("e", "Epsilon", "Bill", ""),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Kind: a x2, d x1 (b unplayed); Portrait: c x3; blank-album e x1 excluded.
	for i, id := range []string{"a", "c", "d", "c", "a", "c", "e"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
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
	got := ListeningStatsAlbumTracks(rows, tracks, "")
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	// Kind and Portrait tie at 3 plays each, so album name decides: Kind
	// first (a x2, d x1) then Portrait (c x3); case variants merge into one
	// album group and unplayed/blank-album tracks are skipped.
	want := []string{"a", "d", "c"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
	filtered := ListeningStatsAlbumTracks(rows, tracks, "a:kind")
	if len(filtered) != 2 || filtered[0].ID != "a" || filtered[1].ID != "d" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if none := ListeningStatsAlbumTracks(rows, tracks, "nomatchxyz"); len(none) != 0 {
		t.Fatalf("no-match = %+v", none)
	}
	if none := ListeningStatsAlbumTracks(nil, tracks, ""); len(none) != 0 {
		t.Fatalf("empty log = %+v", none)
	}
}

func TestStoreListeningStatsGenreTracks(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, title, artist, genre string) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: artist, Genre: genre, FileFormat: "MP3", Duration: time.Minute}
	}
	for i, tr := range []library.Track{
		mk("a", "Alpha", "Miles", "Jazz"),
		mk("b", "Beta", "Bill", "jazz"),
		mk("c", "Gamma", "Bill", "Rock"),
		mk("d", "Delta", "Miles", "Jazz"),
		mk("e", "Epsilon", "Bill", ""),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Jazz: a x2, d x1 (b unplayed); Rock: c x3; blank-genre e x1 excluded.
	for i, id := range []string{"a", "c", "d", "c", "a", "c", "e"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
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
	got := ListeningStatsGenreTracks(rows, tracks, "")
	ids := make([]string, len(got))
	for i := range got {
		ids[i] = got[i].ID
	}
	// Rock and Jazz tie at 3 plays each, so genre name decides: Jazz first
	// (a x2, d x1) then Rock (c x3); case variants merge into one genre group
	// and unplayed/blank-genre tracks are skipped.
	want := []string{"a", "d", "c"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
	filtered := ListeningStatsGenreTracks(rows, tracks, "g:jazz")
	if len(filtered) != 2 || filtered[0].ID != "a" || filtered[1].ID != "d" {
		t.Fatalf("filtered = %+v", filtered)
	}
	if none := ListeningStatsGenreTracks(rows, tracks, "nomatchxyz"); len(none) != 0 {
		t.Fatalf("no-match = %+v", none)
	}
	if none := ListeningStatsGenreTracks(nil, tracks, ""); len(none) != 0 {
		t.Fatalf("empty log = %+v", none)
	}
}

func TestStoreListeningStatsTopArtists(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, title, artist, albumArtist string, dur time.Duration) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: artist, AlbumArtist: albumArtist, FileFormat: "MP3", Duration: dur}
	}
	for i, tr := range []library.Track{
		mk("a", "Alpha", "Miles", "", time.Minute),
		mk("b", "Beta", "miles", "", time.Minute),
		mk("c", "Gamma", "Bill", "", time.Minute),
		mk("d", "Delta", "", "Comp", time.Minute),
		mk("e", "Epsilon", "", "", time.Minute),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Miles (a + b, case-insensitive merge) x3, Bill x2, Comp x1, no-artist x1.
	for i, id := range []string{"a", "b", "a", "c", "c", "d", "e"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.TopArtists) != 3 {
		t.Fatalf("top artists = %+v, want 3 entries", res.TopArtists)
	}
	if res.TopArtists[0].Artist != "Miles" || res.TopArtists[0].Plays != 3 {
		t.Fatalf("first artist = %+v, want Miles x3", res.TopArtists[0])
	}
	if res.TopArtists[1].Artist != "Bill" || res.TopArtists[1].Plays != 2 {
		t.Fatalf("second artist = %+v, want Bill x2", res.TopArtists[1])
	}
	if res.TopArtists[2].Artist != "Comp" || res.TopArtists[2].Plays != 1 {
		t.Fatalf("third artist = %+v, want Comp x1", res.TopArtists[2])
	}
	// Query restricts artists to matching tracks: Miles only.
	filtered, err := st.ListeningStats("s:bill", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered.TopArtists) != 1 || filtered.TopArtists[0].Artist != "Bill" || filtered.TopArtists[0].Plays != 2 {
		t.Fatalf("filtered artists = %+v", filtered.TopArtists)
	}
	// No matching plays yields an empty (non-nil) slice.
	empty, err := st.ListeningStats("nomatchxyz", 0)
	if err != nil {
		t.Fatal(err)
	}
	if empty.TopArtists == nil || len(empty.TopArtists) != 0 {
		t.Fatalf("empty artists = %#v, want empty non-nil slice", empty.TopArtists)
	}
}

func TestStoreListeningStatsTopAlbums(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, title, artist, album string) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: title, Artist: artist, Album: album, FileFormat: "MP3", Duration: time.Minute}
	}
	for i, tr := range []library.Track{
		mk("a", "Alpha", "Miles", "Kind"),
		mk("b", "Beta", "miles", "kind"),
		mk("c", "Gamma", "Bill", "Portrait"),
		mk("d", "Delta", "Bill", ""),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Kind (a + b, case-insensitive merge on album+artist) x3, Portrait x2, no-album d x1.
	for i, id := range []string{"a", "b", "c", "a", "c", "d"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.TopAlbums) != 2 {
		t.Fatalf("top albums = %+v, want 2 entries", res.TopAlbums)
	}
	if res.TopAlbums[0].Album != "Kind" || res.TopAlbums[0].Plays != 3 || res.TopAlbums[0].Artist != "Miles" {
		t.Fatalf("first album = %+v, want Kind x3 by Miles", res.TopAlbums[0])
	}
	if res.TopAlbums[1].Album != "Portrait" || res.TopAlbums[1].Plays != 2 || res.TopAlbums[1].Artist != "Bill" {
		t.Fatalf("second album = %+v, want Portrait x2 by Bill", res.TopAlbums[1])
	}
	filtered, err := st.ListeningStats("s:bill", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered.TopAlbums) != 1 || filtered.TopAlbums[0].Album != "Portrait" {
		t.Fatalf("filtered albums = %+v", filtered.TopAlbums)
	}
	empty, err := st.ListeningStats("nomatchxyz", 0)
	if err != nil {
		t.Fatal(err)
	}
	if empty.TopAlbums == nil || len(empty.TopAlbums) != 0 {
		t.Fatalf("empty albums = %#v, want empty non-nil slice", empty.TopAlbums)
	}
}

func TestStoreListeningStatsTopGenres(t *testing.T) {
	st := openHistoryStore(t)
	mk := func(id, genre string) library.Track {
		return library.Track{ID: id, Path: "/music/" + id + ".mp3", Title: "T-" + id, Artist: "A", Genre: genre, FileFormat: "MP3", Duration: time.Minute}
	}
	for i, tr := range []library.Track{
		mk("a", "Jazz"),
		mk("b", " jazz "),
		mk("c", "Rock"),
		mk("d", ""),
		mk("e", "   "),
	} {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	// Jazz (a + b, case/trim merge) x3, Rock x2, empty/blank genre d+e x2 ignored.
	for i, id := range []string{"a", "b", "c", "a", "c", "d", "e", "a"} {
		if err := st.RecordPlayAt(id, at.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	// "Jazz" (a first seen, trimmed to "Jazz") and " jazz " (b, trimmed to "jazz") share key "jazz".
	if len(res.TopGenres) != 2 {
		t.Fatalf("top genres = %+v, want 2 entries", res.TopGenres)
	}
	if res.TopGenres[0].Genre != "Jazz" || res.TopGenres[0].Plays != 4 {
		t.Fatalf("first genre = %+v, want Jazz x4", res.TopGenres[0])
	}
	if res.TopGenres[1].Genre != "Rock" || res.TopGenres[1].Plays != 2 {
		t.Fatalf("second genre = %+v, want Rock x2", res.TopGenres[1])
	}
	filtered, err := st.ListeningStats("s:bill", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered.TopGenres) != 0 {
		t.Fatalf("filtered genres = %+v, want none", filtered.TopGenres)
	}
	empty, err := st.ListeningStats("nomatchxyz", 0)
	if err != nil {
		t.Fatal(err)
	}
	if empty.TopGenres == nil || len(empty.TopGenres) != 0 {
		t.Fatalf("empty genres = %#v, want empty non-nil slice", empty.TopGenres)
	}
}

func TestStoreListeningStatsTopGenresOrderAndLimit(t *testing.T) {
	tracks := make([]library.Track, 0)
	genres := []string{"g7", "G6", "g5", "g4", "g3", "g2", "g1"}
	for i, g := range genres {
		tracks = append(tracks, library.Track{ID: string(rune('a' + i)), Title: g, Artist: "X", Genre: g, Duration: time.Minute})
	}
	rows := make([]PlayHistoryEntry, 0)
	// g5/g4/g3/g2/g1 tie at 2 plays; g6 at 3; g7 at 1 -> top 5: g6, then lower-case asc g1..g4.
	for _, id := range []string{"b", "b", "b", "c", "c", "d", "d", "e", "e", "f", "f", "g", "g", "h", "a"} {
		rows = append(rows, PlayHistoryEntry{TrackID: id, PlayedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)})
	}
	res := AggregateListeningStats(rows, tracks, "", 0)
	if len(res.TopGenres) != ListeningStatsTopLimit {
		t.Fatalf("top genres len = %d, want %d: %+v", len(res.TopGenres), ListeningStatsTopLimit, res.TopGenres)
	}
	want := []ListeningStatsTopGenre{{"G6", 3}, {"g1", 2}, {"g2", 2}, {"g3", 2}, {"g4", 2}}
	for i, w := range want {
		if res.TopGenres[i] != w {
			t.Fatalf("top genres[%d] = %+v, want %+v (all: %+v)", i, res.TopGenres[i], w, res.TopGenres)
		}
	}
}

func TestListeningStatsStreaks(t *testing.T) {
	day := func(date string) ListeningStatsDay { return ListeningStatsDay{Date: date, Plays: 1} }
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name    string
		days    []ListeningStatsDay
		current int
		longest int
	}{
		{"empty", nil, 0, 0},
		{"unknown only", []ListeningStatsDay{{Date: "unknown", Plays: 2}}, 0, 0},
		{"three day run ending today", []ListeningStatsDay{day("2027-01-01"), day("2026-12-31"), day("2026-12-30")}, 3, 3},
		{"yesterday only", []ListeningStatsDay{day("2026-12-31")}, 0, 1},
		{"gap before today", []ListeningStatsDay{day("2027-01-01"), day("2026-12-30"), day("2026-12-29")}, 1, 2},
		{"two runs, ends earlier", []ListeningStatsDay{day("2026-12-29"), day("2026-12-28"), day("2026-12-20")}, 0, 2},
		{"year boundary", []ListeningStatsDay{day("2027-01-01"), day("2026-12-31")}, 2, 2},
		{"ignores unknown bucket", []ListeningStatsDay{{Date: "unknown", Plays: 1}, day("2027-01-01"), day("2026-12-31"), day("2026-12-30")}, 3, 3},
	}
	for _, tc := range cases {
		cur, longest := listeningStatsStreaks(tc.days, now)
		if cur != tc.current || longest != tc.longest {
			t.Fatalf("%s: streaks = %d/%d, want %d/%d", tc.name, cur, longest, tc.current, tc.longest)
		}
	}
	if got := ListenStreakLabel(1); got != "1 day" {
		t.Fatalf("label(1) = %q", got)
	}
	if got := ListenStreakLabel(0); got != "0 days" {
		t.Fatalf("label(0) = %q", got)
	}
	if got := ListenStreakLabel(4); got != "4 days" {
		t.Fatalf("label(4) = %q", got)
	}
}

func TestStoreListeningStatsCurrentStreakUsesClock(t *testing.T) {
	old := listeningStatsNow
	t.Cleanup(func() { listeningStatsNow = old })
	st := openHistoryStore(t)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/music/a.mp3", Title: "Alpha", Artist: "Miles", Album: "Kind", Duration: time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	at := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	if err := st.RecordPlayAt("a", at); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordPlayAt("a", at.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	listeningStatsNow = func() time.Time { return time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC) }
	res, err := st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.CurrentStreak != 2 || res.LongestStreak != 2 {
		t.Fatalf("streaks = %d/%d, want 2/2", res.CurrentStreak, res.LongestStreak)
	}
	listeningStatsNow = func() time.Time { return time.Date(2027, 1, 2, 8, 0, 0, 0, time.UTC) }
	res, err = st.ListeningStats("", 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.CurrentStreak != 0 || res.LongestStreak != 2 {
		t.Fatalf("stale streaks = %d/%d, want 0/2", res.CurrentStreak, res.LongestStreak)
	}
}

func TestStoreListeningStatsWeekdays(t *testing.T) {
	st := openHistoryStore(t)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/music/a.mp3", Title: "Alpha", Artist: "Miles", Duration: 3 * time.Minute},
		{ID: "b", Path: "/music/b.mp3", Title: "Beta", Artist: "Bill", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	// 2026-12-30 is a Wednesday, 2026-12-31 a Thursday, 2027-01-03 a Sunday.
	wed := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	for i, call := range []struct {
		id string
		at time.Time
	}{{"a", wed}, {"a", wed.Add(time.Hour)}, {"b", wed.AddDate(0, 0, 1)}, {"a", time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC)}} {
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
	res := AggregateListeningStats(rows, tracks, "", 0)
	if len(res.Weekdays) != 7 {
		t.Fatalf("weekdays = %+v, want 7 buckets", res.Weekdays)
	}
	wantPlays := [7]int{0, 0, 2, 1, 0, 0, 1}
	wantDur := [7]int64{0, 0, 6 * 60000, 2 * 60000, 0, 0, 3 * 60000}
	for i, w := range res.Weekdays {
		if w.Weekday != ListeningStatsWeekdayLabels[i] || w.Plays != wantPlays[i] || w.DurationMs != wantDur[i] {
			t.Fatalf("weekday[%d] = %+v, want %s plays=%d dur=%d", i, w, ListeningStatsWeekdayLabels[i], wantPlays[i], wantDur[i])
		}
	}
	// Zero timestamps are excluded from weekday buckets but still counted.
	rows = append(rows, PlayHistoryEntry{TrackID: "a"})
	zero := AggregateListeningStats(rows, tracks, "", 0)
	if zero.TotalPlays != 5 || zero.Weekdays[2].Plays != 2 {
		t.Fatalf("zero-timestamp aggregate = total %d wed %d", zero.TotalPlays, zero.Weekdays[2].Plays)
	}
	// Query filter narrows weekday buckets.
	filtered := AggregateListeningStats(rows[:len(rows)-1], tracks, "s:bill", 0)
	if filtered.Weekdays[2].Plays != 0 || filtered.Weekdays[3].Plays != 1 {
		t.Fatalf("filtered weekdays = %+v", filtered.Weekdays)
	}
	empty := AggregateListeningStats(nil, tracks, "", 0)
	if len(empty.Weekdays) != 7 || empty.Weekdays[0].Weekday != "Mon" {
		t.Fatalf("empty weekdays = %+v", empty.Weekdays)
	}
}

func TestFilterPlayLogDays(t *testing.T) {
	now := time.Date(2027, 1, 10, 15, 30, 0, 0, time.UTC)
	day := func(d int, h int) time.Time {
		return time.Date(2027, 1, d, h, 0, 0, 0, time.UTC)
	}
	rows := []PlayHistoryEntry{
		{TrackID: "a", PlayedAt: day(10, 1)},                      // today (day 1)
		{TrackID: "a", PlayedAt: day(9, 23)},                      // yesterday (day 2)
		{TrackID: "b", PlayedAt: day(4, 0)},                       // exactly 6 days back: within 7 days
		{TrackID: "b", PlayedAt: day(3, 23)},                      // just outside 7 days
		{TrackID: "a", PlayedAt: day(4, 0).Add(-time.Nanosecond)}, // outside 7 days
		{TrackID: "z"}, // zero timestamp: dropped when windowed
	}
	ids := func(in []PlayHistoryEntry) []string {
		out := make([]string, len(in))
		for i, r := range in {
			out[i] = r.TrackID
		}
		return out
	}
	if got := FilterPlayLogDays(rows, now, 0); len(got) != len(rows) {
		t.Fatalf("days=0 filtered to %v", ids(got))
	}
	if got := ids(FilterPlayLogDays(rows, now, -3)); len(got) != len(rows) {
		t.Fatalf("negative days filtered to %v", got)
	}
	if got := ids(FilterPlayLogDays(rows, now, 1)); len(got) != 1 || got[0] != "a" {
		t.Fatalf("days=1 = %v", got)
	}
	if got := ids(FilterPlayLogDays(rows, now, 2)); len(got) != 2 {
		t.Fatalf("days=2 = %v", got)
	}
	if got := ids(FilterPlayLogDays(rows, now, 7)); len(got) != 3 || got[2] != "b" {
		t.Fatalf("days=7 = %v", got)
	}
	if got := FilterPlayLogDays(nil, now, 3); len(got) != 0 {
		t.Fatalf("nil rows = %v", ids(got))
	}
	// A local-time zone offset still compares in UTC.
	loc := time.FixedZone("UTC+8", 8*3600)
	edge := []PlayHistoryEntry{{TrackID: "x", PlayedAt: time.Date(2027, 1, 9, 7, 30, 0, 0, loc)}} // 2027-01-08 23:30 UTC
	if got := ids(FilterPlayLogDays(edge, now, 2)); len(got) != 0 {
		t.Fatalf("local zone row leaked into 2-day window: %v", got)
	}
	if got := ids(FilterPlayLogDays(edge, now, 3)); len(got) != 1 {
		t.Fatalf("local zone row missing from 3-day window: %v", got)
	}
}

func TestPlayLogTrackEntries(t *testing.T) {
	tracks := []library.Track{
		{ID: "a", Path: "/m/a.mp3", Title: "Alpha"},
		{ID: "b", Path: "/m/b.mp3", Title: "Beta"},
	}
	at := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	rows := []PlayHistoryEntry{
		{TrackID: "b", PlayedAt: at.Add(2 * time.Minute)},
		{TrackID: "ghost", PlayedAt: at.Add(time.Minute)},
		{TrackID: "a", PlayedAt: at},
		{TrackID: "b", PlayedAt: at.Add(time.Hour)},
	}
	got := PlayLogTrackEntries(rows, tracks)
	if len(got) != 3 {
		t.Fatalf("entries = %+v, want 3", got)
	}
	wantIDs := []string{"b", "a", "b"}
	for i, want := range wantIDs {
		if got[i].TrackID != want {
			t.Fatalf("entry %d id = %q, want %q", i, got[i].TrackID, want)
		}
	}
	if got[0].Track.Title != "Beta" || !got[0].PlayedAt.Equal(at.Add(2*time.Minute)) {
		t.Fatalf("first = %+v", got[0])
	}
	if got[2].Track.Title != "Beta" {
		t.Fatalf("repeat play missing: %+v", got[2])
	}
	if none := PlayLogTrackEntries(nil, tracks); len(none) != 0 {
		t.Fatalf("nil rows = %+v", none)
	}
}

func TestStoreListeningStatsHours(t *testing.T) {
	st := openHistoryStore(t)
	for _, tr := range []library.Track{
		{ID: "a", Path: "/music/a.mp3", Title: "Alpha", Artist: "Miles", Duration: 3 * time.Minute},
		{ID: "b", Path: "/music/b.mp3", Title: "Beta", Artist: "Bill", Duration: 2 * time.Minute},
	} {
		if err := st.UpsertTrack(tr, 1); err != nil {
			t.Fatal(err)
		}
	}
	day := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	for _, call := range []struct {
		id string
		at time.Time
	}{
		{"a", day.Add(9 * time.Hour)},                 // 09
		{"a", day.Add(10 * time.Hour)},                // 10
		{"b", day.Add(23*time.Hour + 59*time.Minute)}, // 23
	} {
		if err := st.RecordPlayAt(call.id, call.at); err != nil {
			t.Fatal(err)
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
	res := AggregateListeningStats(rows, tracks, "", 0)
	if len(res.Hours) != 24 {
		t.Fatalf("hours len = %d, want 24", len(res.Hours))
	}
	if res.Hours[0].Hour != "00" || res.Hours[23].Hour != "23" {
		t.Fatalf("hour labels = %q .. %q", res.Hours[0].Hour, res.Hours[23].Hour)
	}
	if res.Hours[9].Plays != 1 || res.Hours[9].DurationMs != 3*60000 {
		t.Fatalf("hour 09 = %+v", res.Hours[9])
	}
	if res.Hours[10].Plays != 1 || res.Hours[10].DurationMs != 3*60000 {
		t.Fatalf("hour 10 = %+v", res.Hours[10])
	}
	if res.Hours[23].Plays != 1 || res.Hours[23].DurationMs != 2*60000 {
		t.Fatalf("hour 23 = %+v", res.Hours[23])
	}
	// Zero timestamps are excluded from hour buckets but still counted.
	rowsWithZero := append(append([]PlayHistoryEntry(nil), rows...), PlayHistoryEntry{TrackID: "a"})
	zero := AggregateListeningStats(rowsWithZero, tracks, "", 0)
	if zero.TotalPlays != 4 || zero.Hours[9].Plays != 1 {
		t.Fatalf("zero-timestamp aggregate: total=%d hour09=%+v", zero.TotalPlays, zero.Hours[9])
	}
	// Query filter narrows hour buckets.
	filtered := AggregateListeningStats(rows, tracks, "s:bill", 0)
	if filtered.Hours[9].Plays != 0 || filtered.Hours[23].Plays != 1 {
		t.Fatalf("filtered hours = %+v", filtered.Hours)
	}
	// Empty log still exposes 24 zeroed buckets.
	empty := AggregateListeningStats(nil, tracks, "", 0)
	if len(empty.Hours) != 24 || empty.Hours[0].Hour != "00" || empty.Hours[12].Plays != 0 {
		t.Fatalf("empty hours = %+v", empty.Hours)
	}
}
