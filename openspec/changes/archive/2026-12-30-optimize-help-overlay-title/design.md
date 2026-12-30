# Design

- Inspect `renderHelpOverlay` and the `renderScrollableOverlay` input slices;
  replace repeated `ansiStyled` construction of constant rows with a single
  builder or cached strings where safe (language/icon changes invalidate).
- Golden help snapshot must remain byte-identical.
