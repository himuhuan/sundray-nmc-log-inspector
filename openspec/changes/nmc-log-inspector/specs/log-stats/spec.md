## ADDED Requirements

### Requirement: 基础行计数

统计 SHALL 累计三类计数：进入统计的总行数 `Total`、成功解析数 `Parsed`、畸形行数 `Malformed`，且 `Total = Parsed + Malformed`（在统计语义内自洽）。

#### Scenario: 计数自洽
- **WHEN** 处理一批含 P 条合法、M 条畸形的输入
- **THEN** `Parsed=P`、`Malformed=M`、`Total=P+M`

### Requirement: 状态类计数与错误率

统计 SHALL 按状态类（1xx–5xx）分别计数，并计算错误率 `errorRate = (4xx + 5xx) / Parsed`。当 `Parsed = 0` 时错误率 MUST 取 0，MUST NOT 触发除零。

#### Scenario: 按状态类计数
- **WHEN** 输入含 200、301、404、500 各若干
- **THEN** 各状态类计数分别归入 2xx/3xx/4xx/5xx

#### Scenario: 错误率为 4xx 与 5xx 占比
- **WHEN** Parsed=100，其中 4xx 共 10、5xx 共 5
- **THEN** `errorRate = 0.15`

#### Scenario: 无成功解析时错误率为零
- **WHEN** `Parsed = 0`
- **THEN** `errorRate = 0`，不发生除零

### Requirement: Top-N 路径与 IP 且确定性破平

统计 SHALL 提供按访问次数降序的 Top-N 路径与 Top-N IP。计数相同的并列项 MUST 按 key 字典序升序破平，使结果可复现。当 N 大于唯一 key 数时 SHALL 返回全部。

#### Scenario: 按计数降序取前 N
- **WHEN** 请求 Top-3 路径
- **THEN** 返回访问次数最高的 3 个路径，按次数从高到低排列

#### Scenario: 并列按字典序破平
- **WHEN** 两个路径访问次数相同
- **THEN** 它们在结果中按路径字符串字典序升序排列

#### Scenario: N 超过唯一数返回全部
- **WHEN** 唯一路径仅 2 个但请求 Top-10
- **THEN** 返回全部 2 个路径，不报错

### Requirement: 字节合计与均值

统计 SHALL 累计响应字节合计 `Bytes`，并计算均值 `avg = Bytes / BodyCount`，其中 `BodyCount` 仅统计有响应体（`%b` 非 `-`）的条目。`BodyCount = 0` 时均值 MUST 取 0，MUST NOT 除零。

#### Scenario: 合计与均值仅按有响应体计
- **WHEN** 三条有响应体的条目字节为 100、200、300，另有一条 `%b` 为 `-`
- **THEN** `Bytes=600`、`BodyCount=3`、`avg=200`

#### Scenario: 无响应体时均值为零
- **WHEN** 所有条目 `%b` 均为 `-`
- **THEN** `BodyCount=0`、`avg=0`，不发生除零

### Requirement: 自适应时间分布

统计 SHALL 记录时间分布：缺省按数据总时间跨度自动选择粒度，目标产出约 24–48 个桶（从固定整洁粒度阶梯中向上取一档），用户可用 `--bucket` 显式覆盖。仅存储非空桶。

#### Scenario: 缺省按跨度自动选粒度
- **WHEN** 未指定 `--bucket`，数据跨度为 24 小时
- **THEN** 自动选出的粒度使桶数落在约 24–48 范围内

#### Scenario: 显式 bucket 覆盖
- **WHEN** 指定 `--bucket 10m`
- **THEN** 按 10 分钟对齐分桶，忽略自动选择

#### Scenario: 单一时刻退化为单桶
- **WHEN** 所有条目时间相同（跨度为 0）
- **THEN** 时间分布只含 1 个桶

### Requirement: Stats 可结合律归并

统计结果 `Stats` SHALL 支持归并：计数相加、map 计数合并、`TimeMin/TimeMax` 取极值。归并 MUST 满足交换律与结合律，使多文件并行的结果与处理顺序无关、可复现。

#### Scenario: 归并合并各分量
- **WHEN** 归并两个局部 Stats
- **THEN** 计数字段相加、路径/IP/方法 map 按 key 合并相加、TimeMin 取较早者、TimeMax 取较晚者

#### Scenario: 打乱顺序结果不变
- **WHEN** 对同一组局部 Stats 以不同顺序归并
- **THEN** 最终 Stats 完全一致（含 Top-N 排序结果）
