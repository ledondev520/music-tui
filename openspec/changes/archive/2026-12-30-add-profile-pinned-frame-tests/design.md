# Design

- Reuse `newGoldenApp` and the same `View()` fixture cases as `TestGoldenRender`, but pin the lipgloss colour profile inside a subtest. Store one snapshot per (case, profile) to catch byte drift. Since goldens are deterministic across runs (fixed tracks, no time), write the fixtures once with `-update-golden` support via a shared helper or dedicated flag.
- Keep the snapshot small: normal, fullscreen, playlist-list, playlist-tracks, recent, help, settings, queue in TrueColor/ANSI256/ANSI.
- For the Ascii no-ESC check, iterate all views and assert `!strings.Contains(out, "\x1b[")`.
