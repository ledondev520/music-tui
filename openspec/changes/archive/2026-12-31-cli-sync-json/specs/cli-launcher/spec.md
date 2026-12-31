## ADDED Requirements

### Requirement: 曲库同步 JSON 输出

命令行 SHALL 支持 `--sync-json`：打开本地数据库后对已配置音乐目录（或可选位置参数 `music-dir` 指定的目录）执行与 `--sync` 相同的增量同步，并仅向标准输出打印一个 JSON 对象 `{"added": N, "updated": N, "deleted": N, "error": "<首个非致命扫描错误>"}`（无错误时 `error` 为 `null`），退出 0；目录不存在、不是目录或打开数据库失败时 SHALL 向标准错误输出可读错误并退出 1（不输出 JSON）。该模式 SHALL NOT 启动 TUI 或初始化音频；与其他一次性模式（含 `--sync`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；帮助输出 SHALL 列出该选项。

#### Scenario: 同步空目录输出 JSON

- **WHEN** 已配置音乐目录为空且用户运行 `music-tui --sync-json`
- **THEN** 标准输出为可解析的 JSON 对象且 `added`、`updated`、`deleted` 均为 0、`error` 为 `null`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 同步新增文件计数

- **WHEN** 音乐目录含 1 个可解析的音频文件且曲库为空，用户运行 `music-tui --sync-json` 后再次运行
- **THEN** 第一次的 `added` 为 1、`deleted` 为 0，第二次的 `added` 与 `deleted` 为 0

#### Scenario: 无效目录与模式冲突

- **WHEN** 目录不存在时运行 `--sync-json /no/such/dir`
- **THEN** 标准错误输出可读错误并退出 1
- **WHEN** 同时传入 `--sync-json` 与 `--sync` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误
