# Design

- Condition becomes `(b != 0xE0 || s[i+1] >= 0xA0) && (b != 0xED || s[i+1] < 0xA0)`.
- Same accepted set of byte sequences.
