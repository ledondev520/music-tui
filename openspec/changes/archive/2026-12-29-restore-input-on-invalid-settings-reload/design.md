## Context

`settingsReloadLibrary` 先 `a.settingsEditing=false` 与 Blur，再在 `a.settingsActive == settingsFieldChipOpts` 时保存 p2chip 选项，然后校验目录。校验失败直接返回，浏览态渲染读取输入框值会显示非法路径。

## Decisions

- 在失败分支设置 `a.musicDirInput.SetValue(a.musicDir)` 与 `a.settingsInput.SetValue(a.chip8Options)` 后再返回。顺序放在 `saveChipOptions` 之后，因此已保存的 p2chip 值会保留在输入框中，而目录回到生效值。

## Risks / Trade-offs

- 无。
