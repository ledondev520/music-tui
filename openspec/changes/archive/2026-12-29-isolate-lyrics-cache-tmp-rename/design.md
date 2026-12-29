# Design

- `os.CreateTemp(dir, ".cache-*.tmp")` 在同一目录创建唯一临时文件，保证 rename 原子性（同文件系统）。
- 用 `f.Write` + `f.Close`，出错路径 `os.Remove(name)` 清理；成功则 `os.Chmod(0o644)` 保持可读权限（CreateTemp 默认 0600，需放宽为 0644 与旧缓存一致）。
- 测试用 `sync.WaitGroup` 并发调用 `save`，随后读取目标文件并 `json.Unmarshal` 断言有效。
