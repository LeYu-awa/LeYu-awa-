import argparse
import pexpect
import sys

parser = argparse.ArgumentParser()
parser.add_argument("--host", required=True)
parser.add_argument("--user", default="ubuntu")
parser.add_argument("--password", required=True)
parser.add_argument("--path", default="/home/ubuntu/erp")
args = parser.parse_args()

print(f"Connecting to {args.user}@{args.host}...")

try:
    child = pexpect.spawn(f'ssh {args.user}@{args.host}', encoding='utf-8', timeout=60)
    idx = child.expect(['password:', 'continue connecting (yes/no)?', pexpect.EOF, pexpect.TIMEOUT])
    if idx == 1:
        child.sendline('yes')
        child.expect('password:')
        idx = 0

    if idx == 0:
        child.sendline(args.password)

    print("Sending password...")
    child.expect(['\$', '#'], timeout=30)
    print("Logged in successfully.")

    commands = [
        f"cd {args.path}",
        "sudo docker compose pull",
        "sudo docker compose up -d",
        "sudo docker image prune -f"
    ]

    for cmd in commands:
        print(f"Executing: {cmd}")
        child.sendline(cmd)
        try:
            while True:
                idx = child.expect(['password for', '\$', '#'], timeout=300)
                if idx == 0:
                    child.sendline(args.password)
                else:
                    print(child.before.strip())
                    break
        except pexpect.TIMEOUT:
            print(f"Timeout waiting for command: {cmd}")
            print(child.before)

    child.sendline("exit")
    child.close()

except Exception as e:
    print(f"Error: {e}")
    sys.exit(1)
