# Design

`generate: go generate ./...`；`verify: generate 后 git diff --exit-code`。CONTRIBUTING 的提交前门禁加上 `make verify` 或说明。不引入新依赖。
