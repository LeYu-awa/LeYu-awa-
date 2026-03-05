import argparse
import pexpect

parser = argparse.ArgumentParser()
parser.add_argument("--host", required=True)
parser.add_argument("--user", default="ubuntu")
parser.add_argument("--password", required=True)
args = parser.parse_args()

print(f"Connecting to {args.user}@{args.host}...")

try:
    child = pexpect.spawn(f'ssh {args.user}@{args.host}', encoding='utf-8', timeout=30)

    idx = child.expect(['password:', 'continue connecting (yes/no)?', pexpect.EOF, pexpect.TIMEOUT])
    if idx == 1:
        child.sendline('yes')
        child.expect('password:')
    if idx == 0 or idx == 1:
        child.sendline(args.password)

    child.expect(['\$', '#'], timeout=30)
    print("Logged in.")

    commands = [
        "cat /etc/nginx/sites-enabled/erp"
    ]

    for cmd in commands:
        print(f"\nExecuting: {cmd}")
        child.sendline(cmd)
        try:
            idx = child.expect(['\$', '#'], timeout=30)
            print(child.before.strip())
        except Exception:
            print(child.before.strip())

    child.sendline("exit")
    child.close()

except Exception as e:
    print(f"Error: {e}")
