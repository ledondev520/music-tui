# Proposal: optimize-lyrics-none-in-builder

## Why

`currentLyricPreview` returns `lyricsNoneText()` when no lyrics are
available, and `lyricsNoneText` concatenates the lyrics icon (plus a
space) with the localized "no lyrics" label in a fresh `strings.Builder`
on every call — one allocation per rendered frame in the mini player and
mini lyrics.  The mini players then copy the result through `truncate`
and `writeCenterLines`.

## What Changes

- Replace the `lyricsNoneText` concatenation with `iconWithSpace` +
  `T("no_lyrics")` written straight into the caller's output, or cache
  the string when either part is empty.
- Change `buildMiniPlayerContentDirect` and `buildMiniLyricsContentDirect`
  so that when no lyrics are loaded the placeholder is truncated and
  written into the content builder without first materialising the
  concatenated string.
- Keep `lyricsNoneText` for callers that need the full string (plain-text
  lyrics panel tests etc.).

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
