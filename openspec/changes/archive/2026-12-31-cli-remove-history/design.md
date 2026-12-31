# Design
- `runRemoveHistory(st, paths, dryRun, stdout, stderr)` loads `RecentTrackEntries(0)`, maps cleaned paths to library IDs (same rules as `--queue-remove`), counts entries whose ID is in the drop set, and calls `st.RemovePlayHistory(id)` per matched ID. Cumulative stats are untouched.
- Reuses `stringListFlag` for repeatable `--remove-history`; adds to dry-run support set, modeCount, conflict cases, help (History & stats group), README.
