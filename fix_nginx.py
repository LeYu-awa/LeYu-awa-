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

    cmd = "sudo sed -i 's|http://127.0.0.1:8080/;|http://127.0.0.1:8080;|g' /etc/nginx/sites-available/erp"
    print(f"Executing: {cmd}")
    child.sendline(cmd)

    try:
        while True:
            idx = child.expect(['password for', '\$', '#'], timeout=30)
            if idx == 0:
                child.sendline(args.password)
            else:
                break
    except Exception:
        print(child.before)

    cmd = "sudo nginx -t && sudo systemctl reload nginx"
    print(f"Executing: {cmd}")
    child.sendline(cmd)

    while True:
        idx = child.expect(['password for', '\$', '#'], timeout=30)
        if idx == 0:
            child.sendline(args.password)
        else:
            print(child.before.strip())
            break

    print("Nginx reloaded.")

    child.sendline("exit")
    child.close()

except Exception as e:
    print(f"Error: {e}")
