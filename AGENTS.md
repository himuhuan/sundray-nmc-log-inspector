# nmc-log-inspector 

## 项目一句话

解析 NMC 网管平台的 Apache 访问日志，按时间 / 状态码 / 方法 / 路径过滤，做聚合统计与摘要报告。
Go 实现，流式处理大文件，单二进制交付。

## SDD

1. **没有对应的 spec / task 就不写业务代码。** 文档先行，代码随后。
2. 改动前先复述：「这对应哪条 Requirement / 哪个 Scenario / 哪个 Task」。
3. 实现阶段严格按 `tasks.md` 逐条推进，**一个 task 一个 commit**。
4. 生成代码后**先解释关键逻辑**，再等 review；不要一次性灌一大坨未解释的代码。

## 日志格式（Apache Common Log Format）

```
pattern: %h %l %u %t "%r" %>s %b
sample : 127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024
```

字段：远程主机(IP) / ident / 认证用户 / 时间 `[02/Jan/2006:15:04:05 -0700]` /
请求行 `"METHOD PATH PROTO"` / 状态码(3 位) / 响应字节数(数字或 `-`)。

## 技术栈与目录

- Go 1.25+，标准库优先；CLI 用 **cobra**。
- 目录约定（实现阶段创建）：

```
cmd/nli/            CLI 入口 (cobra)
internal/source/    文件/stdin/glob/gzip 流式读取；单文件串行、多文件并行
internal/parser/    CLF 行 -> Entry，畸形行处理
internal/filter/    time / status / method / path 谓词 (AND 组合)
internal/stats/     聚合 (按状态类计数、错误率、Top-N 路径/IP、字节、时间分布)
internal/report/    text / json 渲染
testdata/           Apache 日志样本 (正常 + 畸形)
openspec/           SDD 文档 (proposal / specs / design / tasks)
docs/ai-collab/     AI 协作存证 (prompts / 踩坑 / 决策)
```

## 解析与并发模型（关键约束）

- 大文件**流式**处理，内存恒定（`bufio.Scanner`，注意调大 buffer 上限）。
- **单文件：串行流式解析**，保证顺序与正确性。
- **多文件：并行解析**（goroutine worker pool，每文件一个 worker），结果归并。
- 可取消的长操作通过 `context.Context` 传播取消信号。
- 库代码**不 panic**；错误用 `%w` 包装并向上返回。

## Go 工程规范

- 提交前必过：`gofmt` / `goimports` / `go vet` / `golangci-lint`（若装）/ `go test ./...`。
- 测试一律**表驱动**；每个 spec Scenario 至少一条对应用例；覆盖率目标 **>= 80%**。
- 命名清晰、包职责单一；导出符号写 doc comment。

## Commit 规范（Conventional Commits + task 号）

```
feat(parser): 实现 CLF 行解析与畸形行处理 (Task 2.1)
fix(filter): 修正 --until 边界为闭区间 (Task 3.2)
test(stats): 补 Top-N 路径并列计数用例 (Task 4.3)
docs(specs): 完善异常场景覆盖
chore: ...
```

## SDD 工作流（OpenSpec，schema=spec-driven）

阶段与产物（均在 `openspec/changes/nmc-log-inspector/`）：

| 阶段 | 产物 | 命令 |
|---|---|---|
| Proposal | `proposal.md` | `/opsx:propose` 或 `openspec instructions proposal --change <c>` |
| Specs | `specs/<cap>/spec.md` | scenario 必须 `#### ` 四个井号 + WHEN/THEN |
| Design | `design.md` | 技术选型说明必填 |
| Tasks | `tasks.md` | `- [ ] X.Y` 复选框格式，apply 阶段据此追踪 |
| Apply | 源码 + git | `/opsx:apply` 逐条实现 |

校验：`openspec validate nmc-log-inspector`。

## 本项目自定义命令 / 子代理

- `/spec-new`、`/spec-review`、`/gen-tests`、`/commit`、`/verify`（见 `.claude/commands/`）
- subagents：`spec-reviewer`、`go-reviewer`、`verifier`（见 `.claude/agents/`）
- hook：保存 `*.go` 后自动 `gofmt -w` + `go vet`（见 `.claude/settings.json`）
- Codex 作为「第二评审 / 卡壳救援」，对核心解析器出对照实现。

## AI 协作存证

关键 prompt、AI 踩坑记录、技术决策都写入 `docs/ai-collab/`（演示与评分用）。
