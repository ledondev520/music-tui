# Design

## Context

项目已有 6 份 spec 与 3 个归档变更。spec 只覆盖历史变更引入的行为，baseline 能力缺失。文档存在多处重复约束与过期记录，用户要求以最佳实践整理文档结构，并限制版本号只在第三位递增。详见 `proposal.md`。

## Goals / Non-Goals

**Goals:**

- 用 5 份新 capability spec 补齐当前已实现能力的 baseline，行为契约由 `openspec/specs/` 唯一承载。
- 每份文档只承担单一职责，消除跨文档重复。
- 在 `openspec/config.yaml` 固化流程规则与归档时同步 `CHANGELOG.md`。
- 版本号约束写入协作文档：默认只累加第三位；进入第二位必须用户明确要求。

**Non-Goals:**

- 不修改业务代码、测试、依赖或数据库结构。
- 不改变任何用户可见行为。
- 不补写发布历史版本号，不整理旧 commit。

## Decisions

### 1. ARCHITECTURE.md 保留，只记录结构事实

specs 回答“用户可见的行为契约”；`ARCHITECTURE.md` 回答“代码如何分层、状态归谁、并发/持久化不变量是什么”。行为可测，结构不变量主要为改码导航与约束。保留 `ARCHITECTURE.md`，但删除其中行为需求、逐文件说明与重复的验证块（指向 `CONTRIBUTING.md`）。开源项目类似做法：rust-analyzer 的 `ARCHITECTURE.md`、matklad 的架构文档提案、Diátaxis 文档分类。

### 2. 文档职责矩阵

| 文档 | 唯一职责 | 不写 |
|------|----------|------|
| `openspec/specs/` | 行为契约（SHALL/Scenario） | 结构、流程 |
| `ARCHITECTURE.md` | 分层、状态所有权、不变量、扩展检查清单 | 行为需求、验证命令、文件清单 |
| `CONTRIBUTING.md` | 环境、提交前门禁、提交与评审 | 不变量（引用 ARCHITECTURE） |
| `README.md` | 安装、使用、快捷键、数据位置 | 开发流程（引用 CONTRIBUTING） |
| `CHANGELOG.md` | 对外变更记录 | 内部重构细节（遵循 Keep a Changelog） |
| `CLAUDE.md` | agent 协作方式、OpenSpec 操作入口 | 其他文档已有的事实（只链接） |
| `openspec/changes/archive/*/design.md` | 单次变更的决策历史 | —— |

### 3. 去重规则

- 构建/测试/vet 门禁只在 `CONTRIBUTING.md` 维护；`CLAUDE.md`、`ARCHITECTURE.md`、`README.md` 只链接。
- 代码不变量（渲染不查 DB、`filteredIdxs`/`posByID`、`tea.Cmd` 不写 `App`、`tabID` 追加、i18n 双语、格式双表）只放在 `ARCHITECTURE.md`；`CLAUDE.md` 与 `CONTRIBUTING.md` 删除重复条目并引用。
- OpenSpec 流程规则（何时必须先建 change、archive 时同步 CHANGELOG）写入 `openspec/config.yaml`；`CLAUDE.md` 删除重复正文只保留入口说明与链接。

### 4. 版本号规则

语义化版本默认只在第三位（patch）累加；只有用户明确要求时才进入第二位（minor）。此规则写入 `CLAUDE.md` 的协作约定与 `openspec/config.yaml` 的 rules，避免发布流程自动升 minor。

### 5. 流程固化位置

`openspec/config.yaml` 增加：
- `rules.proposal`：必须声明非目标与影响的文档/代码范围。
- `rules.specs`：每需求一个行为、场景可验证；不写函数名/库选型。
- `rules.design`：记录决策与取舍，不重复 proposal/specs 内容。
- `rules.tasks`：按阶段分组，每阶段含验证命令。
- `operations.apply.guidance`：实现与文档同步，代码只改对应 capability。
- `operations.archive.guidance`：归档前更新 `CHANGELOG.md`（遵循 Keep a Changelog，版本只升第三位），运行 `openspec validate --strict`。

## Risks / Trade-offs

- baseline specs 写在变更 delta 中，归档后才进入 `openspec/specs/`；若变更长期不归档，主 specs 仍不完整。通过分阶段 tasks 尽快完成归档缓解。
- 去重后依赖引用链接，链接失效会失去信息；修改文档时需同 PR 更新被引用处。
- 结构不变量与行为 spec 的边界可能引起争议；按“能否写成外部可观察场景”判断归属。
