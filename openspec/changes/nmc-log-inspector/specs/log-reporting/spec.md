## ADDED Requirements

### Requirement: 文本报告渲染

报告层 SHALL 提供人读的 `text` 渲染，至少包含：总数 / 成功 / 畸形计数、各状态类计数与错误率、Top-N 路径与 IP、字节合计与均值、时间分布。时间分布在已覆盖的连续区间内 MUST 对空桶补零，使序列连续可读。

#### Scenario: 文本报告含各汇总区块
- **WHEN** 对一份非空 Stats 渲染为 text
- **THEN** 输出包含总数/状态类/错误率/Top-N/字节/时间分布各区块

#### Scenario: 时间分布空桶补零
- **WHEN** 某些时间桶在区间内无数据
- **THEN** text 渲染时这些桶以计数 0 显示，序列连续

### Requirement: JSON 报告 schema 稳定

报告层 SHALL 提供机读的 `json` 渲染，输出为合法 JSON，且字段名与结构 MUST 稳定，便于下游脚本消费。Top-N 列表项 MUST 携带 key 与计数。

#### Scenario: 输出合法且字段稳定的 JSON
- **WHEN** 对一份 Stats 渲染为 json
- **THEN** 输出可被标准 JSON 解析器解析，且包含约定的稳定顶层字段（计数、状态类、错误率、topPaths、topIPs、bytes、buckets 等）

#### Scenario: 空数据仍输出合法 JSON
- **WHEN** Stats 为空（无任何条目）
- **THEN** 仍输出合法 JSON（计数为 0、列表为空），不报错

### Requirement: Top-N 条数可配

报告层 SHALL 接受 `--top N` 控制 Top-N 列表长度，对 text 与 json 两种格式一致生效；默认值为 10。

#### Scenario: top 控制列表长度
- **WHEN** 指定 `--top 5`
- **THEN** 报告中的 Top 路径与 Top IP 各最多 5 项

### Requirement: 输出格式可选

报告层 SHALL 通过 `--format` 在 `text` 与 `json` 间选择，默认 `text`。非法格式值 MUST 以用法错误报错。

#### Scenario: 选择 json 格式
- **WHEN** 指定 `--format json`
- **THEN** 以 JSON 渲染

#### Scenario: 非法格式报错
- **WHEN** 指定 `--format yaml`
- **THEN** 以用法错误退出，提示支持的格式
