# Design

- `TrackMatchesTokens`：
  ```go
  if len(ascii) == len(tokens) {
      for i := range tokens {
          if !TrackMatchesQueryPre(t, tokens[i].Field, tokens[i].Term, ascii[i]) { return false }
      }
      return true
  }
  ```
  剩余回退路径保持原逻辑（每个 token 计算 `IsASCII(tok.Term)`）。
- `TrackMatchesQueryPre` default 分支：`title := t.DisplayTitle()` 后比较 title 一次、artist、albumArtist、album；title 分支同样单次调用（现状已单次，default 也单次但 `DisplayTitle` 与 `SanitizeDisplayText` 内部已快路径）。
- 实测：改完跑 `BenchmarkApplyFilter10K/Prefix`、`/LosslessFirst`、`BenchmarkSelectTrackIndices10K` 前后对比，只保留实测有收益的改动；若收益在噪声内，则同时把 `ContainsFoldPre` 的单字节 query 判断从 `strings.IndexByte` 两 case 扩成一条预 computed pair（保持语义）。
- 所有搜索语义测试（tui search_test/filter_index_fast_test/library search_test）必须通过。

## Verification

- 基准对比、全套门禁。
