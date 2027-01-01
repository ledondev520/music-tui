# 设计

- `cli_common.go`：`sortDescending(desc bool) func(int) bool` 或辅助 `sortCmp(func(a,b) int)` 过于分散；更简单：统一在排序完成后用 `slices.Reverse` 反转切片——所有排序都是稳定排序，反转后等价于反向比较但平局顺序也反转。为保证平局保持原顺序，采用每处比较器 `less := cmp < 0; if desc { less = cmp > 0 }` 不可行（要改 36 处）。
- 采用集中包装：`sortTracksByField(tracks, sortBy, desc)` 调用 `library.SortTracks` 后在 `desc` 时反转；分组列表 `reverseXxx(groups)`；`sort.SliceStable` 的调用点改为 `sortSliceByField` 辅助。CLI 逐函数传 `cli.sortDesc` 还是太多改动？改为在 `cliArgs` 里把 `sortBy` 语义包装：当 `--sort-desc` 时给字段加前缀？不优雅。
- 最终：所有模式统一在排序后调用 `reverseBucket(desc)` 反转最终切片/数组，且对需要稳定平局的分组排序使用「先排序再反转」语义并在 spec 写明；`runHistory`/`runTopPlayed` 的 `--sort-by-field` 同理。
- `cli_args.go`：`sortDesc := fs.Bool("sort-desc", false, "reverse the order of --sort-by sorted output")`；校验 `sortDescSet && !sortBySet` → exit 2；加入 `completionValueFlags` 无需（布尔旗标自动补全）；帮助行、README `--sort-by` 行说明。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 通用选项表。
- 变更记录：`CHANGELOG.md`。
