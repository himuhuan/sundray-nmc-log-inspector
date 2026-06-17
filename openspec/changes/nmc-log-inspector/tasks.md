## 1. 项目脚手架（D2）

- [x] 1.1 `go mod init github.com/himuhuan/nmc-log-inspector`，建 `cmd/nli`、`internal/{source,parser,filter,stats,report}`、`testdata` 目录骨架
- [x] 1.2 引入 `spf13/cobra` 依赖（`go get`），确认 `go build ./...` 通过
- [x] 1.3 准备 `testdata/`：正常样本、各类畸形（缺字段/坏时间/坏状态/`-`字节/超长行/空行）、gzip 样本、多文件集合

## 2. 解析 parser（log-parsing，D2）

- [x] 2.1 定义 `Entry` 类型与导出 doc comment（字段类型化：时间/状态/字节）
- [ ] 2.2 手写 CLF 切分器：合法行解析（完整行、时间含时区、请求行三段切分）
- [ ] 2.3 处理 `-` 占位与 `%b` 无响应体（`Bytes=0` 且不计 `BodyCount`），`%l`/`%u` 为 `-`
- [ ] 2.4 畸形行健壮处理：字段数不足/状态码非三位/时间非法/字节非法/空行/请求行段数不足 → 返回 error 且不 panic
- [ ] 2.5 正则参考实现（Codex 对照）+ 与手写实现的对拍测试
- [ ] 2.6 parser 表驱动测试，覆盖 `log-parsing` 全部 scenario

## 3. 读取 source（log-source，D2）

- [ ] 3.1 定义 `Line` 类型；单文件串行 `bufio.Scanner`（buffer 上限、行号自增、超长行计畸形不崩溃）
- [ ] 3.2 多输入来源：文件路径、glob 展开、stdin（无参或 `-`）
- [ ] 3.3 gzip 自动解压（`*.gz`）；损坏 gzip 以 `%w` 上抛
- [ ] 3.4 多文件 worker pool 并行（每文件一 worker，并发度上限）；`context` 取消传播；文件打开失败上抛
- [ ] 3.5 source 表驱动测试，覆盖 `log-source` 全部 scenario（含取消、文件不存在、gzip 损坏）

## 4. 过滤 filter（log-filtering，D3）

- [ ] 4.1 `Predicate` 类型与 `And` 组合（未启用不入组，空集全通过）
- [ ] 4.2 `ByTime` 闭区间；无时区按 `time.Local`、显式时区覆盖、单端无界
- [ ] 4.3 `ByStatus` 精确码 + 类别 `Nxx` + 多值并集
- [ ] 4.4 `ByMethod` 大小写不敏感集合
- [ ] 4.5 `ByPathContains` 子串 + `ByPathRegex` 正则（同时给出按 AND；非法正则报错）
- [ ] 4.6 filter 表驱动测试，覆盖 `log-filtering` 全部 scenario

## 5. CLI 骨架（cli，D3）

- [ ] 5.1 cobra 根命令 `nli [flags] [files...]`，定义过滤/输出/诊断全部 flag
- [ ] 5.2 flag → `Predicate`/渲染选项 装配；非法 flag 值以退出码 2 失败（`SilenceUsage`）
- [ ] 5.3 `signal.NotifyContext` 接 SIGINT/SIGTERM → `ctx`，优雅取消不 panic
- [ ] 5.4 端到端打通「读取→解析→过滤→逐行输出」（暂不接统计）
- [ ] 5.5 退出码映射 0/1/2/3（含 `--strict` 命中畸形→3）+ CLI 退出码测试

## 6. 统计 stats（log-stats，D4）

- [ ] 6.1 定义 `Stats` 与 `Accumulator`（`Add` / `AddMalformed` / `Snapshot`）
- [ ] 6.2 基础计数（Total/Parsed/Malformed 自洽）+ 状态类计数 + 错误率（`Parsed=0` 不除零）
- [ ] 6.3 Top-N 路径与 IP，计数降序、并列按 key 字典序破平、N 超量返回全部
- [ ] 6.4 字节合计与均值（仅有响应体；`BodyCount=0` 不除零）
- [ ] 6.5 自适应时间桶（阶梯选 `span/g ≤ 48` 最小粒度、`--bucket` 覆盖、单时刻退化单桶，仅存非空桶）
- [ ] 6.6 `Merge` 归并（计数相加/map 合并/min-max 取极值）+ 交换律·结合律性质测试（打乱顺序结果不变）
- [ ] 6.7 stats 表驱动测试，覆盖 `log-stats` 全部 scenario

## 7. 报告 report（log-reporting，D4）

- [ ] 7.1 `text` 渲染：总数/状态类/错误率/Top-N/字节/时间分布，空桶在区间内补零
- [ ] 7.2 `json` 渲染：稳定 schema，空数据仍输出合法 JSON
- [ ] 7.3 `--top` 控制列表长度、`--format text|json`（非法格式报错）对两格式一致生效
- [ ] 7.4 report 表驱动测试（可用 golden 文件），覆盖 `log-reporting` 全部 scenario

## 8. 集成与并发收口（D4）

- [ ] 8.1 `cmd` 接入 stats+report：多文件并行各算局部 Stats 再 `Merge`，端到端出报告
- [ ] 8.2 `--concurrency` / `--strict` / `--show-malformed` 端到端行为验证
- [ ] 8.3 集成测试：样本目录 → `text` 与 `json` 报告（含畸形计数、Top-N、时间分布）

## 9. 验收与收尾（D5）

- [ ] 9.1 跑 `/verify`：build / gofmt / vet / golangci-lint / `go test ./...` / 覆盖率 + scenario→test 映射
- [ ] 9.2 补齐测试使覆盖率 ≥ 80%
- [ ] 9.3 `go-reviewer` 评审并整改（错误处理、并发安全、惯用法）
- [ ] 9.4 `docs/ai-collab/` 存证：关键 prompt、踩坑、技术决策
- [ ] 9.5 README / 使用示例 + 演示脚本
