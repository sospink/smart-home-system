#!/usr/bin/env python3
"""开发环境后台启动器。

用于把前端或后端进程放到独立 session 中运行，避免 shell 退出后子进程被一并回收。
"""

from __future__ import annotations

import os
import subprocess
import sys
from pathlib import Path


def main() -> int:
    if len(sys.argv) < 5:
        print("用法：dev-launch.py <pid文件> <日志文件> <工作目录> <命令...>", file=sys.stderr)
        return 1

    pid_file = Path(sys.argv[1])
    log_file = Path(sys.argv[2])
    workdir = Path(sys.argv[3])
    command = sys.argv[4:]

    pid_file.parent.mkdir(parents=True, exist_ok=True)
    log_file.parent.mkdir(parents=True, exist_ok=True)

    with log_file.open("ab") as log_handle, open(os.devnull, "rb") as stdin_handle:
        process = subprocess.Popen(
            command,
            cwd=str(workdir),
            stdin=stdin_handle,
            stdout=log_handle,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )

    pid_file.write_text(f"{process.pid}\n", encoding="utf-8")
    print(process.pid)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
