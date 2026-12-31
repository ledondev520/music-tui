## ADDED Requirements

### Requirement: 设置项命令行读写

命令行 SHALL 支持 `--get-setting <键>` 读取单个设置并以单独一行打印其值（不存在时打印空行并以 0 退出）；SHALL 支持可重复的 `--set-setting <键>=<值>`，在首个等号处切分键与值（值可为空或包含等号），按出现顺序把全部键值写入设置（同键后者覆盖前者）并打印 `Set <N> settings`（N 为去重后的键数）。空键、缺少等号的参数、两模式同时使用或与其他一次性模式同时使用 SHALL 以退出码 2 退出并输出可读错误。

#### Scenario: 写入并读取设置

- **WHEN** 用户运行 `--set-setting volume=0.8` 后再运行 `--get-setting volume`
- **THEN** 第二条命令输出 `0.8` 并以 0 退出

#### Scenario: 读取不存在的键

- **WHEN** 用户读取数据库中不存在的键
- **THEN** 命令输出空行并以 0 退出

#### Scenario: 重复键后者覆盖且值包含等号

- **WHEN** 用户运行 `--set-setting a=1 --set-setting a=2 --set-setting b=x=y`
- **THEN** 设置 a 的值为 `2`、b 的值为 `x=y` 并输出 `Set 2 settings`

#### Scenario: 参数错误

- **WHEN** 用户传入 `--set-setting noequals`、`--set-setting =v`、`--get-setting ""` 或与其他一次性模式组合
- **THEN** 命令以 2 退出并输出可读错误
