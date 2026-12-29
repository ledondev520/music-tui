# Proposal

## Why

项目已使用 OpenSpec，但现有 6 份 spec 只覆盖三次历史变更引入的行为，曲库摄入、播放控制、音效、歌词链路、设置与会话等已实现能力没有对应规格。同时同一组约束散落在 `CLAUDE.md`、`CONTRIBUTING.md`、`ARCHITECTURE.md`、`README.md` 四处重复维护，`CHANGELOG.md` 也未随归档同步。结果是规格无法作为行为的唯一真相，文档间的重复说明还会随后续改动持续漂移。

## What Changes

- **补齐 baseline specs**：为当前已实现但未写入规格的五组能力新增 spec，覆盖曲库摄入、播放控制、音频效果、歌词来源链、设置与会话恢复。仅记录当前行为，不新增或改变用户可见行为。
- **建立文档单一来源**：每份文档只承担一种职责。规格描述行为契约；`ARCHITECTURE.md` 只记录结构边界与不变量；`CONTRIBUTING.md` 只保留环境、门禁、提交与评审；`README.md` 只面向用户；`CLAUDE.md` 只作为 agent 协作入口并链接其他文档；`CHANGELOG.md` 记录发布变更。
- **去重合并**：删除 `CLAUDE.md`、`CONTRIBUTING.md`、`ARCHITECTURE.md`、`README.md` 之间重复的构建门禁、代码约束与扩展检查清单，每类信息只在一处维护。
- **固化流程配置**：在 `openspec/config.yaml` 的 `rules` 与 `operations` 中写入文档归属、artifact 编写要求，以及 apply/archive 时同步 `CHANGELOG.md` 的规则。
- **版本约束**：版本号原则上只在第三位累加，未明确要求时不进入第二位；该约束写入协作约定与流程配置，当前不修改任何版本号。

## Capabilities

### New Capabilities

- `library-ingestion`: 曲库扫描、支持格式、标准排序、格式质量偏好与封面缓存。
- `playback-control`: 播放/暂停、切歌、跳转、音量、播放模式、全屏与封面展示、媒体键接收。
- `audio-effects`: 8-bit 芯片音乐转换与切换、Lo-Fi 虚拟采样率档位。
- `lyrics-providers`: 本地与在线歌词来源优先级、缓存、失败降级与显示规则。
- `settings-session`: 设置面板、持久化设置项、界面偏好与会话恢复。

### Modified Capabilities

无。现有 6 份 spec 的行为契约不变。

## Impact

- 新增 5 个 spec capability 目录，不修改业务代码与测试。
- 调整 `CLAUDE.md`、`CONTRIBUTING.md`、`ARCHITECTURE.md`、`README.md` 的内容边界并去重。
- 更新 `CHANGELOG.md` 的发布记录规则。
- 更新 `openspec/config.yaml` 的 `rules` 与 `operations`。
- 不新增依赖，无数据库迁移，不改变用户可见行为。
