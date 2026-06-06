---
description: Day5 验收流水线 — 构建/静态检查/测试/覆盖率 + scenario→test 映射，产出报告
argument-hint: [无]
allowed-tools: Task, Bash(go:*), Bash(gofmt:*), Bash(openspec:*), Read, Write
---

执行完整验收流水线，并产出 `docs/verification-report.md`。交给 **verifier** 子代理完成：

1. **构建**：`go build ./...`
2. **静态检查**：`gofmt -l .`（应为空）、`go vet ./...`、`golangci-lint run`（若装）。
3. **测试 + 覆盖率**：
   - `go test ./... -count=1 -coverprofile=coverage.out`
   - `go tool cover -func=coverage.out | tail -1` 取总覆盖率，断言 **>= 80%**。
4. **Scenario → Test 映射**：遍历 `openspec/changes/nmc-log-inspector/specs/**/spec.md` 的每个
   Scenario，在测试中找到对应用例（按 `t.Run` 名匹配），列出「已覆盖 / 缺失」。
5. **OpenSpec 完整性**：`openspec validate nmc-log-inspector` 与 `openspec status`。
6. 把以上结果汇总写入 `docs/verification-report.md`：通过率、覆盖率、缺口清单、构建/检查输出摘要。

任何门禁失败都要明确标红，不许粉饰。完成后给我一句话结论（是否达标）。
