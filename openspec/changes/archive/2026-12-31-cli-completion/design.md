# Design: 命令行生成 Shell 补全脚本

## 关键决策

- **在解析时收集旗标**：`parseArgsFull` 内已有 `fs`；新增 `--completion` 字符串旗标。生成函数 `completionScript(shell string, flags []string) (string, error)` 接收旗标名列表（含 `--` 前缀，经 `fs.VisitAll` 收集并排序）。
- **各 shell 模板**：
  - bash：`_music_tui_complete() { local cur="${COMP_WORDS[COMP_CWORD]}"; COMPREPLY=( $(compgen -W "<flags...>" -- "$cur") ); }` + `complete -F _music_tui_complete music-tui`（更稳健，优于 `complete -W` 但测试检查 `complete -F _music_tui_complete music-tui`）。
  - zsh：`#compdef music-tui` 头 + `_music_tui() { _arguments '*: :((<flags as (flag) items>))' }`（简化：用 `compdef _music_tui music-tui` + `_describe` 列表）。
  - fish：每行 `complete -c music-tui -l <long-name>`（去掉 `--` 前缀；短旗标用 `-s`）。
- **校验**：`--completion` 空字符串/缺失走已有 "requires a shell" 检查；未知 shell 输出 `music-tui: --completion supports bash, zsh or fish` 退出 2。
- **提前退出**：在 `main()` 打开数据库之前处理（与 `--version`/`--help` 类似），无需打开 store。

## 备选方案

- 静态脚本文件：容易与旗标清单漂移，放弃。
