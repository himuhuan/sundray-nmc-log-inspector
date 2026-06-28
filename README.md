# nmc-log-inspector

我是以校招新员工 AI Coding 入职培训里的 **SD-07 日志分析工具** 作为课题，完成了这个 `nmc-log-inspector`。它的目标很明确：把 NMC 网管平台的访问日志解析出来，按时间、状态码、方法、路径过滤，再输出可读或可被脚本消费的统计报告。

> [!NOTE] 与实际生产环境的差异
> 
> 本项目是基于便于 AI Coding 使用了常见的 Apache Common Log Format格式设计和实现的。
> 在信锐的实际生产环境中，使用了 libwns 的日志实现。

这个项目已经按培训要求走完了一轮 SDD 流程：先写 OpenSpec 的 proposal、specs、design、tasks，再按 task 实现代码和测试，最后做验证与演示。当前验收结果是 OpenSpec 校验通过，`go build`、`go vet`、`go test ./...` 通过，总语句覆盖率 `81.2%`。

## 我为什么做这个项目

运维排查 NMC 日志时，常见做法是临时拼 `grep`、`awk`、`sort`、`uniq`。这种方式短期能用，但复用性差，面对多个文件、gzip 日志、畸形行、时间过滤和错误率统计时很容易出错。

所以我把目标定成一个单二进制 CLI 工具：

- 能读取普通文件、glob、gzip 和 stdin。
- 能流式处理大文件，不把日志一次性读进内存。
- 能容忍畸形行，默认计数并跳过，`--strict` 模式下再失败退出。
- 能按时间、状态码、方法、路径组合过滤。
- 能输出状态码分类、错误率、Top-N 路径/IP、字节统计和时间分布。
- 能输出 `text` 和 `json` 两种报告，方便人看和脚本处理。

## 使用的 Agent

1. 配合 Openspec 进行需求分析和设计。
2. Claude (claude-opus-4-8) 进行需求讨论和设计方案
3. Codex (gpt-5.5) 进行实现和审查

## 技术选型和理由

我选择 **Go 1.25+** 作为主要语言，原因是它很适合写这种工程化命令行工具。Go 的标准库里已经有 `bufio`、`compress/gzip`、`time`、`regexp`、`context` 等能力，可以覆盖日志读取、gzip 解压、时间解析、正则过滤和取消传播，不需要引入很多额外依赖。

CLI 框架我用了 **cobra**。这个项目的参数比较多，比如 `--from`、`--until`、`--status`、`--method`、`--path`、`--path-regex`、`--format`、`--top`、`--strict`、`--show-malformed`、`--concurrency`。用 cobra 可以把命令形态、参数校验和帮助信息组织得更清楚。

并发模型上，我没有对单个文件做并发切分，因为日志是按行解析的，单文件串行流式处理更容易保证行号、顺序和错误定位。多文件场景下，我用 worker pool 并行读取和解析，每个文件单独统计，最后把结果归并。这样既能利用多核，也能保证最终统计结果稳定。

## 我按 SDD 做了什么

我先在 `openspec/changes/nmc-log-inspector/` 下写了需求和设计：

- `proposal.md`：说明为什么做这个工具、目标范围和验收标准。
- `specs/*/spec.md`：把能力拆成 `log-source`、`log-parsing`、`log-filtering`、`log-stats`、`log-reporting`、`cli`。
- `design.md`：说明模块边界、数据流、错误处理、并发模型和技术取舍。
- `tasks.md`：把实现拆成可追踪的小任务，并按任务推进。

实现时我按目录拆包：

- `cmd/nli/`：cobra CLI 入口和端到端流程。
- `internal/source/`：文件、stdin、glob、gzip 的流式读取。
- `internal/parser/`：Apache CLF 行解析成结构化 `Entry`。
- `internal/filter/`：时间、状态码、方法、路径过滤，多个条件按 AND 组合。
- `internal/stats/`：状态码分类、错误率、Top-N、字节和时间桶统计。
- `internal/report/`：`text` 和 `json` 报告渲染。
- `testdata/`：正常日志、畸形日志、gzip、多文件样本。
- `docs/ai-collab/`：记录 AI 协作过程、验证结果、踩坑和决策。

## 运行方式

构建所有包：

```powershell
go build ./...
go build -o .\bin\nli.exe .\cmd\nli
```

直接用 Go 运行：

```powershell
# 单文件文本报告
go run ./cmd/nli testdata/access.log

# 多文件 glob 输出 JSON
go run ./cmd/nli --format json "testdata/multi/access-*.log"

# 只看 5xx 的 API 请求
go run ./cmd/nli --status 5xx --path /api testdata/access.log

# 打印畸形行诊断，但不中断运行
go run ./cmd/nli --show-malformed testdata/malformed.log

# strict 模式下遇到畸形行失败退出
go run ./cmd/nli --strict testdata/malformed.log
```

## 验证结果

我准备了一个适合截图留档的验收脚本：

```powershell
.\scripts\acceptance.ps1
```

当前本机验收结果：

- `openspec validate nmc-log-inspector`：通过
- `gofmt`：通过
- `goimports`：未安装，按可选项跳过
- `go build ./...`：通过
- `go vet ./...`：通过
- `golangci-lint`：未安装，按可选项跳过
- `go test ./...`：通过
- 总语句覆盖率：`81.2%`
- 演示脚本：通过

演示脚本入口：

```powershell
.\scripts\demo.ps1
```

参见 ![截图](./docs/Screenshot%202026-06-28%20221558.png)

## 我的收获

这次我最大的收获不是把日志解析出来，而是完整走了一遍“文档先行、代码随后”的流程。先写 spec 会逼着我提前想清楚边界条件，比如 `%b` 为 `-` 怎么算、时间过滤是不是闭区间、状态码 `5xx` 和精确码如何组合、畸形行默认是否中断。

AI Coding 对我帮助最大的是拆任务、补测试和做对照检查，但我也发现不能直接相信生成结果。像并发归并、错误包装、Windows 下脚本行为、覆盖率口径这些地方，都需要自己跑验证、读代码、改设计。最后这个项目能达到培训要求，靠的是 SDD 文档、自动化测试、验收脚本和 AI 协作记录一起闭环，而不是只把功能写出来。
