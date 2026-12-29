## ADDED Requirements

### Requirement: 曲目移除清理关联设置

曲库同步 prune 消失曲目时，SHALL 同步清理仅以这些曲目 ID 为键的关联设置（包括按曲目保存的歌词偏移 `lyrics_offset.<Track.ID>`），不得残留指向已移除曲目的设置记录；仍在曲库中的曲目与其他全局设置 SHALL NOT 受影响。

#### Scenario: 删除曲目后清理偏移

- **WHEN** 曲库包含曲目 A 与 B，两者各有持久化歌词偏移，A 的文件被删除后执行同步
- **THEN** A 的偏移设置键被清理
- **AND** B 的偏移设置键保持原值
