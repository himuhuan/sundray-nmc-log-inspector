---
description: 按 Conventional Commits 规范，从已暂存改动生成提交（引用 task 号）
argument-hint: [task 号，如 2.1]
allowed-tools: Bash(git:*), Bash(gofmt:*), Bash(go:*), Read
---

为当前**已暂存**改动生成并执行一次规范提交。

步骤：

1. `git status --short` 与 `git diff --staged` 查看已暂存内容；若暂存区为空，提示我先 `git add`。
2. 提交前质量门禁（有 Go 改动时）：`gofmt -l .`（应为空）、`go vet ./...`、`go build ./...`。任一失败先停下报告。
3. 生成 commit message：
   - 类型：feat / fix / test / docs / refactor / chore。
   - 作用域：受影响的包（parser / filter / stats / report / source / cli）。
   - 标题 ≤ 50 字符，正文说明「做了什么 + 为什么」。
   - 若提供了 task 号 `$1`，标题结尾加 `(Task $1)`。
4. 把拟定的 message 先展示给我确认，确认后执行 `git commit`。

示例：`feat(parser): 实现 CLF 行解析与畸形行处理 (Task 2.1)`
