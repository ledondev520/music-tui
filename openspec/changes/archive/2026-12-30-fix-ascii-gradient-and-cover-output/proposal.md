# Proposal: fix-ascii-gradient-and-cover-output

## Why

The previous change made playlist list rows emit plain text in the
colourless `Ascii` profile. Other direct-SGR writers still bypass the
colour profile: `gradientText`/`gradientTextBg`/`writeGradientRule`/
`writeCenteredGradientText` always emit 24-bit SGR per rune, and
`renderCoverArt` always emits 24-bit half-block colours. On a no-colour
terminal (`NO_COLOR`, `TERM=dumb`, Ascii profile) those surfaces still
receive true-colour escapes, contradicting the no-colour contract.

## What Changes

- `gradientText` / `gradientTextBg` / `writeGradientRule` /
  `writeCenteredGradientText` emit plain text when the colour profile is
  Ascii.
- `fgColor` / `fgColorBold` / `fgColorBoldBg` return their input unchanged in
  Ascii (matching `ansiStyled`), so playing/selected track rows and the
  add-tracks checkmark emit no true-colour escapes there either; the
  add-tracks panel drops its now-redundant Ascii branch.
- `renderCoverArt` emits plain half-block glyphs (`▀`/` `) with no SGR in
  Ascii profile, keeping the same layout and width.
- Cover art cache key includes the colour profile so toggling profile (or
  test profile changes) never serves a cached styled render for the other
  profile.
- Update `library-browsing` spec requirement 无明显色终端保持纯文本输出 to
  cover all surfaces, and add regression tests across profiles.

## Impact

- `internal/tui/render.go`: gradient helpers.
- `internal/tui/image_render.go`: cover art renderer.
- `internal/tui/render_cache.go`: include colour profile in cover cache key.
- Tests: new cross-profile tests for gradient and cover output; no golden
  fixture changes (goldens run in Ascii and gradient is not in them except
  fullscreen/mini player fixtures? verify).
