# Design

- First pass scan `foldASCII`: if no byte in 'A'..'Z', return `s` unchanged.
  Otherwise keep the current builder loop (it preserves non-ASCII bytes).
- `keys` stored in one slice of structs; `order` as `[]int`; after sorting
  `order` with `slices.SortStableFunc(order, func(i, j int) int { ... })`
  using `sortKeyCompare` returning -1/0/1, apply the permutation to `tracks`
  in place using a visited bitmap (`[]bool`) to avoid the second Track copy.
  Since `Track` contains strings/slices this is pointer-sized copies either
  way; the in-place cycle avoids allocating `sorted []Track` (10k * ~160B).
