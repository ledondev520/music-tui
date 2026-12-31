## Context

pprof of `BenchmarkViewNormal10K` (30a1088) shows `renderCenteredPanelBorder` (4.8% flat, 11.8% cum), `measurePanelLinesInto` (4.1%, 6.1%), `renderPanelBorderBlock` (1.1%, 10.4%), `strWidth` (9.3%) and `strings.Builder.WriteString` (4.6%). The bordered panel fast paths re-scan content multiple times per frame.

## Decisions

- Add `panelLineLayout` holding `widths []int`, `starts []int`, `ends []int` (byte offsets of each line inside content without the newline), `ok bool`, built by one scanner `layoutPanelLines(content string, innerW int, buf *panelLayoutBuf)`. The scanner keeps the existing validity rules verbatim: plain SGR only (ESC [ params m), no tabs/CRs/control bytes, every line width <= innerW, no style left active at a newline or at the end, non-ASCII runs measured via `strWidth`.
- Stack-backed buffers (fixed-size arrays inside a `panelLayoutBuf` value) avoid heap allocation for typical panels; taller content grows them with append.
- `renderPanelBorderBlock` and `renderCenteredPanelBorder` take the layout, compute `Grow` from the measured byte counts (content bytes + padding + edges), and write each line with `content[starts[i]:ends[i]]`; empty trailing lines are represented by `starts[i] == ends[i] == len(content)`.
- `measurePanelLinesInto` delegates to the same scanner and copies widths out, preserving its `([]int, bool)` contract.
- Fallback behaviour is unchanged: invalid content returns `ok=false` and callers render through lipgloss style as before.

## Risks

- Any divergence in validity rules changes which path renders; the new tests compare both functions against the legacy implementation over a corpus (profiles, widths, CJK, emoji, SGR, tabs, CRs, over-wide lines, very tall content).
