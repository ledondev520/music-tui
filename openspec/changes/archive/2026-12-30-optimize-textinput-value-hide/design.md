# Design

- In `renderSharedTrackList`, read `value := a.searchInput.Value()` and
  `q := strings.TrimSpace(value)` once near the top of the function; pass
  `q` into the header filtering branch and the empty-state search check.
  This saves one `Value()` allocation in frames where the track list is
  empty with a query, and keeps the rest identical.
