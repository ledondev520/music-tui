## Design

- `enqueue`:
  ```go
  if front {
      a.ids = append(a.ids, "")
      copy(a.ids[1:], a.ids[:len(a.ids)-1])
      a.ids[0] = id
  } else {
      a.ids = append(a.ids, id)
  }
  ```
- `popPlayableQueueID` 在切掉首项后若 `cap(a.ids) > 64 && cap(a.ids) > 4*len(a.ids)`
  收缩为等长拷贝，防止长期引用旧底层数组。
