# Design

- 2-byte lead `0xC2..0xDF` + continuation → `rune(b&0x1F)<<6 | rune(s[i+1]&0x3F)`.
- 3-byte lead `0xE0..0xEF` with continuation bytes; reject overlong
  (`0xE0` followed by `<0xA0`) and surrogates (`0xED` followed by `>=0xA0`)
  by falling through to `utf8.DecodeRuneInString`.
- Every candidate rune is still checked by `narrowSingleWidthRune`; any
  non-narrow rune falls back to `ansi.StringWidth` as before.
