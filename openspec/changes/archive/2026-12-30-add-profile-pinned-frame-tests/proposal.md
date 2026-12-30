# Proposal: add-profile-pinned-frame-tests

## Why

The golden render fixtures (`TestGoldenRender`) run under the default Ascii colour profile and, after the previous two no-colour fixes, contain zero SGR escape sequences. That means the colour render paths (`TrueColor`, `ANSI256`, `ANSI`) are no longer covered by any byte-level frame snapshot: a regression in direct-SGR writers, colour quantisation or panel-border fallback would pass CI. Stale doc comments from the no-colour work also still claim unconditional 24-bit output.

## What Changes

- Add a profile-pinned frame snapshot test that renders representative main views and overlays under `TrueColor`, `ANSI256` and `ANSI` profiles and asserts the frames contain the expected SGR sequences and the same visible text (stripped of ANSI) as the Ascii golden frame. Frames are captured as golden files under `testdata/golden/profile/` (or generated deterministically) so colour bytes are locked.
- Fix stale doc comments: `renderCoverArt` (notes plain half-blocks in Ascii), `fgColor*` helpers (return plain text in Ascii), `writeOpenFgHex`/`writeOpenFgBoldHex` callers comments. No behaviour change.
- Keep no-colour contract documented: add a test asserting Ascii frames contain no ESC sequences across all main views/overlays (already added in `no_color_output_test.go`; extend to recent overlay and playlist tree if missing).

## Impact

- `internal/tui/*_golden*_test.go` / new test file, `internal/tui/testdata/golden/profile/*`.
- Comment-only edits in `internal/tui/image_render.go`, `internal/tui/render.go`, `internal/tui/render_tab_playlist.go`.
- 纯测试与注释变更，无行为规格变更（无需 spec delta）。
