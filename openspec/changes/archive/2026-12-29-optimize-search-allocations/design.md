# Design

- 新增 `containsFold(haystack, lowerQuery string) bool`：ASCII 时直接按字节比较并跳过无分配；遇到非 ASCII 字节退回 `strings.Contains(strings.ToLower(haystack), lowerQuery)`。对 API 语义无影响。
- `trackMatchesQuery` 的 `DisplayArtist` 当前为空时返回 `"Unknown Artist"`，保持 `DisplayArtist()` 调用不变；只在字段比较处用 zero-alloc contains。
- 测试：表驱动覆盖每种前缀与大小写混合/中文/空查询，断言结果与旧 `strings.Contains(strings.ToLower(...))` 等价。
