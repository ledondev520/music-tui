# Tasks

## 1. CLI 参数解析

- [x] 1.1 在 `cmd/music-tui/main.go` 加入 `version` 变量、`-version/--version/-v`、`-h/--help` 与 `flag.NewFlagSet` 解析；未知选项报错退出非 0；位置参数保留为音乐目录
- [x] 1.2 新增 `cmd/music-tui/main_test.go`：覆盖版本输出（注入与 `dev`）、帮助输出、未知选项、位置参数
- [x] 1.3 `build.sh` 与 `.github/workflows/release.yml` 注入 `main.version`
- [x] 1.4 在 `README.md` 安装/开发段补充 `--version` 与 `--help` 用法

## 2. 验证

- [x] 2.1 运行 `go test ./cmd/music-tui/...` 与完整 `gofmt / vet / test`
- [x] 2.2 二进制冒烟：`--version`、`--help`、未知参数退出码
- [x] 2.3 运行 `openspec validate add-cli-version-flag --strict`

## Workflow follow-up

- 归档 `add-cli-version-flag` 并 squash 合并到 `origin/master`。
