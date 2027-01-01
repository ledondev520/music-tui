# Design: import-m3u-playlist-name

- 新增纯函数 `library.ExpandImportName(template, fileBase string) string`：`strings.ReplaceAll(template, "{name}", fileBase)` 后 `strings.TrimSpace`；空结果返回 `fileBase`。不引入模板引擎，保持可预期。
- `runImportAllPlaylists` 增加 `nameTemplate string` 参数：对每个 `.m3u` 文件，`base := library.M3UImportName(path)`，`name := library.ExpandImportName(nameTemplate, base)`（模板为空时即为 `base`），然后走既有导入/预览流程。
- `cli_args.go`：放宽 `--import-name` 的依赖检查为「必须与 `--import-playlist` 或 `--import-all-playlists` 同用」，并对 `--import-name` 空白报错；`importName` 字段已存在，只需在 `main.go` 调用处传入 `cli.importName`。
- `--dry-run` 仍只打印 `Would import N playlists (M tracks)`，不改变既有试运行规格。
- 备选方案：支持 `%s` 风格格式串——需要处理转义与格式错误，`{name}` 占位简单无歧义。
