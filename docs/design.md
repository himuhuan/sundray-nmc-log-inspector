# nmc-log-inspector 总体设计

> 项目级设计文档（取舍 + 路线图）。它与 OpenSpec 每个变更下的 `openspec/changes/<c>/design.md`（变更级技术设计）分工不同：
> 本文回答「**整体怎么做、为什么这么做、分几步**」，变更级 design 回答「**这次改动的实现细节**」。
> 约定与铁律以 `@AGENTS.md` 为准，本文不复述、只做工程化展开。

状态：草稿（Day 1） · 维护者：himu · 最后更新：2026-06-06

---

## 1. 背景与目标

### 1.1 背景

NMC 网管平台对外暴露 Web 管理界面，其 Apache 访问日志采用 **Common Log Format (CLF)**：

```
pattern: %h %l %u %t "%r" %>s %b
sample : 127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024
```

运维需要快速回答：哪些路径在被高频访问？错误率（4xx/5xx）多高？某时间段内谁在打？哪些请求体积异常大？现有方式靠 `grep | awk | sort | uniq` 拼接，难复用、易出错、对大文件吃力。

### 1.2 目标（In Scope）

- **解析** CLF 行为结构化 `Entry`，对畸形行健壮（不中断、可计数、可报告）。
- **过滤**：按时间 / 状态码 / 方法 / 路径组合筛选（AND）。
- **聚合统计**：状态类计数、错误率、Top-N 路径/IP、字节合计与均值、时间分布。
- **报告**：人读 `text` 与机读 `json` 两种渲染。
- **流式 + 大文件**：内存恒定；单文件串行、多文件并行。
- **单二进制交付**：`nli`，标准库优先，CLI 用 cobra。

### 1.3 非目标（Out of Scope，本期不做）

- 不做 Combined Log Format（`%{Referer}` / `%{User-Agent}`）解析——预留扩展点，不实现。
- 不做实时 tail/follow、不做持续监控/告警。
- 不做地理库、UA 解析、反查 DNS。
- 不做持久化/数据库/索引；不做近似基数（Top-N 走精确路径，权衡见 §6.4）。
- 不做 TUI / Web UI；只输出到 stdout/文件。

---

## 2. 总体架构

一条**流式管线**，数据自上而下单向流动；库代码不 panic，错误以 `%w` 包装上抛，长操作用 `context.Context` 传播取消：

```
            ┌───────────┐   lines    ┌───────────┐  Entry   ┌───────────┐
 files ─┐   │  source   │ ─────────▶ │  parser   │ ───────▶ │  filter   │
 stdin ─┼──▶│  读取/解压 │            │ CLF→Entry │          │  AND 谓词 │
 glob  ─┘   │  逐行产出  │  malformed │  畸形计数  │  pass    │           │
            └───────────┘            └───────────┘          └─────┬─────┘
                                                                  │ Entry
                                                            ┌─────▼─────┐
                                                            │   stats   │  Stats
                                                            │  聚合累加  │ ───────┐
                                                            └───────────┘        │
                                                            ┌───────────┐        │
                                                            │  report   │ ◀──────┘
                                                            │ text/json │
                                                            └───────────┘
```

包职责（对应 `@AGENTS.md` 目录约定）：

| 包 | 职责 | 关键约束 |
|---|---|---|
| `cmd/nli` | CLI 入口、flag 解析、装配管线、退出码 | cobra；不放业务逻辑 |
| `internal/source` | 文件/stdin/glob/gzip 流式读取；并发调度与归并 | `bufio.Scanner` 调大 buffer；单文件串行、多文件并行 |
| `internal/parser` | CLF 行 → `Entry`；畸形行处理 | 手写切分器；不 panic |
| `internal/filter` | time/status/method/path 谓词，AND 组合 | 纯函数谓词，可组合、可测 |
| `internal/stats` | 聚合累加器 + 归并 | 归并满足结合律；确定性 Top-N |
| `internal/report` | text / json 渲染 | json schema 稳定；与 stats 解耦 |

设计原则：**包职责单一、依赖单向**（`cmd` → `source/parser/filter/stats/report`，下层互不反向依赖）；`Entry`/`Stats` 作为包间契约类型，定义清晰、导出符号写 doc comment。

---

## 3. 数据模型

### 3.1 `Entry`（解析结果）

