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

    child.sendline("cat /etc/nginx/sites-enabled/erp")

    child.readline()

    output = ""
    while True:
        try:
            line = child.readline()
            if line.strip().endswith("$") or line.strip().endswith("#"):
                break
            output += line
        except pexpect.TIMEOUT:
            break

    print(output)

    child.sendline("exit")
    child.close()

except Exception as e:
    print(f"Error: {e}")
