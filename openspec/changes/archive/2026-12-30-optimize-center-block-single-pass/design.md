# Design

- First scan records each line width in a stack buffer and the widest line,
  as today.
- Compute:
  - `placedW = max(widest, w)`
  - horizontal: if `w > widest`, each line gets `total = w - lw`,
    `right = (total+1)/2`, `left = total - right`; otherwise lines are
    unchanged;
  - vertical: if `h > lines`, `spilt = (gap+1)/2`, `top = gap - spilt`,
    `bottom = gap - top`; top rows are `placedW` spaces, then the content,
    then bottom rows.
- Single builder `Grow(len(content) + w*nLines + gap*(placedW+1) + 16)`.
- Use `writeSpaces` for blank rows and padding instead of `strings.Repeat`
  for the blank-line string.
