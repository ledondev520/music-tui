# Design

- In the fallback branch, build the middle text once (`mid := title`,
  append " · "+sub when sub != "") and fit it with `fitWidth(mid,
  midAvail)` as before.  Then emit the row directly per profile:
  TrueColor `writeStyledOpen`, `iconCol`, `mid`, count parts, reset;
  Ascii plain; default legacy `writeStyledText` path with the joined
  line.
- The count column is written via `writeFitWidthLeftRow` into `sb`
  directly for simple templates, else via `fmt.Sprintf`+`fitWidthLeft`.
