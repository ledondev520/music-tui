## Design

- `containsFold` 保留原签名（测试直接调用），内部委托
  `containsFoldPre(s, q, qASCII)`，由调用方预计算 `qASCII`。
- ASCII 内层：`toLower(s[i]) == q[0]` 才比较其余字符，内层同样内联折叠。
- `trackMatchesQuery` 签名新增 `qASCII bool`？为不破坏现有调用，保留
  `trackMatchesQuery` 原签名并在内部用 `qASCIIOf(q)` 计算一次（每次调用
  一次），以及在 `selectTrackIndices` 循环前计算并传参给新的
  `trackMatchesQueryPre`。这样单次 `trackMatchesQuery` 测试调用不变，
  整库扫描只扫描一次 `q`。
