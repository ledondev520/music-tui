# Spec Delta

## ADDED Requirements

### Requirement: 在线请求标识

发往在线歌词来源的 HTTP 请求 SHALL 携带能标识本应用的 User-Agent，包含项目名称与仓库地址；SHALL NOT 依赖或编造未发布的版本号。

#### Scenario: 请求携带 User-Agent

- **WHEN** 应用向在线歌词来源发起查询
- **THEN** 请求头包含 `music-tui` 与当前仓库地址
- **AND** 不包含过期或虚构的版本号
