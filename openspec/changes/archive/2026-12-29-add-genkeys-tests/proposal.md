## Why

`cmd/genkeys`（README 键位表生成器）0% 覆盖，且逻辑无法在测试中验证：路径硬编码为 `../../README.md`、错误路径直接 `os.Exit`。生成器是 README 键位表的唯一写入者，一旦标记缺失或边界处理错误，CI 的 `go generate ./... && git diff --exit-code` 才会在最后暴露，且错误信息不易定位。

## What Changes

- 将 `cmd/genkeys/main.go` 的替换逻辑抽为纯函数 `replaceGeneratedBlock(src, table string) (string, error)`，边界情况（缺少 BEGIN/END、顺序颠倒、重复更新幂等）可测；`main` 仅负责读写与退出码。
- 支持通过参数指定 README 路径（默认 `../../README.md`），便于测试与本地复用。
- 新增 `cmd/genkeys/main_test.go` 覆盖：正常替换、幂等、缺失 BEGIN/END、END 在 BEGIN 之前、空表、保留块外内容。
- 不改变生成内容格式与 `//go:generate` 调用方式。

## Impact

- 能力：`keybinding-system` 契约不变；`skip_specs: true`。
- 文件：`cmd/genkeys/main.go`、新增 `cmd/genkeys/main_test.go`。
