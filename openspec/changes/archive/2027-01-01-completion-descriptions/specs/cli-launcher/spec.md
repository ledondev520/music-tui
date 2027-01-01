## ADDED Requirements

### Requirement: 补全脚本携带旗标说明

`--completion` 输出的补全脚本 SHALL 携带每个旗标的说明文字（取自旗标定义的使用说明，连续空白折叠为单个空格）：zsh 输出 `'--名称:说明'` 形式并转义引号与冒号；fish 输出 `complete -c music-tui -l 名称 -d '说明'` 并转义单引号与反斜杠；bash 保持仅输出 `--名称` 词表。输出顺序 SHALL 按旗标名称升序且对三种 shell 保持稳定。

#### Scenario: zsh 与 fish 含说明

- **WHEN** 用户运行 `music-tui --completion zsh`
- **THEN** 输出包含 `'--stats:print library statistics and exit'`
- **WHEN** 用户运行 `music-tui --completion fish`
- **THEN** 输出包含 `complete -c music-tui -l stats -d 'print library statistics and exit'`

#### Scenario: bash 保持词表

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 输出包含 `--stats` 且不包含 `--stats:`
