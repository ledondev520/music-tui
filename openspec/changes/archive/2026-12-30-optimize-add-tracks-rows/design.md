# Design

- `renderAddTrackResults` computes `checkIcon := fgColorBold(iconCheck(), mauve) + " "`
  lazily on the first playlist-member row (or up front) and reuses it for
  unselected rows; the selected row keeps `fgColorBoldBg(iconCheck(), mauve, surface0) + " "`.
- The builder pre-grow uses the visible window (`end-start`) since the
  header rows are small and the panel border adds a constant overhead.
- Equivalence covered by existing add-panel tests and the golden snapshots.
