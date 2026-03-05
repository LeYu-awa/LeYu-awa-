import subprocess
import sys


if __name__ == "__main__":
    command = [sys.executable, "scripts/ops.py", "check-server-v2", *sys.argv[1:]]
    raise SystemExit(subprocess.call(command))
