## Why

The CLI can list duplicate tracks (`--duplicate-report`) but the TUI has no way to inspect duplicates without leaving it. Users browsing a library with several formats of the same song must either run a separate command or guess which playlist to dedupe.

## What Changes

- New `library.duplicate_report` action bound to `7` globally opens a duplicate report overlay listing every group of tracks sharing the duplicate identity (artist/album/title), highest-quality member first with its format.
- The overlay is a read-only scrollable list with cursor navigation, `/` filter, `p` play selected group's best member, `e` / `E` enqueue all group members, and `Esc` to close; it uses the existing overlay box, footer chips and scroll rendering.
- Empty library or no duplicate groups shows a localized empty message.
- Duplicate grouping moves to `internal/library` so the TUI and the CLI share one implementation.

## Capabilities

- `keybinding-system`: new `library.duplicate_report` bound to `7` and its help / README rows.
- `playback-control` / `library-browsing`: no change in behaviour; the overlay lives in `library-browsing` spec delta.

## Impact

- `internal/library/duplicates.go`, `internal/tui/keymap.go`, `i18n.go`, `state.go`, `keys.go`, `render.go`, `render_overlays.go`, new `internal/tui/duplicates.go`, tests; CLI `collectDuplicateGroups` delegates to the shared library helper.

## Non-Goals

- No destructive dedupe action from the overlay; users keep `--dedupe-playlist` or playlist `D`.
- No per-member removal; the report is read-only.
