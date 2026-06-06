## Why

NMC 网管平台的 Apache 访问日志（Common Log Format）目前只能靠 `grep | awk | sort | uniq` 临时拼接来排查，难复用、易出错、面对动辄数 GB 的日志吃力。运维需要一个**可复用、可脚本化、对大文件内存恒定**的工具，快速回答「错误率多高、谁在高频访问、某时段发生了什么、哪些请求体积异常」。

## What Changes

- 新增单二进制 CLI **`nli`**：读取一个/多个日志文件（支持 glob、`*.gz`、stdin），输出聚合报告。
- **流式解析** CLF 行为结构化 `Entry`；畸形行不中断运行（计数 + 可选打印），`--strict` 下才失败退出。
- **过滤**：按时间（闭区间）/ 状态码（精确或 `5xx` 类别）/ 方法 / 路径（子串或正则）组合，多条件 **AND**。
- **聚合统计**：状态类计数、错误率、Top-N 路径 / IP、字节合计与均值、按总跨度自适应的时间分布。
- **报告**：`text`（人读）与 `json`（机读、schema 稳定）两种格式，`--top N` 可调。
- **并发模型**：单文件串行流式；多文件 worker pool 并行，结果确定性归并；`context` 可取消。

详细架构与取舍见 `docs/design.md`（项目级总体设计），本变更各能力的实现细节见 `design.md`。

## 验收标准

- [ ] `nli access.log` 能解析 CLF 样本并输出 `text` 报告（总数 / 状态类 / 错误率 / Top-N / 字节 / 时间分布）。
- [ ] 畸形行不致命：报告含 `malformed` 计数与占比；`--show-malformed` 打印 `file:line: 原因`；`--strict` 以非零码退出。
- [ ] `%b` 为 `-` 不污染字节均值；日志时区按 `+0800` 解析，`--from/--until` 不带时区时按本地时区。
- [ ] `--from/--until/--status/--method/--path/--path-regex` 过滤生效且为 **AND**；时间边界为**闭区间**。
- [ ] glob 与 `*.gz` 自动识别解压；stdin（无参或 `-`）可读。
- [ ] 多文件并行结果与串行一致（归并满足结合律，打乱文件顺序结果不变）。
- [ ] `--format json` 输出 schema 稳定、可被机器消费。
- [ ] 大文件下内存恒定（流式，不全量载入）。
- [ ] 每个 spec scenario 至少一条表驱动用例；`go test ./...` 全过；覆盖率 **≥ 80%**。

## Capabilities

### New Capabilities

- `log-source`: 文件 / stdin / glob / gzip 的流式读取，逐行产出带 `(文件名, 行号)` 上下文；单文件串行、多文件并行 worker pool 与结果归并，`context` 取消传播。
- `log-parsing`: CLF 行 → `Entry` 的解析；畸形行处理（计数 / 跳过 / strict）；时间与时区、`-` 字节、超长行等边界。
- `log-filtering`: time / status / method / path 谓词及其 **AND** 组合；时间闭区间、本地时区默认、状态类别（`5xx`）与正则路径。
- `log-stats`: 可归并的聚合 `Stats`——状态类计数、错误率、Top-N 路径 / IP（确定性破平）、字节合计与均值、自适应时间分布。
- `log-reporting`: `text` 与 `json` 两种渲染，稳定 json schema，`--top N`，与 stats 解耦。
- `cli`: `nli [flags] [files...]` 单命令——flag 解析、stdin/glob 输入、退出码约定、`--strict/--show-malformed/--concurrency` 等诊断开关。

### Modified Capabilities

（无。`openspec/specs/` 当前为空，本变更全部为新增能力。）

## 技术选型

- **Go 1.25+，标准库优先；CLI 用 cobra。** 选 Go 而非 C/C++ 的理由：
  - **并发原生**：goroutine + channel + `context` 让「多文件并行 + 可取消」用极少代码且内存安全地表达，C/C++ 需手动线程池与生命周期管理，易出错。
  - **内存安全与健壮性**：无悬垂指针/缓冲区溢出，配合「库代码不 panic、错误 `%w` 上抛」，更适合处理不可信、可能畸形的日志输入。
  - **单二进制交付**：静态编译、跨平台、无运行时依赖，契合「单二进制」目标；C/C++ 的依赖与构建分发成本更高。
  - **标准库够用**：`bufio`/`compress/gzip`/`time`/`regexp` 覆盖读取、解压、时间、匹配，无需重造轮子。
  - 取舍：极致单核吞吐 C 可能略快，但本场景瓶颈在 IO 与可维护性，Go 的工程效率与安全性收益远大于这点差距。

## Impact

- **新增模块**：`go.mod`（module `github.com/himuhuan/nmc-log-inspector`）、`cmd/nli/`、`internal/{source,parser,filter,stats,report}/`。
- **新增依赖**：`spf13/cobra`（CLI）；其余走标准库。
- **新增测试资产**：`testdata/`（正常 + 畸形 + gzip + 多文件样本）。
- **文档**：本变更的 `specs/<cap>/spec.md` × 6、`design.md`、`tasks.md`；AI 协作存证落 `docs/ai-collab/`。
- **无 BREAKING**：全新项目，无既有 API/数据需要迁移。
