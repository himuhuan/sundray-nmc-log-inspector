## ADDED Requirements

### Requirement: 时间区间过滤为闭区间且默认本地时区

时间过滤 SHALL 以 `[from, until]` **闭区间**判定：`Time` 等于 `from` 或 `until` 的条目 MUST 被保留。当 `from`/`until` 不含时区信息时 MUST 按运行机器的本地时区（`time.Local`）解释；比较时双方均化为绝对时刻。`from`、`until` 均可单独提供。

#### Scenario: 闭区间包含边界
- **WHEN** `from=t0`、`until=t1`，某条目时间恰为 `t0` 或恰为 `t1`
- **THEN** 该条目通过过滤

#### Scenario: 不带时区的输入按本地时区解释
- **WHEN** `--from 2026-06-05 17:00:00`（无时区）且运行机器本地时区为 `+0800`
- **THEN** 该边界等价于 `2026-06-05 17:00:00 +0800` 对应的绝对时刻

#### Scenario: 显式带时区覆盖本地默认
- **WHEN** `--from` 显式携带偏移（如 `... +0000`）
- **THEN** 按该显式偏移解释，不再套用本地时区

#### Scenario: 仅提供 from 或仅提供 until
- **WHEN** 只提供 `from`（或只提供 `until`）
- **THEN** 另一端视为无界，仅以已提供的一端裁剪

### Requirement: 状态码过滤支持精确值与类别

状态码过滤 SHALL 同时支持精确码（如 `404`）与类别（如 `5xx` 表示 500–599）。当指定多个状态条件时，命中其中任一即视为该谓词通过（谓词内部为 OR）。

#### Scenario: 精确状态码
- **WHEN** 过滤条件为 `500`
- **THEN** 仅状态码等于 500 的条目通过

#### Scenario: 状态类别
- **WHEN** 过滤条件为 `5xx`
- **THEN** 状态码在 500–599 的条目通过

#### Scenario: 多状态值取并集
- **WHEN** 过滤条件为 `404` 与 `5xx`
- **THEN** 状态码为 404 或落在 5xx 的条目均通过

### Requirement: 方法过滤大小写不敏感

方法过滤 SHALL 对 HTTP 方法做大小写不敏感匹配，并支持给定一个方法集合（命中集合内任一即通过）。

#### Scenario: 大小写不敏感匹配
- **WHEN** 过滤条件为 `get`，条目方法为 `GET`
- **THEN** 该条目通过

#### Scenario: 方法集合
- **WHEN** 过滤条件为 `GET,POST`
- **THEN** 方法为 GET 或 POST 的条目通过，其余被过滤

### Requirement: 路径过滤支持子串与正则

路径过滤 SHALL 支持子串包含（`--path`）与正则匹配（`--path-regex`）两种方式。当两者同时提供时 MUST 以 **AND** 叠加（需同时满足）。非法正则 MUST 在启动时报错而非静默忽略。

#### Scenario: 子串包含
- **WHEN** `--path /api`，条目路径为 `/api/v1/login`
- **THEN** 该条目通过

#### Scenario: 正则匹配
- **WHEN** `--path-regex ^/api/v[0-9]+/`，条目路径为 `/api/v2/users`
- **THEN** 该条目通过

#### Scenario: 子串与正则同时给出按 AND
- **WHEN** 同时提供 `--path /api` 与 `--path-regex login$`
- **THEN** 仅同时满足两者的条目通过

#### Scenario: 非法正则报错
- **WHEN** `--path-regex` 为无法编译的正则
- **THEN** 程序以用法错误退出，不进入处理流程

### Requirement: 多条件以 AND 组合

多个过滤维度（time/status/method/path）之间 SHALL 以 **AND** 组合：条目需同时满足所有已启用的谓词才被保留。未指定任何过滤条件时 SHALL 全部通过。

#### Scenario: 多维度同时生效
- **WHEN** 同时指定时间区间、`5xx` 与 `--path /api`
- **THEN** 仅同时落在时间区间、状态为 5xx 且路径含 `/api` 的条目通过

#### Scenario: 无过滤条件全通过
- **WHEN** 未指定任何过滤条件
- **THEN** 所有成功解析的条目均通过
