## ADDED Requirements

### Requirement: README 生成键位表唯一

`README.md` SHALL 只包含一份文档正文：一级标题 `# music-tui`、`## 功能特性 / Features` 与 `## 许可证 / License` 各恰好出现一次，库许可证段落以完整的 `MIT，详见 [LICENSE](./LICENSE)。` 结尾；生成键位表块 SHALL 只出现一次且与键位注册表一致。

#### Scenario: README 无重复正文

- **WHEN** 运行文档一致性测试检查 `README.md`
- **THEN** 各顶层标题只出现一次，许可段落完整无截断残留，生成键位表与注册表同步
