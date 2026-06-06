#!/usr/bin/env python3
"""PostToolUse hook: 保存/编辑 .go 文件后自动 gofmt -w + go vet 该包。

读取 stdin 上的 Claude Code 工具事件 JSON，取 tool_input.file_path。
仅对 .go 文件生效；建议性 (advisory)，始终 exit 0，不阻断会话。
"""
import json
import os
import subprocess
import sys


def main() -> int:
    try:
        event = json.load(sys.stdin)
    except Exception:
        return 0

    path = (event.get("tool_input") or {}).get("file_path", "")
    if not path or not path.endswith(".go") or not os.path.isfile(path):
        return 0

    # 1) 格式化该文件
    fmt = subprocess.run(["gofmt", "-w", path], capture_output=True, text=True)
    if fmt.returncode != 0:
        print(f"[hook] gofmt 失败: {fmt.stderr.strip()}", file=sys.stderr)

    # 2) vet 该文件所在的包目录
    pkg_dir = os.path.dirname(path) or "."
    vet = subprocess.run(
        ["go", "vet", "./" + os.path.relpath(pkg_dir).replace(os.sep, "/")],
        capture_output=True, text=True,
        cwd=os.environ.get("CLAUDE_PROJECT_DIR") or None,
    )
    if vet.returncode != 0 and vet.stderr.strip():
        # 仅提示，不阻断；让 AI 看到 vet 反馈
        print(f"[hook] go vet 提示 ({pkg_dir}):\n{vet.stderr.strip()}", file=sys.stderr)
    else:
        print(f"[hook] gofmt+vet 已处理 {os.path.basename(path)}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
