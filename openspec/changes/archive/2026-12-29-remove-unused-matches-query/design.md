# Design

全仓 grep 确认除定义自身外无引用；删除后 `go build ./...` 与测试应不变。
