package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/lonsty/music-tui/internal/library"
	"github.com/lonsty/music-tui/internal/store"
)

func TestQueueUndoEnqueueAppendAndInsertNext(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
		library.Track{ID: "t4", Path: "/m/4.mp3", Title: "Four", Artist: "D", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.activeTab = tabLocal
	a.ids = []string{"t1", "t2"}
	a.activeOvl = overlayQueue
	a.cursor = 1

	// Append t3 to the tail, then undo from the queue overlay.
	a.enqueueTrackFeedback(library.Track{ID: "t3"}, false)
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after append = %v", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after undo append = %v, want [t1 t2]", a.ids)
	}
	if a.cursor != 1 {
		t.Fatalf("cursor after undo append = %d, want 1", a.cursor)
	}
	if a.undoClear != nil {
		t.Fatal("snapshot not consumed after undo")
	}

	// Insert-next t4 at the front, then undo.
	a.cursor = 0
	a.enqueueTrackFeedback(library.Track{ID: "t4"}, true)
	if strings.Join(a.ids, ",") != "t4,t1,t2" {
		t.Fatalf("queue after insert next = %v", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after undo insert next = %v, want [t1 t2]", a.ids)
	}
}

func TestQueueUndoEnqueueDuplicateKeepsSnapshot(t *testing.T) {
	a := queueUndoApp()
	// Remove t2 first so there is a pending removal snapshot, then attempt to
	// re-enqueue something that is already queued: the snapshot must survive.
	a.cursor = 1
	a.handleQueueKey(runeMsg("x"))
	before := append([]string(nil), a.ids...)
	if a.undoClear == nil {
		t.Fatal("expected removal snapshot")
	}
	a.enqueueTrackFeedback(library.Track{ID: "t1"}, false)
	if strings.Join(a.ids, ",") != strings.Join(before, ",") {
		t.Fatalf("duplicate enqueue changed queue: %v vs %v", a.ids, before)
	}
	if a.undoClear == nil {
		t.Fatal("duplicate enqueue cleared the pending snapshot")
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("undo after duplicate enqueue = %v, want [t1 t2 t3]", a.ids)
	}
}

func TestQueueUndoEnqueueExpiresAfterChangeOrTimeout(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", FileFormat: "MP3"},
	)
	a.ids = []string{"t1"}
	a.activeOvl = overlayQueue
	a.enqueueTrackFeedback(library.Track{ID: "t2"}, false)
	a.enqueueTrackFeedback(library.Track{ID: "t3"}, false)
	// The newest enqueue replaces the snapshot, so u restores to before t3.
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after undo of latest enqueue = %v, want [t1 t2]", a.ids)
	}
	// A non-undoable queue change (consuming the head) voids the snapshot.
	a.enqueueTrackFeedback(library.Track{ID: "t3"}, false)
	a.ids = append([]string(nil), a.ids[1:]...)
	a.handleQueueKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status after changed queue = %q, want undo_expired", a.statusMsg)
	}
	if strings.Join(a.ids, ",") != "t2,t3" {
		t.Fatalf("queue changed on expired undo: %v", a.ids)
	}
	a.ids = []string{"t1", "t2", "t3"}

	// Timeout: a fresh enqueue snapshot past its window expires.
	a.enqueueTrackFeedback(library.Track{ID: "t4"}, false)
	if a.undoClear == nil {
		t.Fatal("expected enqueue snapshot")
	}
	a.undoClear.expiresAt = time.Now().Add(-time.Second)
	a.handleQueueKey(runeMsg("u"))
	if a.statusMsg != T("undo_expired") {
		t.Fatalf("status after timeout = %q, want undo_expired", a.statusMsg)
	}
	if strings.Join(a.ids, ",") != "t1,t2,t3,t4" {
		t.Fatalf("queue changed on timed-out undo: %v", a.ids)
	}
}

// TestQueueUndoEnqueueRecentOverlay verifies the recent-overlay e path records
// the same undo snapshot.
func TestQueueUndoEnqueueRecentOverlay(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", FileFormat: "MP3"},
	)
	a.ids = []string{"t1"}
	a.activeOvl = overlayRecent
	a.recentTracks = []library.Track{{ID: "t2"}}
	a.recentTimes = []time.Time{time.Now()}
	a.recentCursor = 0
	a.handleRecentKey(runeMsg("e"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after recent append = %v", a.ids)
	}
	a.activeOvl = overlayQueue
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue after undo = %v, want [t1]", a.ids)
	}
}

// TestQueueUndoBatchEnqueuePaths verifies group, playlist and listening-stats
// enqueues all record a single batch undo snapshot that restores the queue.
func TestQueueUndoBatchEnqueuePaths(t *testing.T) {
	a := testApp(
		library.Track{ID: "t1", Path: "/m/1.mp3", Title: "One", Artist: "A", FileFormat: "MP3"},
		library.Track{ID: "t2", Path: "/m/2.mp3", Title: "Two", Artist: "B", FileFormat: "MP3"},
		library.Track{ID: "t3", Path: "/m/3.mp3", Title: "Three", Artist: "C", FileFormat: "MP3"},
	)
	a.W, a.H = 100, 30
	a.ids = []string{"t1"}
	a.activeOvl = overlayQueue
	a.cursor = 0

	// Playlist batch append: restores the pre-batch queue in one undo.
	a.Update(playlistQueuedMsg{name: "P", ids: []string{"t2", "t3"}})
	if strings.Join(a.ids, ",") != "t1,t2,t3" {
		t.Fatalf("queue after playlist batch = %v", a.ids)
	}
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue after undo playlist batch = %v, want [t1]", a.ids)
	}

	// Listening-stats overlay single enqueue uses the shared feedback path.
	a.activeOvl = overlayListeningStats
	a.lsStats = store.ListeningStats{
		TotalPlays: 2,
		TopTracks:  []store.ListeningStatsTopTrack{{ID: "t2", Title: "Two", Artist: "B", Plays: 2}},
	}
	a.lsCursor = 0
	a.handleListeningStatsKey(runeMsg("e"))
	if strings.Join(a.ids, ",") != "t1,t2" {
		t.Fatalf("queue after listening-stats append = %v", a.ids)
	}
	a.activeOvl = overlayQueue
	a.handleQueueKey(runeMsg("u"))
	if strings.Join(a.ids, ",") != "t1" {
		t.Fatalf("queue after undo listening-stats append = %v, want [t1]", a.ids)
	}
}
