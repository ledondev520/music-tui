# Design

- Fast path: scan bytes; if `b < 0x20` or `b == 0x7f` → fall through to
  the generic path (control byte needs cleaning).  If any `b >= 0x80` →
  fall through (non-ASCII whitespace/controls need `unicode`).  Otherwise
  trim the leading/trailing ASCII spaces (`' '`, `\t`, `\n`, `\r`, `\v`,
  `\f`) which all fall in the control/space set handled by
  `strings.TrimSpace` for ASCII — but tabs/newlines are controls and
  already fell through.  So trimming only ASCII spaces is exact for this
  branch.
- Result is a subslice of the input, no allocation.
