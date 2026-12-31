# Tasks
## 1. TUI
- [x] 1.1 Add actionPlaylistDedupe binding, i18n strings, handler with undo snapshot and shared dedupe helper
- [x] 1.2 Regenerate README key tables via go generate and update README feature row
- [x] 1.3 Tests: dedupe keeps highest quality + first order, no-op without duplicates/single/empty, filter cleared, undo restores order+cursor, expired undo, other view A/B no leak
## 2. Verification
- [x] 2.1 Run gofmt, go generate, build, vet, test, race, golangci-lint, openspec validate
