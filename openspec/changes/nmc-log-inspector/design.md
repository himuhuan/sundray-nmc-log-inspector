## Context

本变更交付 `nli`：解析 NMC 平台 Apache CLF 访问日志、过滤、聚合统计、出报告的单二进制 CLI。
动机见 `proposal.md`，需求见 `specs/<cap>/spec.md`（6 能力 / 29 requirement / 73 scenario），
项目级架构与取舍见 `docs/design.md`。本文只补「如何实现」的关键技术决策，供 `tasks.md` 拆解。

约束（来自 `@AGENTS.md`）：Go 1.25+、标准库优先、CLI 用 cobra；流式、内存恒定；单文件串行、多文件并行；
库代码不 panic、错误 `%w` 上抛、`context` 可取消；表驱动测试、覆盖率 ≥ 80%。

## Goals / Non-Goals

**Goals:**

- 确定包边界与包间契约类型（`Entry` / `Line` / `Predicate` / `Stats`），让 6 个能力可独立实现与测试。
- 定下并发模型的具体形态（errgroup + 每文件 worker + 可归并 Stats），保证多文件结果确定性可复现。
- 定下解析策略（手写切分器为主，正则参考实现作 Codex 对照），畸形行与边界的统一处理路径。
- 明确 CLI→管线的装配方式与退出码映射。

**Non-Goals:**

- 不覆盖逐行实现细节（留给 apply 阶段）。
- 不实现 Combined Log Format、tail/follow、近似基数、TUI/Web（见 `docs/design.md` §1.3）。
- 不在本文重复 `docs/design.md` 已有的整体叙述。

## Decisions

### D1. 包结构与依赖方向

`cmd/nli` 装配，依赖单向向下：`cmd → {source, parser, filter, stats, report}`，下层互不反向依赖。
`Entry`（parser 产出）与 `Stats`（stats 产出）为跨包契约类型。**为什么**：职责单一、便于按能力分别测试与并行开发；
**备选**：把全部逻辑塞进 `cmd`（否决，不可测、不可复用）。

### D2. 包间接口契约（方向性签名，apply 阶段可微调）

```go
// source
type Line struct { File string; No int64; Text string }   // Text 为单行（不含换行）
func Read(ctx context.Context, inputs []string, opt Options) (<-chan Line, <-chan error)
// parser
func Parse(line string) (Entry, error)                      // 畸形返回 error，不 panic
// filter
type Predicate func(Entry) bool
func And(ps ...Predicate) Predicate
// stats
type Accumulator struct{ /* ... */ }
func (a *Accumulator) Add(e Entry); func (a *Accumulator) AddMalformed()
func (a *Accumulator) Snapshot() Stats
func Merge(parts ...Stats) Stats
// report
func Render(w io.Writer, s Stats, format Format, topN int) error
```

**为什么** `Parse(string)` 而非 `Parse([]byte)`：可读性优先，且 scanner 文本化开销可忽略；若 Day2 基准测试显示热点，再加 `[]byte` 变体。

### D3. 解析策略：手写切分器 + 正则对照

主实现用手写扫描器，按 CLF 固定 7 段切分，显式处理 `[...]`、`"..."` 分组与 `-` 占位；
另写一个正则版作为 **Codex 对照实现**，仅用于测试对拍（同输入两实现必须一致，差异即 bug）。
时间按布局 `02/Jan/2006:15:04:05 -0700` 解析；`%b == "-"` → `Bytes=0` 且 `BodyCount` 不计。
**为什么**：手写最快且分配少、满足流式性能；正则对照低成本提升正确性置信度（呼应 AGENTS「Codex 第二评审」）。
**备选**：`strings.Fields`（否决，分组内空格会错切）。

### D4. 并发模型：errgroup + 每文件 worker + 可归并 Stats

