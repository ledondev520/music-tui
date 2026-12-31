# Tasks
## 1. TUI
- [x] 1.1 Add actionQueueDedupe binding, i18n strings, handler with undo snapshot
- [x] 1.2 Regenerate README key tables via go generate
- [x] 1.3 Tests: dedupe keeps first order, dangling IDs, no-op single/no-dup, filter cleared, undo restores order+cursor, keymap/README/help listing
## 2. Verification
- [x] 2.1 Run gofmt, go generate, build, vet, test, race, golangci-lint, openspec validate
