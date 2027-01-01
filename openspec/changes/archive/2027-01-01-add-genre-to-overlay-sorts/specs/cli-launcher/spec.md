## MODIFIED Requirements

### Requirement: 历史与统计命令行排序

命令行 SHALL 支持 `--sort-by-field <字段>`，仅配合 `--history`、`--history-json`、`--top-played` 或 `--top-played-json` 使用；字段取值 SHALL 为 `title`、`artist`、`album`、`format`、`year`、`duration`、`genre`。提供该选项时，输出顺序 SHALL 按对应字段与 TUI 浮层相同的比较规则稳定排序（字段相同保持默认顺序：最近播放最新在前、最常播放次数降序；`genre` 按曲风名大小写不敏感升序且缺失曲风排最后），`--export-out` 导出的 M3U SHALL 使用相同排序后的顺序；JSON 变体 SHALL 按相同顺序输出。未提供时输出与现状完全一致。字段非法、未搭配上述四种模式之一或与其他一次性模式同用时 SHALL 以退出码 2 退出并输出可读错误；SHALL NOT 修改持久化数据。

#### Scenario: 按标题排序历史

- **WHEN** 最近播放历史含标题 "Beta"（较新）与 "Alpha"（较旧）的曲目，用户运行 `music-tui --history --sort-by-field title`
- **THEN** 输出中 "Alpha" 排在 "Beta" 之前，汇总行为 `<N> history entries` 并退出 0
- **WHEN** 用户运行 `--history-json --sort-by-field title`
- **THEN** JSON 数组同样以 "Alpha" 在首位

#### Scenario: 最常播放按艺术家排序且字段相同保持原顺序

- **WHEN** 最常播放统计中两首同艺术家曲目按播放次数 A 高于 B，用户运行 `--top-played --sort-by-field artist`
- **THEN** 同艺术家内 A 仍排在 B 前

#### Scenario: 按曲风排序历史与最常播放

- **WHEN** 最近播放历史含曲风为 Jazz、Rock 与缺失的曲目，用户运行 `music-tui --history --sort-by-field genre`
- **THEN** 输出按曲风名升序排列且缺失曲风的曲目排在最后，曲风相同保持默认顺序
- **WHEN** 用户运行 `music-tui --top-played-json --sort-by-field genre`
- **THEN** JSON 数组使用相同的曲风升序与缺失最后规则

#### Scenario: 非法字段与模式约束

- **WHEN** 用户传入 `--sort-by-field nope`、或 `--sort-by-field title` 未搭配历史/统计模式、或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误

### Requirement: 补全脚本提供枚举旗标的取值候选

`--completion` 输出的补全脚本 SHALL 为枚举型旗标提供静态取值候选：`--completion`（bash / zsh / fish）、`--sort-by`（added / album / artist_album / duration / format / genre / id / key / name / offset / path / title / tracks / value / year）与 `--sort-by-field`（album / artist / duration / format / genre / title / year）。bash 在当前词以上述旗标结尾时用 `compgen -W` 列出候选；zsh 用 `compadd --` 列出候选；fish 为该旗标输出 `-r -a '<候选列表>'` 补全行。候选顺序 SHALL 固定且去重。

#### Scenario: 三种 shell 的取值候选

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 脚本包含针对 `--completion` 的 `compgen -W "bash fish zsh"` 分支
- **WHEN** 用户运行 `music-tui --completion zsh`
- **THEN** 脚本包含 `--completion)` 分支并以 `compadd -- bash fish zsh` 提供候选
- **WHEN** 用户运行 `music-tui --completion fish`
- **THEN** 脚本包含 `complete -c music-tui -l completion -r -a 'bash fish zsh'`

#### Scenario: 排序字段候选包含曲风

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** `--sort-by-field` 的 `compgen -W` 候选包含 `genre` 且按字母序排列，`--sort-by` 候选同样包含 `genre`
