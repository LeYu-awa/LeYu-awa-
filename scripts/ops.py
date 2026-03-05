import argparse
import pexpect
import sys


def ssh_login(host: str, user: str, password: str, timeout: int) -> pexpect.spawn:
    child = pexpect.spawn(f"ssh {user}@{host}", encoding="utf-8", timeout=timeout)
    idx = child.expect(["password:", "continue connecting (yes/no)?", pexpect.EOF, pexpect.TIMEOUT])
    if idx == 1:
        child.sendline("yes")
        child.expect("password:")
        idx = 0
    if idx == 0:
        child.sendline(password)
    child.expect([r"\$", "#"], timeout=timeout)
    return child


def run_command(child: pexpect.spawn, command: str, password: str, timeout: int) -> str:
    child.sendline(command)
    output = ""
    while True:
        idx = child.expect(["password for", r"\$", "#"], timeout=timeout)
        if idx == 0:
            child.sendline(password)
        else:
            output = child.before.strip()
            break
    return output


def cmd_check_server(args: argparse.Namespace) -> int:
    print(f"Connecting to {args.user}@{args.host}...")
    try:
        child = ssh_login(args.host, args.user, args.password, 30)
        print("Logged in.")
        print("\nExecuting: cat /etc/nginx/sites-enabled/erp")
        child.sendline("cat /etc/nginx/sites-enabled/erp")
        child.expect([r"\$", "#"], timeout=30)
        print(child.before.strip())
        child.sendline("exit")
        child.close()
        return 0
    except Exception as e:
        print(f"Error: {e}")
        return 1


def cmd_check_server_v2(args: argparse.Namespace) -> int:
    print(f"Connecting to {args.user}@{args.host}...")
    try:
        child = ssh_login(args.host, args.user, args.password, 30)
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
        return 0
    except Exception as e:
        print(f"Error: {e}")
        return 1


def cmd_fix_nginx(args: argparse.Namespace) -> int:
    print(f"Connecting to {args.user}@{args.host}...")
    try:
        child = ssh_login(args.host, args.user, args.password, 30)
        print("Logged in.")
        command_1 = "sudo sed -i 's|http://127.0.0.1:8080/;|http://127.0.0.1:8080;|g' /etc/nginx/sites-available/erp"
        print(f"Executing: {command_1}")
        run_command(child, command_1, args.password, 30)
        command_2 = "sudo nginx -t && sudo systemctl reload nginx"
        print(f"Executing: {command_2}")
        output = run_command(child, command_2, args.password, 30)
        print(output)
        print("Nginx reloaded.")
        child.sendline("exit")
        child.close()
        return 0
    except Exception as e:
        print(f"Error: {e}")
        return 1


def cmd_remote_deploy(args: argparse.Namespace) -> int:
    print(f"Connecting to {args.user}@{args.host}...")
    try:
        child = ssh_login(args.host, args.user, args.password, 60)
        print("Logged in successfully.")
        commands = [
            f"cd {args.path}",
            "sudo docker compose pull",
            "sudo docker compose up -d",
            "sudo docker image prune -f",
        ]
        for command in commands:
            print(f"Executing: {command}")
            output = run_command(child, command, args.password, 300)
            print(output)
        child.sendline("exit")
        child.close()
        return 0
    except Exception as e:
        print(f"Error: {e}")
        return 1


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser()
    sub = parser.add_subparsers(dest="command", required=True)

    def add_common(p: argparse.ArgumentParser) -> None:
        p.add_argument("--host", required=True)
        p.add_argument("--user", default="ubuntu")
        p.add_argument("--password", required=True)

    p_check = sub.add_parser("check-server")
    add_common(p_check)
    p_check.set_defaults(func=cmd_check_server)

    p_check_v2 = sub.add_parser("check-server-v2")
    add_common(p_check_v2)
    p_check_v2.set_defaults(func=cmd_check_server_v2)

    p_fix = sub.add_parser("fix-nginx")
    add_common(p_fix)
    p_fix.set_defaults(func=cmd_fix_nginx)

    p_deploy = sub.add_parser("remote-deploy")
    add_common(p_deploy)
    p_deploy.add_argument("--path", default="/home/ubuntu/erp")
    p_deploy.set_defaults(func=cmd_remote_deploy)
    return parser


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    return args.func(args)


if __name__ == "__main__":
    sys.exit(main())
