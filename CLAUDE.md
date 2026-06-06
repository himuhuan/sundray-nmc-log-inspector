# nmc-log-inspector

所有项目约定、SDD 铁律、Go 规范、提交规范、目录结构与工作流，**以 @AGENTS.md 为准**。

补充（Claude Code 专属）：

- OpenSpec 工作流命令在 `.claude/commands/opsx/`（`/opsx:propose`、`/opsx:apply`、
  `/opsx:explore`、`/opsx:archive`）与 `.claude/skills/openspec-*`。
- 本项目自定义命令：`/spec-new`、`/spec-review`、`/gen-tests`、`/commit`、`/verify`。
- 自定义子代理：`spec-reviewer`、`go-reviewer`、`verifier`（`.claude/agents/`）。
- 保存 `.go` 文件后会自动 `gofmt`+`go vet`（`.claude/settings.json` 的 hook）。

开工前先读 `@AGENTS.md` 和 `openspec/changes/nmc-log-inspector/` 下的当前阶段产物。
