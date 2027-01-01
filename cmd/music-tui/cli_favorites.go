package main

import (
	"fmt"
	"io"

	"github.com/lonsty/music-tui/internal/store"
)

// favoriteTrackIDs resolves track paths to deduplicated library IDs,
// preserving the order in which they were first mentioned.
func favoriteTrackIDs(st *store.Store, paths []string, stderr io.Writer) ([]string, bool) {
	ids, ok := resolveCLITrackIDs(st, paths, stderr)
	if !ok {
		return nil, false
	}
	seen := make(map[string]struct{}, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, true
}

// runFavoriteTracks adds (add=true) or removes (add=false) the given track
// paths in the built-in favorites playlist.  Only membership changes are
// counted: favoriting an already-favorited track does not count again.
func runFavoriteTracks(st *store.Store, paths []string, add, dryRun bool, stdout, stderr io.Writer) int {
	ids, ok := favoriteTrackIDs(st, paths, stderr)
	if !ok {
		return 1
	}
	return applyFavoriteMembership(st, ids, add, dryRun, stdout, stderr)
}

// applyFavoriteMembership adds (add=true) or removes (add=false) ids in the
// built-in favorites playlist, counting only membership changes, then prints
// the favorite/unfavorite summary (or its dry-run preview).
func applyFavoriteMembership(st *store.Store, ids []string, add, dryRun bool, stdout, stderr io.Writer) int {
	changed := 0
	for _, id := range ids {
		in, err := st.IsTrackInPlaylist(store.FavoritesPlaylistID, id)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: favorites: %v\n", err)
			return 1
		}
		if in == add {
			continue
		}
		changed++
		if dryRun {
			continue
		}
		if add {
			count, _ := st.PlaylistTrackCount(store.FavoritesPlaylistID)
			if err := st.AddTrackToPlaylist(store.FavoritesPlaylistID, id, count); err != nil {
				_, _ = fmt.Fprintf(stderr, "music-tui: favorites: %v\n", err)
				return 1
			}
		} else if err := st.RemoveTrackFromPlaylist(store.FavoritesPlaylistID, id); err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: favorites: %v\n", err)
			return 1
		}
	}
	if dryRun {
		if add {
			_, _ = fmt.Fprintf(stdout, "Would favorite %d tracks\n", changed)
		} else {
			_, _ = fmt.Fprintf(stdout, "Would unfavorite %d tracks\n", changed)
		}
		return 0
	}
	if add {
		_, _ = fmt.Fprintf(stdout, "Favorited %d tracks\n", changed)
	} else {
		_, _ = fmt.Fprintf(stdout, "Unfavorited %d tracks\n", changed)
	}
	return 0
}

// runFavoritePlaylist adds (add=true) or removes (add=false) every track of
// the named playlist in favorites, skipping no-op membership changes.
func runFavoritePlaylist(st *store.Store, name string, add, dryRun bool, stdout, stderr io.Writer) int {
	pl, ok := lookupPlaylistForCLI(st, name, stderr)
	if !ok {
		return 1
	}
	tracks, err := st.GetPlaylistTracks(pl.ID)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: favorites: %v\n", err)
		return 1
	}
	ids := make([]string, len(tracks))
	for i := range tracks {
		ids[i] = tracks[i].ID
	}
	return applyFavoriteMembership(st, ids, add, dryRun, stdout, stderr)
}

// runFavoriteSearchMutation adds (add=true) or removes (add=false) every
// library track matching any of queries using the shared search semantics.
// Multiple queries are unioned and deduplicated; already-members (or
// non-members when removing) are skipped when counting changes.
func runFavoriteSearchMutation(st *store.Store, queries []string, add, dryRun bool, stdout, stderr io.Writer) int {
	seen := make(map[string]struct{})
	var ids []string
	for _, q := range queries {
		matched, err := matchLibraryTracks(st, q)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: load library: %v\n", err)
			return 1
		}
		for i := range matched {
			if _, dup := seen[matched[i].ID]; dup {
				continue
			}
			seen[matched[i].ID] = struct{}{}
			ids = append(ids, matched[i].ID)
		}
	}
	return applyFavoriteMembership(st, ids, add, dryRun, stdout, stderr)
}

// favoritesTrackCount returns the number of live tracks in the built-in
// favorites playlist (0 when the playlist row does not exist yet).
func favoritesTrackCount(st *store.Store) (int, error) {
	return st.PlaylistTrackCount(store.FavoritesPlaylistID)
}

// runClearFavorites removes every track from the built-in favorites playlist.
// The playlist itself stays available.
func runClearFavorites(st *store.Store, dryRun bool, stdout, stderr io.Writer) int {
	n, err := favoritesTrackCount(st)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "music-tui: clear favorites: %v\n", err)
		return 1
	}
	if dryRun {
		_, _ = fmt.Fprintf(stdout, "Would clear %d favorites\n", n)
		return 0
	}
	cleared := 0
	if n > 0 {
		cleared, err = st.ClearPlaylistTracks(store.FavoritesPlaylistID)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "music-tui: clear favorites: %v\n", err)
			return 1
		}
	}
	_, _ = fmt.Fprintf(stdout, "Cleared %d favorites\n", cleared)
	return 0
}

// runListFavorites prints the favorites playlist tracks in text form.  An
// absent or empty favorites playlist prints an empty list rather than an
// error.
func runListFavorites(st *store.Store, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr io.Writer) int {
	return runPlaylistTracks(st, store.FavoritesPlaylistID, outPath, query, sortBy, limit, absolute, csv, dryRun, stdout, stderr)
}

// runListFavoritesJSON prints the favorites playlist tracks as JSON.
func runListFavoritesJSON(st *store.Store, query, sortBy string, limit int, stdout, stderr io.Writer) int {
	return runPlaylistTracksJSON(st, store.FavoritesPlaylistID, query, sortBy, limit, stdout, stderr)
}
