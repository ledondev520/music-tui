# Design

- Move `profile := lipgloss.ColorProfile().Name()` before `for i := start;
  i < end; i++`.  Move `preW, sufW := strWidth(prefix), strWidth(suffix)`
  out of the loop (used by the direct row writer); the fallback branch
  keeps its `fitWidthLeft(fmt.Sprintf(...))`.
