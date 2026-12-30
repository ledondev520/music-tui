# Design

- Use `splitCountTemplate(T("queue_count"))`; when simple, measure the chip
  width with `strWidth(prefix)+digitsWidth(len(a.ids))+strWidth(suffix)` and
  build the styled chip from `" " + prefix + digits + suffix + " "` without
  `fmt.Sprintf`.  Keep the old `fmt.Sprintf` path when the template is not
  a single-%d format.
- Equivalence is covered by the existing status-bar golden snapshots and a
  focused unit test comparing the formatted text for queue lengths 0, 1, 9,
  10, 100, 1000.
