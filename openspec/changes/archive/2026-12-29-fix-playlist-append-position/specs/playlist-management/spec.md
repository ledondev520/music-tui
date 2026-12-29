## ADDED Requirements

### Requirement: 追加位置唯一性

向歌单添加新曲目 SHALL 追加到当前歌单末尾；歌单中存在因移除而产生的位置空洞时，追加 SHALL NOT 复用已有位置或导致歌单顺序不稳定。

#### Scenario: 移除首项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 A 后追加 D
- **THEN** 歌单顺序为 B、C、D
- **AND** 三项的 position 互不相同

#### Scenario: 移除中间项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 B 后追加 D
- **THEN** 歌单顺序为 A、C、D
- **AND** 重进歌单后顺序保持
