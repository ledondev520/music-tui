# Tasks

- [x] Add six move-top/bottom actions to `keymap.go` registry with `T`/`B` bindings in the three scopes and EN/ZH i18n keys
- [x] Implement queue move-to-top/bottom with undo snapshot in `queue.go`
- [x] Implement playlist track move-to-top/bottom with order undo and persistence in `context_playlist.go` and `actions_playlist.go`
- [x] Implement playlist list move-to-top/bottom with move undo in `keys_playlist.go`
- [x] Add tests `internal/tui/move_top_bottom_test.go` covering all three scopes and undo
- [x] Run `go generate ./...` to refresh README key tables, update CHANGELOG
- [x] Run gates, refresh golden if needed, archive and validate