单文件串行流式（`bufio.Scanner`，`Buffer` 上限设为 1MB，超长行计畸形）。
多文件用 `golang.org/x/sync/errgroup`（或等价的有界 worker + `sync.WaitGroup`）每文件一 worker，
各自算局部 `Stats`，主协程 `Merge`。并发度 = `min(--concurrency, GOMAXPROCS, 文件数)`。
任一 worker 出错或 `ctx` 取消即取消其余、返回首个错误。
**为什么**：`Stats` 满足结合律（计数相加、map 合并、min/max），分片归并避免单 channel/全局锁瓶颈，且结果与文件顺序无关、可写性质测试。
**备选**：所有行汇入单 channel + 单累加器（否决，channel 成吞吐瓶颈）。
依赖取舍：`errgroup` 属 `golang.org/x/sync`（半标准库、广泛使用），可接受；若要纯标准库可用 `chan error + WaitGroup` 等价实现，apply 时定。

### D5. 畸形 vs 系统错误的两条路径

- 畸形行（可容忍）：`parser` 返回 error → 上层 `AddMalformed()` 计数；默认跳过；`--show-malformed` 打 `file:line: 原因` 到 stderr；`--strict` 时立即以退出码 3 终止。
- 系统错误（不可容忍）：open/gzip/write/ctx → `%w` 包装上抛至 `cmd`，映射退出码 1。
**为什么**：单行畸形不应毁掉整次运行，但 CI 校验场景需要 strict 兜底。

### D6. 过滤谓词组装与时区

每个 flag 转一个 `Predicate`，`And` 组合（未给的不入组，空集=全通过）。
时间：日志按自带偏移解析；`--from/--until` 无时区按 `time.Local`，比较前全部化为绝对时刻；闭区间。
状态：精确码与 `Nxx` 类别统一成「码集合 + 类集合」判定。方法：大小写不敏感集合。路径：子串 AND 正则。

### D7. 自适应时间桶

缺省从阶梯 `{1s,5s,10s,30s,1m,5m,10m,30m,1h,3h,6h,12h,24h,7d}` 选满足 `span/g ≤ 48` 的最小 `g`；
跨度 0 → 单桶；`--bucket` 显式覆盖。stats 只存非空桶（`map[bucketStartUnix]count`），report 渲染时在区间内补零。

### D8. CLI 与退出码

cobra 单根命令 `nli [flags] [files...]`；`RunE` 返回 error。`main` 用 `signal.NotifyContext` 接 SIGINT/SIGTERM → `ctx`。
退出码：`0` 成功；`1` 运行期错误；`2` 用法错误（cobra flag 解析失败 / 非法值，`SilenceUsage` 控制）；`3` strict 命中畸形。

### D9. 测试策略

表驱动；每个 scenario ≥ 1 用例并以可回链命名（如 `TestParse_MalformedStatus`）。
`testdata/` 备正常/畸形/gzip/多文件样本。parser 对拍测试、`Merge` 性质测试（打乱顺序结果不变）、stats 除零边界、CLI 退出码用 `os/exec` 或 `cobra` 注入测试。覆盖率 ≥ 80%，Day5 由 `/verify` 出 scenario→test 映射。

## Risks / Trade-offs

- [真实日志含 CLF 变体（转义引号、额外字段）] → 用真实样本喂测试；畸形可观测；Combined 列入下一期。
- [`errgroup` 引入 `x/sync` 依赖] → 可接受（半标准库）；如需纯标准库，用 `WaitGroup + chan error` 等价替换，apply 时拍板。
- [高基数路径/IP 的 map 内存] → 本期精确，记录近似算法切换点（非本期）。
- [自适应桶在极端跨度落到阶梯端点] → 阶梯封顶 `7d`、保底单桶；`--bucket` 可覆盖。
- [超长行/非 UTF-8 注入] → scanner buffer 上限 + 计畸形，绝不 panic。
- [多文件并行不确定性] → `Stats` 可归并 + 并列字典序破平 + 性质测试兜底。

## Migration Plan

全新项目，无数据/接口迁移。落地顺序对齐五天路线图（`docs/design.md` §10）：
D2 `parser`+`source`(+testdata) → D3 `filter`+`cmd/nli` 骨架 → D4 `stats`+`report`+多文件并发 → D5 `/verify` 验收。
每个 `tasks.md` 条目一个 commit；回滚即 `git revert` 对应 commit（互相解耦）。

## Open Questions

- `errgroup`（`x/sync`） vs 纯标准库 worker 实现：倾向 `errgroup`，apply 首次引入并发时最终确认。
- `Parse` 是否需要 `[]byte` 变体：取决于 Day2 基准测试，默认不做。
