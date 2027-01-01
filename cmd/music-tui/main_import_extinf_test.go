package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportPlaylistEXTInfFallback(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	dir := t.TempDir()
	list := filepath.Join(dir, "titles.m3u")
	content := "#EXTM3U\n#EXTINF:120,Y - Alpha\n#EXTINF:180,Beta\n#EXTINF:60,Nobody - Missing\n"
	if err := os.WriteFile(list, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportPlaylist(st, list, "FromTitles", false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Imported 2 tracks into FromTitles") {
		t.Fatalf("stdout=%q", out.String())
	}
	if !strings.Contains(errOut.String(), `no track matches "Nobody - Missing"`) {
		t.Fatalf("stderr=%q", errOut.String())
	}
	pls, err := st.GetPlaylists()
	if err != nil {
		t.Fatal(err)
	}
	var id string
	for _, p := range pls {
		if p.Name == "FromTitles" {
			id = p.ID
		}
	}
	if id == "" {
		t.Fatalf("playlist not created: %+v", pls)
	}
	tracks, err := st.GetPlaylistTracks(id)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 2 || tracks[0].ID != "a" || tracks[1].ID != "b" {
		t.Fatalf("tracks = %+v", tracks)
	}
}

func TestImportQueueEXTInfFallback(t *testing.T) {
	st, _ := exportUnchangedStore(t)
	list := filepath.Join(t.TempDir(), "q.m3u")
	if err := os.WriteFile(list, []byte("#EXTM3U\n#EXTINF:1,X - Beta\n#EXTINF:1,Y - Alpha\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportQueue(st, list, false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Queued 2 tracks") {
		t.Fatalf("stdout=%q", out.String())
	}
	raw, _ := st.GetSetting("queue_ids")
	if !strings.Contains(raw, `"b"`) || !strings.Contains(raw, `"a"`) || strings.Index(raw, `"b"`) > strings.Index(raw, `"a"`) {
		t.Fatalf("queue setting = %q, want b before a", raw)
	}
	// A second import is deduplicated by the queue; next on an empty queue
	// inserts in file order.
	if _, err := st.DeleteSettings("queue_ids"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runImportQueueNext(st, list, false, &out, &errOut); code != 0 {
		t.Fatalf("next code=%d stderr=%q", code, errOut.String())
	}
	raw, _ = st.GetSetting("queue_ids")
	if !strings.Contains(raw, `"b"`) || !strings.Contains(raw, `"a"`) || strings.Index(raw, `"b"`) > strings.Index(raw, `"a"`) {
		t.Fatalf("queue setting after next = %q, want b before a", raw)
	}
}

func TestImportFileURIAndPathWinsOverTitles(t *testing.T) {
	st, tracks := exportUnchangedStore(t)
	dir := t.TempDir()
	uri := "file://" + strings.ReplaceAll(tracks[1].Path, " ", "%20")
	list := filepath.Join(dir, "uri.m3u")
	content := "#EXTM3U\n#EXTINF:1,Y - Alpha\n" + uri + "\n"
	if err := os.WriteFile(list, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := runImportPlaylist(st, list, "URIOnly", false, &out, &errOut); code != 0 {
		t.Fatalf("code=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Imported 1 tracks into URIOnly") {
		t.Fatalf("stdout=%q stderr=%q", out.String(), errOut.String())
	}
	if errOut.Len() != 0 {
		t.Fatalf("unexpected stderr %q", errOut.String())
	}
}
