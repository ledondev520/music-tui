## MODIFIED Requirements

### Requirement: 仅收藏筛选

本地曲库 SHALL 提供「仅收藏」筛选：在曲目列表、下钻曲目列表与专辑/艺术家分组视图按 `F`（`library.only_favorites`）开启后只显示收藏歌单内的曲目及包含收藏曲目的分组，再次按下恢复全部曲目；开启时曲目列表与分组标题 SHALL 显示 `Favorites only` 标签并给出 `Favorites only: on/off` 瞬态状态。状态 SHALL 持久化到设置键 `favorites_only`（`1` 开 / 其余关），重启后恢复；收藏集合加载完成或收藏变更后 SHALL 自动重算当前筛选；筛选可见时 `Esc` SHALL 先清除该筛选并回到完整曲库。本地库该筛选 SHALL NOT 影响歌单曲目层级与各浮层。

#### Scenario: 切换仅收藏筛选

- **WHEN** 收藏歌单包含曲目 t1，曲库有 t1、t2，用户在本地曲目列表按 `F`
- **THEN** 曲目列表只显示 t1，标题出现 `Favorites only` 标签，状态显示 `Favorites only: on`，设置 `favorites_only` 为 `1`
- **WHEN** 再次按 `F`
- **THEN** 恢复显示 t1、t2，状态显示 `Favorites only: off`，设置 `favorites_only` 为 `0`

#### Scenario: 分组、下钻与清除

- **WHEN** 收藏仅含专辑 A 的曲目，用户在专辑视图按 `F`
- **THEN** 只列出包含收藏曲目的专辑分组
- **WHEN** 用户在开启该筛选时按 `Esc`
- **THEN** 筛选关闭且曲库恢复完整列表

## ADDED Requirements

### Requirement: 歌单曲目仅收藏筛选

歌单曲目层级 SHALL 提供独立的会话内仅收藏筛选：按 `F`（`library.only_favorites`）开启后只显示当前歌单中已在收藏歌单内的曲目，标题显示 `Favorites only` 标签并给出 `Favorites only: on/off` 瞬态状态，再次按 `F` 恢复完整歌单。该筛选 SHALL NOT 读写 `favorites_only` 设置或影响本地曲库视图，SHALL 与歌单搜索组合生效；收藏集合加载或收藏变更后 SHALL 重算筛选，筛选可见时 `Esc` SHALL 先清除筛选（查询与仅收藏一并清除），离开歌单曲目层级或打开另一歌单 SHALL 清除该筛选。

#### Scenario: 歌单曲目仅收藏筛选

- **WHEN** 歌单含 t1、t2 且收藏歌单仅含 t1，用户在歌单曲目层级按 `F`
- **THEN** 歌单只显示 t1，标题显示 `Favorites only` 标签，状态显示 `Favorites only: on`，`favorites_only` 设置不变
- **WHEN** 用户在该状态下按 `Esc`
- **THEN** 仅收藏筛选关闭、恢复显示 t1 与 t2，并停留在歌单曲目层级

#### Scenario: 歌单仅收藏与搜索组合

- **WHEN** 用户在歌单曲目层级开启仅收藏筛选后按 `/` 输入查询
- **THEN** 列表只显示同时匹配查询且已收藏的歌单曲目
- **WHEN** 取消收藏当前列表中某首曲目
- **THEN** 该曲目从仅收藏筛选结果中移除

#### Scenario: 离开或切换歌单清除

- **WHEN** 用户在歌单仅收藏筛选生效时返回歌单列表或打开另一歌单
- **THEN** 该筛选被清除，歌单恢复显示完整曲目
