## ADDED Requirements

### Requirement: 流式逐行读取且内存恒定

读取层 SHALL 以流式方式逐行产出日志，内存占用 MUST 不随文件大小线性增长（不得一次性载入整文件）。每产出一行 MUST 附带其来源上下文 `(文件名, 行号)`，供解析失败时定位。

#### Scenario: 逐行产出带文件名与行号
- **WHEN** 读取一个含 N 行的文件
- **THEN** 依次产出 N 个 `Line`，每个 `Line` 携带其所属文件名与从 1 开始递增的行号

#### Scenario: 大文件内存恒定
- **WHEN** 读取一个远大于可用内存的文件
- **THEN** 读取过程内存占用保持有界，不发生 OOM

#### Scenario: 超长行不导致崩溃
- **WHEN** 某行长度超过设定的扫描缓冲上限
- **THEN** 该行被判定为畸形（计数/报告）或返回可定位的 error，进程 MUST NOT panic 或崩溃

### Requirement: 支持文件、stdin 与 glob 输入

读取层 SHALL 接受多个输入来源：显式文件路径、shell glob 模式、以及标准输入。当未提供任何路径或路径为 `-` 时，读取层 MUST 从 stdin 读取。

#### Scenario: 多个文件路径
- **WHEN** 传入两个存在的文件路径
- **THEN** 两个文件的所有行都被产出，且各行携带正确的来源文件名

#### Scenario: glob 模式展开
- **WHEN** 传入 `access-*.log` 且匹配到多个文件
- **THEN** 所有匹配文件都被读取

#### Scenario: 无参或短横读取 stdin
- **WHEN** 未提供路径，或路径参数为 `-`
- **THEN** 从标准输入逐行读取并产出

### Requirement: 自动解压 gzip 输入

读取层 SHALL 对 `*.gz` 输入自动 gzip 解压后再逐行产出，对调用方透明。gzip 数据损坏 MUST 作为系统错误以 `%w` 包装上抛，而非静默吞掉。

#### Scenario: gz 文件自动解压
- **WHEN** 输入文件名以 `.gz` 结尾且为合法 gzip 流
- **THEN** 产出的行为解压后的原始日志行

#### Scenario: 损坏的 gzip 上抛错误
- **WHEN** `.gz` 文件内容不是合法 gzip 流
- **THEN** 返回非 nil error（经 `%w` 包装），不 panic

### Requirement: 单文件串行、多文件并行

单个文件 SHALL 串行流式读取以保证行顺序与正确性。多个文件 SHALL 由 worker pool 并行处理（每文件一个 worker，并发度可配置），各 worker 互不共享可变状态，结果在上层归并。

#### Scenario: 单文件保序
- **WHEN** 串行读取单个文件
- **THEN** 产出行的顺序与文件中的物理顺序一致

#### Scenario: 多文件并行读取
- **WHEN** 提供多个文件且并发度大于 1
- **THEN** 多个文件被并行读取处理，所有行最终都被消费

#### Scenario: 并发度可配置且有上限
- **WHEN** 设定并发度为 N
- **THEN** 同时活跃的 worker 数 MUST NOT 超过 `min(N, 文件数)`

### Requirement: 通过 context 传播取消

长时间读取 SHALL 接受 `context.Context`；当 context 被取消时，读取层 MUST 尽快停止产出并释放资源，返回取消相关的 error。

#### Scenario: 取消后停止读取
- **WHEN** 读取进行中 context 被取消
- **THEN** 读取层停止产出新行，关闭通道并返回 `context.Canceled`（或其包装）

### Requirement: 文件打开失败上抛错误

当某个输入文件无法打开（不存在、无权限等）时，读取层 SHALL 返回经 `%w` 包装、标明文件名的 error，而非 panic 或静默忽略。

#### Scenario: 文件不存在
- **WHEN** 传入一个不存在的文件路径
- **THEN** 返回非 nil error，错误信息包含该文件名