```go
// 字段为草案，最终以 specs/log-parsing 为准。
type Entry struct {
    RemoteHost string    // %h，远程 IP/主机
    Ident      string    // %l，通常 "-"
    AuthUser   string    // %u，通常 "-"
    Time       time.Time // %t，按 [02/Jan/2006:15:04:05 -0700] 解析
    Method     string    // 请求行第 1 段
    Path       string    // 请求行第 2 段
    Proto      string    // 请求行第 3 段
    Status     int       // %>s，3 位
    Bytes      int64     // %b，"-" 记为 0（另见 §7）
}
```

设计取舍：
- **不保留 RawLine**：流式场景下逐行丢弃原文以控内存；畸形行的原文在「报告畸形」时即时输出，不缓存。
- `Time` 用 `time.Time`，时区随日志（`-0700`）；过滤比较统一转同一基准。
- `Bytes` 用 `int64`；`"-"`（无响应体）按 `0` 计，并在 stats 中区分"有响应体的请求数"以免拉低均值（细节进 spec）。

### 3.2 `Stats`（聚合结果，可归并）

```go
type Stats struct {
    Total      int64            // 进入统计的行数（过滤后）
    Parsed     int64            // 成功解析
    Malformed  int64            // 畸形行
    ByClass    [6]int64         // 索引 0 不用，1..5 = 1xx..5xx
    ByMethod   map[string]int64
    PathCount  map[string]int64 // 用于 Top-N 路径
    IPCount    map[string]int64 // 用于 Top-N IP
    Bytes      int64            // 字节合计
    BodyCount  int64            // 有响应体的请求数（算均值用）
    TimeMin    time.Time
    TimeMax    time.Time
    Buckets    map[int64]int64  // 时间分布：bucket 起点(Unix) → 计数
}
```

关键性质：`Stats` 的所有字段都满足**结合律归并**（计数相加、map 合并、min/max 取极值），因此多文件可各算局部再 `Merge`，无需全局锁。Top-N 是**派生视图**而非存储——在渲染时对 `PathCount/IPCount` 排序取前 N，并列项按 key 字典序破平以保证确定性。

---

## 4. 包接口草案（签名为方向，不是最终 API）

```go
// source：产出带上下文的行；ctx 取消即停。
type Line struct { File string; No int64; Bytes []byte }
func Read(ctx context.Context, inputs []string, opt Options) (<-chan Line, <-chan error)

// parser：单行解析；畸形返回带行号的错误，调用方决定 skip/strict。
func Parse(b []byte) (Entry, error)

// filter：谓词与组合。
type Predicate func(Entry) bool
func And(ps ...Predicate) Predicate
func ByTime(from, until time.Time) Predicate   // 闭区间 [from, until]
func ByStatusClass(classes ...int) Predicate   // 2 表示 2xx
func ByMethod(methods ...string) Predicate      // 大小写不敏感
func ByPathContains(sub string) Predicate
func ByPathRegex(re *regexp.Regexp) Predicate

// stats：累加与归并。
type Accumulator struct{ /* ... */ }
func (a *Accumulator) Add(e Entry)
func (a *Accumulator) Snapshot() Stats
func Merge(parts ...Stats) Stats

// report：渲染。
func Render(w io.Writer, s Stats, format Format, topN int) error
```

---

## 5. 并发与流式模型

### 5.1 单文件：串行流式

`bufio.Scanner` 逐行读，**调大 `Buffer` 上限**（默认 64KB 行长不够；设上限如 1MB，超长行计为畸形而非崩溃）。读一行→解析→过滤→`Accumulator.Add`，内存恒定，天然保序。

### 5.2 多文件：worker pool + 归并

```
inputs ──fan-out──▶ [worker_1] ─▶ partial Stats_1 ─┐
                    [worker_2] ─▶ partial Stats_2 ─┼─▶ Merge ─▶ Stats
                    [worker_k] ─▶ partial Stats_k ─┘
```

- 每个文件一个 worker（并发度上限 = `min(GOMAXPROCS, 文件数)`，可由 `--concurrency` 调）。
- 每 worker 独立跑「source→parser→filter→局部 Accumulator」，**互不共享可变状态**，结束产出 `Stats`。
- 主 goroutine `Merge` 所有局部结果。归并满足结合律 → 结果与文件处理顺序无关 → **确定性可复现**。
- 任一 worker 出错或 `ctx` 取消：取消其余 worker，已读部分不计入，返回首个错误（`errgroup` 语义）。

