## ADDED Requirements

### Requirement: 补全脚本提供枚举旗标的取值候选

`--completion` 输出的补全脚本 SHALL 为枚举型旗标提供静态取值候选：`--completion`（bash / zsh / fish）、`--sort-by`（title / album / artist_album / year / duration / format / added 等排序字段）与 `--sort-by-field`（title / artist / album / format / year / duration）。bash 在当前词以上述旗标结尾时用 `compgen -W` 列出候选；zsh 用 `compadd --` 列出候选；fish 为该旗标输出 `-r -a '<候选列表>'` 补全行。候选顺序 SHALL 固定且去重。

#### Scenario: 三种 shell 的取值候选

- **WHEN** 用户运行 `music-tui --completion bash`
- **THEN** 脚本包含针对 `--completion` 的 `compgen -W "bash fish zsh"` 分支
- **WHEN** 用户运行 `music-tui --completion zsh`
- **THEN** 脚本包含 `--completion)` 分支并以 `compadd -- bash fish zsh` 提供候选
- **WHEN** 用户运行 `music-tui --completion fish`
- **THEN** 脚本包含 `complete -c music-tui -l completion -r -a 'bash fish zsh'`
