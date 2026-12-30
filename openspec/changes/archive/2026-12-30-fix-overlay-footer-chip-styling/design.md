# Design

- `renderFooterChips`: builder pre-sized to `16 + len(hints)*24`; for each
  hint, when profile is TrueColor writeStyled(lavender, bold, "❮", key, "❯")
  then writeStyled(overlay0, false, " ", label, "  "); other profiles emit
  the former ansiStyled calls so quantisation stays identical.  Note: the old
  code produced `ansiStyled("❮"+key+"❯")` as one segment and
  `ansiStyled(" "+label+"  ")` as another; writeStyled with multiple parts
  emits one SGR prefix + parts + reset — identical bytes for TrueColor.
- renderBinding: same approach; compute chipW from 2+strWidth(key) (key is
  plain text), pad with writeSpaces to keyColW, then label via
  ansiStyled/truncate.  Careful with existing behaviour: `"  " + chip + "  "
  + label`, where chip may include trailing spaces.
