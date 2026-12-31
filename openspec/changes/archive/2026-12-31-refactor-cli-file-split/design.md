## Context

单包 `main` 内文件拆分不影响编译产物与测试（测试在 package main 中按标识符引用，无需改测试）。唯一需要注意的是 import 集合与包级 var/type 归属。

## Decisions

- 用脚本按顶层声明块（含前导注释）移动；每个新文件只带自己用到的 import（由包标识符扫描 `xyz.` 计算）。
- `main.go` 保留包注释、`version`、`buildInfoVersion`、`resolveVersion`、`main`、`loadSession`。
- 校验：`go build ./...`、`go vet ./...`、全套测试与 race、`gofmt`、`golangci-lint`、`openspec validate --all --strict`。由于是纯移动，不新增/修改测试。
