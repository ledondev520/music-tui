# Proposal

## Why

`cmd/playtest` 是早期验证 beep 播放 MP3 的临时命令，未被 README、Makefile、build.sh 或 CI 引用，仅支持 MP3（不支持 API 现支持的 FLAC/WAV/OGG）。参考成熟项目的最小可维护性实践（删除无入口、无引用的探索性命令），移除该命令减少维护面。

## What Changes

- 删除 `cmd/playtest/main.go` 与目录。
- `.gitignore` 中的 `/playtest`（此前已随二进制规则改为仅根匹配）保留或删除？保留无害；本次删除该行，因为不再存在此构建目标。
- 不改变任何其它行为。

## Capabilities

无。

## Impact

- 删除 `cmd/playtest/`；无代码行为变化，无外部依赖。
