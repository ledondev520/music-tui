## Context

`renderSharedTrackList` computes the header annotation from the localized template `track_list_total_duration` (" · %s") and the formatted total duration. It currently allocates a label string, an `fmt.Sprintf` result and a `strWidth` pass per frame.

## Decisions

- `writeQueueTotalDuration(b, d) bool` writes `mm:ss` (below one hour) or `H:MM:SS` directly using `writeDuration` / `writeIntBytes`.
- `queueTotalDurationWidth(d)` mirrors that width arithmetic using `durationTextWidth`, `digitsWidth` and zero-padded two-digit widths.
- `writeTrackListDurationLabel(b, tmpl, d) int` splits the template at the single `%s` (rejecting templates with extra `%` verbs or none), writes prefix + duration + suffix, and sums `strWidth` of the two constant template parts plus the computed duration width. Non-single-`%s` templates use `formatQueueTotalDuration` + `fmt.Sprintf`, preserving behaviour for custom translations.
- `renderSharedTrackList` builds the annotation in a small reusable builder (`Grow(24)`) and stores `durText`/`durW` as before so downstream header fitting code is untouched.

## Risks

- Width arithmetic must match `strWidth` exactly; tests compare `writeTrackListDurationLabel` with the old `fmt.Sprintf` + `strWidth` path over durations from 0 through multi-hour values and both languages.
