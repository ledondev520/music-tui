## Design

- `settings, _ := st.GetSettings(...)`（错误忽略，等价于原逐键忽略）。
- 保留 `atoi`/`atof` 解析辅助；`get` 改为查 map。
