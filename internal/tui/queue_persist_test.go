package tui

import (
	"testing"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func queuePersistTracks() []library.Track {
	return []library.Track{
		{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", Album: "X", FileFormat: "MP3"},
		{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "A", Album: "X", FileFormat: "MP3"},
		{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "A", Album: "X", FileFormat: "MP3"},
	}
}

func TestQueuePersistedOnSaveSession(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/q.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	a := testApp(queuePersistTracks()...)
	a.st = st
	a.ids = []string{"t2", "t3"}
	a.saveSession()
	raw, err := st.GetSetting(store.KeyQueueIDs)
	if err != nil {
		t.Fatal(err)
	}
	if raw != `["t2","t3"]` {
		t.Fatalf("queue_ids = %q, want [\"t2\",\"t3\"]", raw)
	}
	// Emptying the queue clears the stored value.
	a.ids = nil
	a.saveSession()
	raw, _ = st.GetSetting(store.KeyQueueIDs)
	if raw != "" {
		t.Fatalf("queue_ids after clear = %q, want empty", raw)
	}
}

func TestQueueRestoredOnStartup(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/q.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := queuePersistTracks()
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	tracks, _ = st.AllTracks()
	sess := &SessionState{QueueIDs: []string{"t3", "missing", "t1", "t3"}}
	a := NewApp(nil, st, "", tracks, sess)
	want := []string{"t3", "t1"}
	if len(a.ids) != len(want) {
		t.Fatalf("restored queue = %v, want %v", a.ids, want)
	}
	for i := range want {
		if a.ids[i] != want[i] {
			t.Fatalf("restored queue = %v, want %v", a.ids, want)
		}
	}
	if a.cursor != 0 {
		t.Fatalf("cursor after restore = %d, want 0", a.cursor)
	}
	if a.currentTrack != nil {
		t.Fatalf("restored queue started playback: currentTrack = %v", a.currentTrack)
	}
}

func TestQueueRestoreEmptyAndNilSession(t *testing.T) {
	a := NewApp(nil, nil, "", nil, &SessionState{})
	if len(a.ids) != 0 {
		t.Fatalf("queue = %v, want empty", a.ids)
	}
	b := NewApp(nil, nil, "", nil, nil)
	if len(b.ids) != 0 {
		t.Fatalf("nil session queue = %v, want empty", b.ids)
	}
}

func TestQueueRoundTripThroughStore(t *testing.T) {
	st, err := store.Open(t.TempDir() + "/q.db")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	tracks := queuePersistTracks()
	for i, tr := range tracks {
		if err := st.UpsertTrack(tr, int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(tracks...)
	a.st = st
	a.ids = []string{"t1", "t3"}
	a.saveSession()
	raw, _ := st.GetSetting(store.KeyQueueIDs)
	sess := &SessionState{QueueIDs: []string{"t1", "t3"}}
	if raw != `["t1","t3"]` {
		t.Fatalf("queue_ids = %q", raw)
	}
	reloaded, _ := st.AllTracks()
	b := NewApp(nil, st, "", reloaded, sess)
	if len(b.ids) != 2 || b.ids[0] != "t1" || b.ids[1] != "t3" {
		t.Fatalf("round-trip queue = %v", b.ids)
	}
}
