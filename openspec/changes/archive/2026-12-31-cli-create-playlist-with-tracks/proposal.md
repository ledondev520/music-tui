# Proposal: 新建歌单命令行支持 --track 预置曲目

## Why

目前 `--create-playlist <名称>` 只能建空歌单，再配 `--playlist-add` 追加曲目；`--create-playlist` 与 `--track` 被参数校验拒绝。脚本场景经常需要「新建并预置曲目」（如从 M3U 导入拆分的中间步骤），且已有 `--playlist-add` 的 `--track` 解析与唯一命名规则可直接复用。

## What Changes

- `--create-playlist <名称>` 现在可配合可重复的 `--track <路径>`：先按 `--playlist-add` 相同规则解析并校验全部路径（任一未知/空路径报错退出 1，不创建歌单），再以唯一命名规则创建歌单并把匹配曲目按参数顺序写入（跳过重复路径产生的重复 ID，与 `--playlist-add` 去重一致）。
- 无 `--track` 时行为与摘要（`Created playlist <名称>`）不变。
- 带 `--track` 时摘要为 `Created playlist <实际歌单名> (N tracks)`（N 为写入的曲目数）。
- `favorites` 保留名拒绝（退出 1）与唯一后缀（` (2)` 等）语义不变；`--create-playlist` 空白、与其他模式互斥、与 `--playlist-add`/`--playlist-remove` 同时出现仍退出 2。
- 帮助与 README 更新 `--track` 描述；测试与 spec delta 更新。

## Impact

- `cmd/music-tui/main.go`（`runCreatePlaylist` 签名与实现、`--track` 校验条件、cliArgs）
- `cmd/music-tui/main_test.go` / 新增或追加测试
- `README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`
