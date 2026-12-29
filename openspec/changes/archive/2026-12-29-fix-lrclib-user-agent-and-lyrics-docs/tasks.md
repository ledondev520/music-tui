# Tasks

## 1. 实现

- [x] 1.1 `lrcLibUserAgent` 修正为 `music-tui (https://github.com/lonsty/music-tui)`
- [x] 1.2 `lrcLibBaseURL` 改为包级 var，补 `Fetch` 精确/搜索/404/超时测试并校验 User-Agent
- [x] 1.3 README 新增「歌词 / Lyrics」小节

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./... / go test -race`（排除 audio）
- [x] 2.2 `openspec validate fix-lrclib-user-agent-and-lyrics-docs --strict`
