## Design

- 保持 `renderUnclipped() string` 的原签名（如有测试直接引用？目前无外部调用，
  只有 `render()` 调用它；为减少变动直接改为返回 `(string, bool)`）。
- `clipToTerminal` 对已知宽度安全的帧无需逐行验证：每个块的行宽均 = a.W，
  拼接仅插入 '\n'，不存在超过 a.W 的行。
- 注意 `blockLinesWidth` 要求空块返回 false，所以只有三段都非空且全宽时
  才 widthSafe。
