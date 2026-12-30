# Design

- Title: TrueColor `writeStyledOpen(mauve, bold)` + iconWithSpace(info) +
  `T("info_title")` + reset; Ascii plain.
- Field row: for each wrapped segment, write `"  "` + styled padded label
  (TrueColor `writeStyledOpen(lavender, bold)` + label + padding + reset;
  Ascii plain) + `"  "` + styled value (TrueColor `writeStyledOpen(text)` +
  seg + reset; Ascii plain); continuation rows write indent + value.
  Empty value rows are skipped as before.
