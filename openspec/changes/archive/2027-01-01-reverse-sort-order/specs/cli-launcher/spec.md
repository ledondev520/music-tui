## ADDED Requirements

### Requirement: 倒序排序旗标

命令行 SHALL 提供修饰旗标 `--sort-desc`：与 `--sort-by` 同用时，把所有按 `--sort-by` 排序的只读列表、导出、队列/歌单排序与分组列表的最终顺序反转为相反方向（稳定排序的并列项次序同样反转）；单独使用 `--sort-desc` 而不带 `--sort-by` SHALL 退出 2；`--sort-desc` SHALL 出现在帮助与 README 生成文档中。

#### Scenario: 曲库列表倒序

- **WHEN** 用户运行 `--list-tracks --sort-by title --sort-desc`
- **THEN** 曲目按标题降序输出，末尾计数与正序一致

#### Scenario: 缺少排序字段

- **WHEN** 用户仅运行 `--list-tracks --sort-desc`
- **THEN** 命令退出 2 并在标准错误提示需要 `--sort-by`
