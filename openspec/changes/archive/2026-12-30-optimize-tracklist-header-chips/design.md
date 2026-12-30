# Design

- Add a helper `writeSearchFilterChip(sb *strings.Builder, q string) bool`
  that checks the profile is TrueColor or Ascii and the localized
  `search_filter_active` template has exactly one `%s` (and no other `%`);
  split it into prefix/suffix, compute width, write TrueColor styled prefix
  + parts + query + reset, a space, and the clear-filter chip (using
  `renderChip` or direct styled chip), and return true; otherwise leave the
  legacy path untouched.
- Equivalence is covered by the existing search golden fixture and unit test
  across profiles and languages.
