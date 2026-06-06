---
description: 用 spec-reviewer 子代理按课题评分标准审查当前 specs
argument-hint: [change-name，默认 nmc-log-inspector]
allowed-tools: Task, Bash(openspec:*), Read
---

用 **spec-reviewer** 子代理审查变更 `${1:-nmc-log-inspector}` 的 specs。

把以下检查清单交给子代理，要求它逐项给出「通过 / 问题 + 修改建议」：

1. 每个 capability 都有 `specs/<cap>/spec.md`，且与 proposal 的 Capabilities 一一对应。
2. 每个 `### Requirement` 用 RFC 2119 关键词（SHALL/MUST/SHOULD/MAY），不用 should/may 当主语。
3. 每个 Scenario 用**恰好 4 个井号** `#### Scenario:`，含 GIVEN/WHEN/THEN。
4. 每个核心能力**至少 1 正常 + 1 异常**场景；覆盖边界（空文件、畸形行、`-` 字节、跨时区时间）。
5. 每个 Scenario 是否「可测」—— 能直接映射成一条表驱动用例。

最后跑 `openspec validate ${1:-nmc-log-inspector}` 贴出结果。不要直接改 specs，先给我清单。
