package online

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lonsty/music-tui/internal/library"
)

func TestLrcLibProvider_Fetch_InstrumentalSkipsSearch(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path != "/api/get" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(lrcLibResponse{ID: 1, Instrumental: true})
	}))
	defer srv.Close()
	withTestBase(t, srv.URL+"/api")

	lines, err := NewLrcLibProvider().Fetch(context.Background(), library.Track{Title: "Song", Artist: "Artist"})
	if err != nil || lines != nil {
		t.Fatalf("lines=%v err=%v, want nil,nil for instrumental", lines, err)
	}
	if hits != 1 {
		t.Fatalf("hits = %d, want only the exact lookup", hits)
	}
}

func TestLrcLibProvider_Fetch_UnknownArtistReturnsNil(t *testing.T) {
	p := &LrcLibProvider{client: http.DefaultClient}
	lines, err := p.Fetch(context.Background(), library.Track{Title: "Song"})
	if err != nil || lines != nil {
		t.Fatalf("lines=%v err=%v, want nil,nil for unknown artist", lines, err)
	}
	if lines, err := p.Fetch(context.Background(), library.Track{Artist: "Artist"}); err != nil || lines != nil {
		t.Fatalf("missing title: lines=%v err=%v, want nil,nil", lines, err)
	}
}

func TestLrcLibProvider_Fetch_Non2xxExactError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	withTestBase(t, srv.URL+"/api")

	_, err := NewLrcLibProvider().Fetch(context.Background(), library.Track{Title: "Song", Artist: "Artist"})
	if err == nil {
		t.Fatal("expected error for 500 response")
	}
}

func TestLrcLibProvider_SearchSkipsInstrumentalOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode([]lrcLibResponse{
			{ID: 1, ArtistName: "Artist", Instrumental: true, PlainLyrics: "nope"},
		})
	}))
	defer srv.Close()
	withTestBase(t, srv.URL+"/api")

	lines, err := NewLrcLibProvider().Fetch(context.Background(), library.Track{Title: "Song", Artist: "Artist"})
	if err != nil || lines != nil {
		t.Fatalf("lines=%v err=%v, want nil,nil when all hits instrumental", lines, err)
	}
}
