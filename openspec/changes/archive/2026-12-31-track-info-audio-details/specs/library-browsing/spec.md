## ADDED Requirements

### Requirement: 曲目信息展示音频属性

曲目信息浮层 SHALL 在格式行之后显示「音频 / Audio」行，内容由非零属性组合：采样率以 kHz 表示并省略多余小数、声道数 1 显示 Mono、2 显示 Stereo、其他显示 N ch、位深显示 N-bit，各项以 ` · ` 连接。三项属性均为 0 或缺失时 SHALL NOT 显示该行。

#### Scenario: 显示完整音频属性

- **WHEN** 用户查看采样率 44100 Hz、双声道、16-bit 曲目的信息浮层
- **THEN** 浮层显示 Audio 行且内容为 `44.1 kHz · Stereo · 16-bit`

#### Scenario: 非典型声道数

- **WHEN** 曲目声道数为 6
- **THEN** 音频行显示 `6 ch` 而非 Mono 或 Stereo

#### Scenario: 属性未知时省略音频行

- **WHEN** 曲目的采样率、声道数与位深均为 0
- **THEN** 信息浮层不显示 Audio 行
