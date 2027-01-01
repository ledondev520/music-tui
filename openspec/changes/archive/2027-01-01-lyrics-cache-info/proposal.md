# Proposal: lyrics-cache-info

## Why

Cover-cache management has both `--cover-cache-info` (file count and total
size) and `--clear-cover-cache` (with `--dry-run`), while the online lyrics
cache only has `--clear-lyrics-cache` with no way to inspect its entry count
and disk footprint.  Users diagnosing cache growth or offline lyrics issues
need parity.

## What Changes

- Add `--lyrics-cache-info`: prints `Lyrics cache: N files, X` (formatted
  file size using `library.FormatFileSize`) for `store.LyricsCacheDir()`,
  counting the same cached entries that `--clear-lyrics-cache` clears.
- `--lyrics-cache-info` is a read-only one-shot mode: cannot be combined
  with `--dry-run` or other modes (exit 2); listed in `--help`.
- README command-line table row and CHANGELOG bullet; tests in
  `cmd/music-tui/main_lyrics_cache_info_test.go`.

## Design

- `cli_lyrics.go`: `runLyricsCacheInfo(_ *store.Store, stdout, stderr
  io.Writer) int` resolves `store.LyricsCacheDir()`, builds
  `lyrics.NewCachedProvider(nil, dir)`, uses `CountCache()` for the entry
  count and walks the directory with `os.ReadDir` summing regular file sizes
  (mirroring `coverCacheFiles` semantics, missing dir = empty).
- `cli_args.go`: bool flag `lyricsCacheInfo`; add to `modeCount` and the
  conflict switch with message `--lyrics-cache-info cannot be combined with
  other modes`; help line.
- `main.go` dispatch beside `clearLyricsCache`.
