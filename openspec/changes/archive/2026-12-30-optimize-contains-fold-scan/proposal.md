## Why

`containsFold` 是搜索过滤（每次按键全库扫描）最热的函数（采样中
~24% 时间）：当前 ASCII 分支为每个起始位置重新比较整个查询长度，
且内层逐字符检查大小写转换；同时每次调用都对 `s` 和 `q` 各做一次
全串 ASCII 扫描。查询 `q` 在同一帧的所有曲目间不变，可以只扫描一次；
匹配算法可以改为首字节快速跳过（beyond first-byte match）与更紧凑的
内联比较，进一步减少大量无效起始位置的比较。

## What Changes

- `trackMatchesQuery` 中把当前查询的“是否纯 ASCII”在大循环外计算一次
  （新增 `containsFoldASCII(s, q string)` 或 `foldMatcher`），避免每条
  曲目、每个字段重复扫描 `q` 的 ASCII 性。
- `containsFold` ASCII 路径增加首字符快速跳过：先比较首字符（折叠为大写
  比较）再比较剩余字符，减少长查询下的逐起始位置比较次数。
- 保持非 ASCII 回退 `strings.Contains(strings.ToLower(s), q)` 与原语义。

## Capabilities

无行为变化；纯搜索性能优化（`skip_specs: true`）。

## Impact

- `internal/tui/search.go`：优化 `containsFold`；`trackMatchesQuery` 使用
  预计算的查询 ASCII 标志。
- 现有 `search_test.go` 的等价性与零分配测试保持通过；
  `BenchmarkSelectTrackIndices10K` / `BenchmarkApplyFilter10K/Prefix` 改善。