取舍：相比「所有行汇入单 channel + 单累加器」，**分片归并避免了 channel 成为吞吐瓶颈与全局锁**，且更贴合 AGENTS「每文件一个 worker」的要求；代价是 `Stats` 必须设计成可归并（§3.2 已满足）。

---

## 6. 关键取舍（含被否决方案）

### 6.1 解析器：手写切分器 vs 正则 vs `strings.Fields`

- **选定：手写字段切分器**。CLF 含 `[...]`（时间）与 `"..."`（请求行）两个带空格的分组，`strings.Fields` 会错切。手写扫描器识别分组边界，按固定 7 段切分，最快且分配最少。
- 否决 `strings.Fields`：无法处理分组内空格。
- 否决正则为主：可读但慢、易回溯；**保留正则作为 Codex 对照实现 + 测试基线**（两实现对拍，差异即 bug），符合 AGENTS「Codex 第二评审」。

### 6.2 path 匹配：子串 + 可选正则

- **选定**：`--path`（子串包含）满足 80% 场景；`--path-regex` 给精确控制。
- 否决引入 glob：与 regex 能力重叠，徒增语义歧义与实现复杂度。两者同时给出时按 AND 叠加。

### 6.3 CLI 形态：单根命令

- **选定**：`nli [flags] [files...]`，无子命令；无文件或 `-` 读 stdin。心智负担最低，符合「一个工具干一件事」。
- 否决 `nli stats` / `nli filter` 子命令：当前能力单一，子命令是过度设计；若未来加 `tail`/`convert` 再引入。

### 6.4 Top-N：精确全量 map vs 近似

- **选定**：精确（全量 `map[path]count` 后排序取 N）。日志路径/IP 基数在网管场景可控，正确性优先。
- 记录权衡：极端高基数下内存随唯一 key 线性增长。若未来需要，预留切换点到 Count-Min Sketch / Space-Saving 近似算法（非本期）。

### 6.5 时间分布：自适应桶（缺省）+ 可覆盖

- **选定**：缺省**按总时间跨度自动选粒度**，用户可用 `--bucket`（如 `1h`/`10m`）显式覆盖。按桶起点对齐计数；map 只存非空桶，渲染时补零。
- 自动选桶启发式：目标产出约 **24–48 个桶**，从固定「整洁粒度」阶梯
  `{1s, 5s, 10s, 30s, 1m, 5m, 10m, 30m, 1h, 3h, 6h, 12h, 24h, 7d}` 中，
  选满足 `span / 粒度 ≤ 48` 的**最小**粒度（即向上取一档）；跨度为 0（单时刻）退化为 1 个桶。具体阈值与边界写进 `specs/log-stats`。
- 否决「固定 1h」：跨度从几分钟到几个月不等，固定粒度要么桶太多、要么全挤一桶。

### 6.6 时间解析与时区

- 日志时间自带偏移（`[.. +0800]`），按其自身时区解析为绝对时刻。
- **`--from/--until` 不带时区时，按运行机器的本地时区（`time.Local`）解释**；比较时双方都化为绝对时刻，避免「字面相等但时刻不同」的错位。
- 用户也可在 `--from/--until` 里显式带偏移以覆盖本地时区。规则与示例写进 `specs/log-filtering`。

---

## 7. 错误与畸形行策略

分两类，绝不让单行毁掉整次运行：

1. **畸形行（业务可容忍）**：字段数不符、时间/状态码/字节解析失败、超长行。
   - 默认：**计数 + 跳过**，可选 `--show-malformed` 把 `file:line: 原因` 写 stderr；最终报告含 `malformed` 计数与占比。
   - `--strict`：遇首个畸形行即以非零码退出（CI/校验场景）。
2. **系统错误（不可容忍）**：文件打开失败、gzip 损坏、写出失败、`ctx` 取消。
   - 用 `fmt.Errorf("...: %w", err)` 包装上抛至 `cmd`，`cmd` 决定退出码与 stderr 文案。

`%b` 为 `"-"`：合法（无响应体），记 `Bytes=0` 且不计入 `BodyCount`，避免污染均值——这是**正确性细节**，会在 `specs/log-parsing` 写成显式 scenario。

---

## 8. CLI 与退出码

