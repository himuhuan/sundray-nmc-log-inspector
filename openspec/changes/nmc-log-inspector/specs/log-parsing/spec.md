## ADDED Requirements

### Requirement: 解析合法 CLF 行为结构化 Entry

解析器 SHALL 将符合 Common Log Format（`%h %l %u %t "%r" %>s %b`）的单行解析为 `Entry`，正确切分被 `[...]` 与 `"..."` 包裹的、内部含空格的字段。各字段 MUST 按其语义类型化：时间为 `time.Time`、状态码为 `int`、字节为 `int64`。

#### Scenario: 完整合法行解析出全部字段
- **WHEN** 输入 `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /index.html HTTP/1.1" 200 1024`
- **THEN** 解析成功，`RemoteHost=127.0.0.1`、`Method=GET`、`Path=/index.html`、`Proto=HTTP/1.1`、`Status=200`、`Bytes=1024`

#### Scenario: 时间按布局含时区解析为绝对时刻
- **WHEN** 时间字段为 `[05/Jun/2026:17:42:13 +0800]`
- **THEN** `Time` 等于按布局 `02/Jan/2006:15:04:05 -0700` 解析的结果，且其 UTC 偏移为 `+0800`

#### Scenario: 请求行切分为方法/路径/协议三段
- **WHEN** 请求行为 `"POST /api/v1/login?next=/home HTTP/1.1"`
- **THEN** `Method=POST`、`Path=/api/v1/login?next=/home`（保留查询串）、`Proto=HTTP/1.1`

### Requirement: 处理 `-` 占位与无响应体字节

解析器 SHALL 接受 CLF 中合法的 `-` 占位：`%l`/`%u` 为 `-` 时视为空认证信息；`%b` 为 `-` 时表示无响应体，`Bytes` MUST 记为 `0` 且该行 MUST NOT 计入「有响应体的请求数」，以免污染字节均值。

#### Scenario: 字节为 - 记为 0 且不计入有响应体计数
- **WHEN** `%b` 字段为 `-`
- **THEN** `Bytes=0`，且该 Entry 被标记为「无响应体」（不计入 `BodyCount`）

#### Scenario: ident 与 authuser 为 - 视为空
- **WHEN** `%l` 与 `%u` 均为 `-`
- **THEN** `Ident` 与 `AuthUser` 解析为空字符串或 `-`，且不影响其余字段解析

### Requirement: 畸形行健壮处理且不 panic

对于不符合 CLF 的输入，解析器 SHALL 返回携带失败原因的 error 而非 panic；调用方据此决定计数跳过或在 strict 模式失败。解析器对任意字节输入 MUST NOT panic。

#### Scenario: 字段数量不足
- **WHEN** 输入 `127.0.0.1 - - [05/Jun/2026:17:42:13 +0800] "GET /"`（缺状态码与字节）
- **THEN** 返回非 nil error，且不 panic

#### Scenario: 状态码非三位数字
- **WHEN** 状态码字段为 `2OO`（含字母）
- **THEN** 返回非 nil error，错误信息指明状态码解析失败

#### Scenario: 时间格式非法
- **WHEN** 时间字段为 `[2026-06-05 17:42:13]`（非 CLF 布局）
- **THEN** 返回非 nil error，错误信息指明时间解析失败

#### Scenario: 字节字段既非数字也非短横
- **WHEN** `%b` 字段为 `abc`
- **THEN** 返回非 nil error

#### Scenario: 空行与纯空白行
- **WHEN** 输入为空字符串或仅含空白
- **THEN** 返回非 nil error，且不 panic

#### Scenario: 请求行段数不足
- **WHEN** 请求行为 `"GET"`（缺路径与协议）
- **THEN** 返回非 nil error
