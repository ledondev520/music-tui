## ADDED Requirements

### Requirement: 同目录封面文件兜底

音频文件不含内嵌封面时，扫描 SHALL 尝试把音频文件所在目录中的封面图片作为曲目封面：候选文件名（大小写不敏感）按优先级 cover.jpg、cover.jpeg、cover.png、folder.jpg、folder.jpeg、folder.png、front.jpg、front.jpeg、front.png 选取第一个存在的文件。内嵌封面存在时 SHALL 优先使用内嵌封面而不读取目录图片；只检查音频所在目录，不向上级目录查找。找到的封面 SHALL 走与内嵌封面相同的缓存写入流程。

#### Scenario: 无内嵌封面时使用目录封面

- **WHEN** 目录中存在 `folder.jpg` 且同目录音频文件没有内嵌封面
- **THEN** 该曲目的缓存封面路径被设置且缓存文件内容等于 `folder.jpg`

#### Scenario: 内嵌封面优先

- **WHEN** 音频文件含内嵌封面且同目录存在 `cover.jpg`
- **THEN** 缓存封面内容为内嵌封面而不是 `cover.jpg`

#### Scenario: 文件名大小写不敏感与优先级

- **WHEN** 目录同时存在 `Cover.PNG` 与 `folder.jpg` 且音频文件没有内嵌封面
- **THEN** 选用优先级更高的 `Cover.PNG`

#### Scenario: 没有封面

- **WHEN** 音频文件没有内嵌封面且同目录不存在候选封面文件
- **THEN** 曲目缓存封面路径为空且不产生解析错误
