# Design

在 Linux job 的 Check formatting 之后、Build 之前插入「Check generated keys」步骤：`go generate ./... && git diff --exit-code`。macOS 与 Ubuntu 矩阵都会跑；生成器是纯 Go，无需 ALSA。
