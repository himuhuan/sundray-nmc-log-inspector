## ADDED Requirements

### Requirement: 命令形态与输入来源

CLI SHALL 提供单一根命令 `nli [flags] [files...]`，装配「读取 → 解析 → 过滤 → 统计 → 报告」管线并输出报告。位置参数 SHALL 接受文件路径与 glob；当未提供路径或路径为 `-` 时 MUST 从 stdin 读取。

#### Scenario: 解析单文件并输出报告
- **WHEN** 执行 `nli access.log`
- **THEN** 解析该文件并向 stdout 输出报告，退出码为 0

#### Scenario: 多文件与 glob
- **WHEN** 执行 `nli 'logs/access-*.log'`
- **THEN** 所有匹配文件被处理并合并进同一份报告

#### Scenario: 从 stdin 读取
- **WHEN** 通过管道 `cat access.log | nli`（无位置参数）
- **THEN** 从 stdin 读取并输出报告

### Requirement: 过滤与输出 flag

CLI SHALL 暴露过滤 flag（`--from`、`--until`、`--status`、`--method`、`--path`、`--path-regex`）与输出 flag（`--format`、`--top`、`--bucket`），并将其转换为对应的过滤谓词与渲染参数。非法 flag 值 MUST 以用法错误（退出码 2）失败。

#### Scenario: 过滤 flag 生效
- **WHEN** 执行 `nli --status 5xx --path /api access.log`
- **THEN** 报告仅基于状态为 5xx 且路径含 `/api` 的条目

#### Scenario: 非法 flag 值
- **WHEN** 执行 `nli --status 9zz access.log`
- **THEN** 以退出码 2 失败，并向 stderr 打印用法错误

### Requirement: 退出码约定

CLI SHALL 遵循约定退出码：`0` 成功；`1` 运行期错误（IO/致命解析错误）；`2` 用法错误（flag 非法）；`3` 在 `--strict` 下遇到畸形行。

#### Scenario: 成功退出 0
- **WHEN** 正常处理完成
- **THEN** 退出码为 0

#### Scenario: 运行期错误退出 1
- **WHEN** 指定的文件无法打开
- **THEN** 退出码为 1，stderr 含错误原因

#### Scenario: 用法错误退出 2
- **WHEN** 提供非法 flag 值
- **THEN** 退出码为 2

#### Scenario: strict 遇畸形行退出 3
- **WHEN** 指定 `--strict` 且输入含畸形行
- **THEN** 退出码为 3，stderr 指明首个畸形行位置

### Requirement: 诊断开关

CLI SHALL 提供诊断开关：`--strict`（遇畸形行即失败）、`--show-malformed`（将 `file:line: 原因` 打印到 stderr）、`--concurrency N`（多文件并发度）。默认 SHALL 容忍畸形行（计数并继续）。

#### Scenario: 默认容忍畸形行
- **WHEN** 输入含畸形行且未指定 `--strict`
- **THEN** 畸形行被计数并跳过，处理继续，报告含畸形计数

#### Scenario: show-malformed 打印到 stderr
- **WHEN** 指定 `--show-malformed` 且输入含畸形行
- **THEN** 每条畸形行以 `file:line: 原因` 形式打印到 stderr，stdout 报告不受污染

#### Scenario: concurrency 控制并发度
- **WHEN** 指定 `--concurrency 2` 处理多个文件
- **THEN** 同时活跃处理的文件数不超过 2

### Requirement: 信号触发优雅取消

CLI SHALL 监听中断信号（如 SIGINT），收到后通过 `context` 取消正在进行的处理并尽快、干净地退出，MUST NOT panic。

#### Scenario: 中断信号触发取消
- **WHEN** 处理大文件期间用户发送 SIGINT（Ctrl-C）
- **THEN** 程序取消处理、释放资源并以非零码退出，无 panic、无半截输出污染
