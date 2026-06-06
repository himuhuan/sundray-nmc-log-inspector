---
description: 新建一个 OpenSpec 变更并起草 proposal（注入本项目 NMC/Go 上下文）
argument-hint: <change-name> [一句话目标]
allowed-tools: Bash(openspec:*), Read, Write, Edit
---

为本项目新建一个 SDD 变更：`$1`。目标提示：$ARGUMENTS

步骤（逐步执行，每步停下来给我看结果）：

1. 运行 `openspec new change $1`（若已存在则跳过）。
2. 运行 `openspec instructions proposal --change $1` 取得官方模板。
3. 严格按 @AGENTS.md 的项目背景起草 `openspec/changes/$1/proposal.md`：
   - **Why / What Changes / Capabilities / Impact** 四段齐全。
   - 在 What Changes 后附「## 验收标准」：可勾选、可验证的条目。
   - 技术栈段必须说明「为什么选 Go 而非 C/C++」。
   - Capabilities 用 kebab-case，每个对应后续一个 `specs/<cap>/spec.md`。
4. 运行 `openspec validate $1` 检查（proposal 阶段允许 specs 缺失）。

**本阶段不要写任何 Go 代码。** 完成后告诉我下一步应跑 `/spec-review`。
