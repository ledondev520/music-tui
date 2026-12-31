# 贡献指南

感谢参与 music-tui。本文只列环境、提交前门禁、提交与评审；行为契约见 `openspec/specs/`，结构边界与代码不变量见 `ARCHITECTURE.md`。

## 环境

- Go 1.24.2（`go.mod` 要求）。系统 Go 较旧时设置 `GOTOOLCHAIN=auto`，或直接使用 `make`（已注入）。
- CGO 必须启用：SQLite 驱动与音频后端依赖它。
- Linux 需要 ALSA 开发头文件：`sudo apt-get install -y libasound2-dev`。
- 8-bit 芯片模式需要可选的 `p2chip` 外部命令；开发其余功能无需安装。

## 提交前门禁

```bash
make fmt      # gofmt -l 必须无输出
make build
make vet
make test
make verify   # go generate + git diff，校验 README 键位表等内容是最新的
```

`make` 已注入 `CGO_ENABLED=1` 与 `GOTOOLCHAIN=auto`；等价的手动命令为：

```bash
CGO_ENABLED=1 go build ./...
CGO_ENABLED=1 go vet ./...
CGO_ENABLED=1 go test ./...
```

有进行中的 OpenSpec 变更时额外运行：

```bash
openspec validate <change> --strict
```

网络与音频相关改动额外运行：

```bash
go test -race $(go list ./... | grep -v internal/audio)
```

`internal/audio` 的 oto 初始化竞态是上游已知问题，`-race` 排除该包。真实播放测试需要设置 `MUSIC_TUI_TEST_MP3` 指向一个本地音频文件；未设置、文件不存在或没有可用音频设备时测试会跳过。

新增或修改一次性命令行选项时额外检查：

- 在 `openspec/changes/<name>/specs/cli-launcher/spec.md` 写明行为契约（参数组合、输出格式、退出码），归档后进入 `openspec/specs/cli-launcher/spec.md`。
- 帮助文本归入既有六个主题分组之一，并把新旗标加入 `cmd/music-tui` 的 `TestHelpIsGroupedAndComplete` 旗标清单。
- 同步 `README.md` 的「命令行 / Command Line」小节表格（摘要只需一句话，详细说明以 `--help` 为准）。
- `--xxx-json` 变体与对应文本模式共享查询函数与排序，测试覆盖空结果（`[]` / `{}`）与互斥退出码 2；破坏性操作提供 `--dry-run` 并测试数据未被修改。

渲染快照：`internal/tui/testdata/golden/` 默认以无色 Ascii 配置生成（应不含 SGR 转义）；`internal/tui/testdata/golden/profile/` 锁定 TrueColor / ANSI256 / ANSI 彩色帧。有意变更渲染输出时运行 `CGO_ENABLED=1 go test ./internal/tui -run Golden -update-golden` 并提交两组快照的 diff。

大型功能或网络功能额外要求：

- 网络请求使用录制 fixture，测试不依赖线上 API。
- 覆盖离线、超时、限流、鉴权失败、切歌取消等失败路径。
- 凭据不写入明文日志；优先系统密钥链或安全存储。
- 真实二进制 pty 冒烟，验证启动、导航、退出无 panic。
- 合入前做一次独立 review。

## 提交与评审

- 只向 feature 分支提交与推送；不直接推 `main` / `master`，不 force-push。
- 提交信息使用 `type: summary`（如 `fix:`, `perf:`, `docs:`），一行说清意图。
- 行为变更需要先有 OpenSpec change；纯修复可直接提交并补测试。
- 每个 PR 必须包含验证命令与输出摘要。
- 结构性重构与行为变更分开提交，便于回滚。
- 版本号默认只累加第三位；进入第二位必须由用户明确要求。
