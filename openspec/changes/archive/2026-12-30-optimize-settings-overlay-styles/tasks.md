## 1. Implementation

- [x] 1.1 Add `settingsRowLine` helper matching selected-row styling.
- [x] 1.2 Replace `spaceStyle`/`labelStyle`/`valueStyle` renders in `renderSettingsOverlay` with `ansiStyled`.
- [x] 1.3 Remove the now-unused `styleSettings*`, `styleOverlayKey`, `styleOverlayValue` declarations.

## 2. Verification

- [x] 2.1 Add equivalence test against lipgloss across colour profiles.
- [x] 2.2 Run gofmt, go generate, build, vet, test, race, golangci-lint, golden tests, openspec validate.
