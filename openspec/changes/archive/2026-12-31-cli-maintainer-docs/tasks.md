# Tasks

## 1. 文档

- [x] 1.1 `ARCHITECTURE.md`：分层说明补充命令行一次性模式不进入 TUI 状态；扩展检查清单新增「新增 CLI 一次性模式」；持久化补充 CLI 经 `store.Store` 读写。
- [x] 1.2 `CONTRIBUTING.md`：加入新增/修改 CLI 旗标的检查项（帮助分组测试、README 命令行表、cli-launcher spec delta）。
- [x] 1.3 `README.md`：新增「命令行 / Command Line」小节与六组表格；「歌单与收藏」功能行收束为入口链接 + 常用示例。

## 2. 验证

- [x] 2.1 全套门禁（文档变更也跑 build/vet/test 确认生成块与测试未受影响）；CHANGELOG；归档；`openspec validate --all --strict`。