```
nli [flags] [files...]

输入：
  files...            一个或多个路径，支持 glob；无参或 "-" 读 stdin；*.gz 自动解压
过滤：
  --from, --until     时间闭区间 [from, until]
  --status            状态码/类别，如 500 或 5xx，可重复
  --method            方法，可重复，大小写不敏感
  --path              路径子串包含
  --path-regex        路径正则
输出：
  --format text|json  默认 text
  --top N             Top-N 路径/IP，默认 10
  --bucket 1h         时间分布粒度；缺省按总跨度自动选（§6.5）
诊断：
  --strict            遇畸形行即失败
  --show-malformed    打印畸形行到 stderr
  --concurrency N     多文件并发度
```

退出码约定（进 `specs/cli`）：`0` 成功；`1` 运行期错误（IO/解析致命）；`2` 用法错误（flag 非法）；`3` `--strict` 下遇畸形行。

---

## 9. 测试与覆盖率策略

- **表驱动**为唯一范式；每个 spec scenario **至少一条**对应用例，命名可回链 scenario。
- `testdata/`：正常样本、各类畸形（缺字段、坏时间、坏状态、`-` 字节、超长行、空行、非 UTF-8）、gzip 样本、多文件集合。
- **对拍测试**：手写解析器 vs 正则参考实现，对同一批样本输出必须一致。
- **归并性质测试**：`Merge` 满足交换律/结合律——打乱文件顺序结果不变。
- 覆盖率目标 **≥ 80%**；`/verify` 在 Day5 产出 scenario→test 映射与覆盖率报告。
- 提交前必过：`gofmt` / `goimports` / `go vet` / `golangci-lint`（若装）/ `go test ./...`（保存 `.go` 已自动 `gofmt+vet`）。

---

## 10. 五天路线图

> SDD 铁律：没有 spec/task 不写业务代码；一个 task 一个 commit；先解释再写码。

| 天 | 阶段 | 主要交付物 | 关卡 |
|---|---|---|---|
| **D1（今天）** | 文档先行 | 本 `docs/design.md`；`openspec init`；proposal / 6 个 specs / 变更级 design / tasks | `openspec validate` 通过 + `/spec-review` |
| **D2** | 核心解析 + 读取 | `testdata/`；`internal/parser`（含 Codex 对照）；`internal/source`（含 gzip 流式） | 表驱动测试、覆盖率 >80% |
| **D3** | 过滤 + CLI 骨架 | `internal/filter`；`cmd/nli`（cobra、stdin/glob、ctx 取消） | 端到端「过滤后逐行输出」可跑 |
| **D4** | 统计 + 报告 + 并发 | `internal/stats`（累加 + 归并）；`internal/report`（text/json）；多文件 worker pool | `go-reviewer` 评审通过 |
| **D5** | 验收 + 收尾 | `/verify` 报告、scenario→test 映射、覆盖率≥80%、`docs/ai-collab/` 存证、演示 | 验收清单全绿 |

能力 → spec 映射：`log-source` / `log-parsing` / `log-filtering` / `log-stats` / `log-reporting` / `cli`，每个能力一份 `specs/<cap>/spec.md`。

---

## 11. 风险与未决问题

| 风险/问题 | 影响 | 应对 |
|---|---|---|
| 真实日志含 CLF 之外的变体（引号转义、额外字段） | 解析失败率偏高 | 用真实样本喂测试；畸形可观测（计数+stderr）；必要时把 Combined 列为下一期 |
| 超大文件下 Top-N 的 map 内存 | 内存随唯一 key 增长 | 本期精确；预留近似算法切换点（§6.4） |
| 多文件并发的确定性 | 结果不可复现 → 难测 | `Stats` 设计为可归并 + 并列破平（§3.2/§5.2），加性质测试 |
| 时间时区混用（日志 `+0800` vs 用户输入） | 过滤边界错位 | 统一化为绝对时刻比较；不带时区的输入按本地时区解释（§6.6） |
| 行超长（被注入/异常） | scanner 崩溃 | 设 buffer 上限，超限计畸形（§5.1） |
| 自动选桶在极端跨度下（毫秒级 / 数年）落到阶梯端点 | 桶过多或过少 | 阶梯封顶 `7d`、保底单桶；必要时 `--bucket` 覆盖（§6.5） |

**已落定的决策**（原未决项，已确认）：
- 时区：`--from/--until` 不带时区时按**本地时区**（`time.Local`）解释（§6.6）。
- 时间分布粒度：缺省**按总跨度自动选**，`--bucket` 可覆盖（§6.5）。
