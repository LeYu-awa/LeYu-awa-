import subprocess
import sys


if __name__ == "__main__":
    command = [sys.executable, "scripts/ops.py", "fix-nginx", *sys.argv[1:]]
    raise SystemExit(subprocess.call(command))
