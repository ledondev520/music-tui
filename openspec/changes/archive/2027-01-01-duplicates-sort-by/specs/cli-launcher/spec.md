## ADDED Requirements

### Requirement: 重复曲目报告排序选项

命令行 `--duplicate-report`、`--duplicate-report-json` 以及 `--duplicate-report-m3u` / `--duplicate-report-m3u-all` 导出 SHALL 接受 `--sort-by` 取值 `identity`（默认，按重复身份排序）、`count`（成员数降序，同数保持身份序）或 `quality`（最佳格式质量升序，同质量保持身份序），并在过滤 `--query` 之后、截断 `--limit` 之前排序；其他取值 SHALL 以退出码 2 报错。帮助输出与 README 命令行表 SHALL 列出该选项。

#### Scenario: 按成员数导出重复报告

- **WHEN** 曲库有两个重复组（成员数 2 与 3），用户运行 `--duplicate-report --sort-by count`
- **THEN** 首行输出成员数为 3 的组
- **WHEN** 用户运行 `--duplicate-report-m3u /tmp/d.m3u --sort-by quality`
- **THEN** 导出的最佳成员顺序按最佳格式质量升序排列
