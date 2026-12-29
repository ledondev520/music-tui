## Summary

<!-- 说明改了什么、为什么改；行为变更请关联 OpenSpec change -->

## Verification

<!-- 粘贴实际运行的命令与输出摘要 -->

```text
go build ./... / go vet ./... / go test ./...
openspec validate <change> --strict
```

## Checklist

- [ ] 行为变更已有 OpenSpec change 并完成 `openspec validate --strict`
- [ ] 文档已同步（README / ARCHITECTURE / CONTRIBUTING / CHANGELOG）
- [ ] 所有检查通过
