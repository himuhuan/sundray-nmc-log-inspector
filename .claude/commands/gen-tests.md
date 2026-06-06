---
description: 从某能力的 spec scenarios 生成 Go 表驱动测试
argument-hint: <capability，如 log-parsing> [目标包路径]
allowed-tools: Read, Write, Edit, Bash(go:*)
---

为能力 `$1` 生成/补全 Go 表驱动测试。

步骤：

1. 读 `openspec/changes/nmc-log-inspector/specs/$1/spec.md`，列出全部 Scenario。
2. 读对应实现包（参数 $2 指定，未给则按 @AGENTS.md 目录约定推断，如 `internal/parser`）。
3. 为**每个 Scenario** 生成一条表驱动用例：
   - 用 `tests := []struct{ name string; ... }{...}` + `for _, tt := range tests { t.Run(tt.name, ...) }`。
   - 用例 `name` 直接引用 Scenario 名，便于追溯 spec。
   - 覆盖正常 + 异常 + 边界；错误用例断言 error 类型/包装。
4. 运行 `go test ./$2/... -run . -count=1` 确认可编译可运行（红/绿都先报给我）。

只写测试，不改实现。若发现 spec 与实现签名不符，先指出再问我。
