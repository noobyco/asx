"""Isolated CLI and interactive shell tests. No network or AWS account required."""

import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

BIN = Path(sys.argv.pop(1) if len(sys.argv) > 1 else "./asx").resolve()
AWS = """#!/usr/bin/env python3
import configparser, json, os, sys
args = sys.argv[1:]
with open(os.environ["CALLS"],"a") as f: print(" ".join(args),file=f)
if args == ["--version"]:
    print("aws-cli/"+os.environ.get("GEN","2")+".46.1")
elif args == ["configure","list-profiles"]:
    print("native")
elif args[:2] == ["configure","get"]:
    cfg=configparser.RawConfigParser()
    cfg.read(os.environ["AWS_CONFIG_FILE"])
    name=args[-1]
    url=cfg.get("profile "+name,"endpoint_url",fallback=None)
    if not url: sys.exit(1)
    print(url)
elif args[:2] == ["sts","get-caller-identity"]:
    name=args[args.index("--profile")+1]
    if name=="expired":
        print("DO_NOT_EMIT",file=sys.stderr)
        sys.exit(255)
    print(json.dumps(dict(Account="123456789012",Arn="arn:aws:sts::123456789012:assumed-role/Dev/session")))
elif args[:2] == ["sso","login"] or args[:2]==["configure","sso"]:
    pass
elif args[:2] == ["s3","ls"]:
    print(args[-1])
else:
    sys.exit(9)
"""


class CLI(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = root = Path(tmp.name)
        self.calls = root / "calls"
        (root / "aws").write_text(AWS)
        (root / "aws").chmod(0o700)
        self.env = {
            "HOME": str(root),
            "XDG_CONFIG_HOME": str(root / "xdg"),
            "AWS_CONFIG_FILE": str(root / "config"),
            "AWS_SHARED_CREDENTIALS_FILE": str(root / "keys"),
            "PATH": str(root) + os.pathsep + os.environ["PATH"],
            "CALLS": str(self.calls),
            "SHELL": "/bin/bash",
            "TERM": "xterm",
            "NO_COLOR": "1",
        }
        (root / "config").write_text("""[default]
region = us-west-1
[profile work]
region = ap-south-1
[profile prod]
region = us-east-1
[profile list]
[profile expired]
[profile sso]
sso_session = demo
[sso-session demo]
sso_region = ap-south-1
[profile other]
services = overrides
[services overrides]
s3 =
  endpoint_url = http://localhost:1
""")
        (root / "keys").write_text(
            "[work]\naws_secret_access_key = DO_NOT_EMIT\n[extra]\n"
        )

    def call(self, *args, data="", ok=True, **env):
        p = subprocess.run(
            [BIN, *args],
            check=False,
            env=self.env | env,
            cwd=self.home,
            text=True,
            capture_output=True,
            input=data,
            timeout=15,
        )
        self.assertNotIn("DO_NOT_EMIT", p.stdout + p.stderr)
        self.assertEqual(p.returncode == 0, ok, (args, p.stdout, p.stderr))
        return p.stdout if ok else p.stderr

    def test_discovery_preferences(self):
        old = self.call("list", GEN="1")
        self.assertNotIn("native", old)
        self.assertNotIn("overrides", old)
        self.assertNotIn("demo", old)
        self.assertEqual(old.count("work"), 1)
        self.assertIn("extra", old)
        self.assertIn("native", self.call("list"))
        self.call("default", "work")
        self.call("protect", "work", "on")
        self.call("color", "work", "#FF9500")
        self.call("prompt", "on")
        table = self.call("list", AWS_PROFILE="work")
        self.assertIn("Active Default Protected", table)
        self.assertIn("#FF9500", table)
        self.assertNotIn("\x1b", table)
        self.calls.unlink()
        self.assertEqual(
            self.call("__prompt", AWS_PROFILE="work"), "[PROD work unverified] "
        )
        self.call("project", "work")
        self.assertIn("try asx use work", self.call("__prompt"))
        self.call("project", "off")
        self.assertFalse(self.calls.exists())
        self.assertNotIn("DO_NOT_EMIT", (self.home / "xdg/asx/config.toml").read_text())

    def test_checks(self):
        self.call("expect", "work", "123456789012")
        result = self.call("__select", "use", "work", GEN="1")
        self.assertRegex(result, r"^work:[a-f0-9]{64}\n$")
        self.assertIn(
            "Verified at selection",
            self.call(
                "status", AWS_PROFILE="work", ASX_VERIFIED=result.strip().split(":")[1]
            ),
        )
        self.call("expect", "work", "999999999999")
        self.call("protect", "prod", "on")
        self.assertIn(
            "Unchanged selection: prod (PROTECTED)",
            self.call("__select", "use", "work", AWS_PROFILE="prod", ok=False),
        )
        self.assertIn("expired", self.call("__select", "use", "expired", ok=False))
        self.call("default", "prod")
        for mode in ["startup", "reset"]:
            self.assertIn("confirmation", self.call("__select", mode, ok=False))
        self.calls.unlink()
        self.assertEqual("", self.call("__select", "startup", AWS_PROFILE="work"))
        self.assertFalse(self.calls.exists())
        for k in [
            "AWS_ENDPOINT_URL",
            "AWS_ENDPOINT_URL_S3",
            "AWS_DEFAULT_PROFILE",
            "AWS_REGION",
            "AWS_SESSION_TOKEN",
            "AWS_ACCESS_KEY_ID",
            "AWS_SECRET_ACCESS_KEY",
            "AWS_IGNORE_CONFIGURED_ENDPOINT_URLS",
        ]:
            self.assertIn(
                k, self.call("__select", "use", "work", ok=False, **{k: "DO_NOT_EMIT"})
            )
        self.assertIn("services", self.call("__select", "use", "other", ok=False))
        self.assertNotIn("sts get-caller-identity", self.calls.read_text())
        self.call("login", "sso", GEN="1", ok=False)
        self.call("login", "sso")
        self.assertIn("sso login --profile sso", self.calls.read_text())
        self.call("add", "team", data="sso\n")
        self.assertIn("configure sso --profile team", self.calls.read_text())
        (self.home / "config").write_text("[profile work]\n")
        self.assertIn("missing", self.call("__select", "startup", ok=False))

    def test_setup(self):
        rc = self.home / ".bashrc"
        original = "export KEEP=1\nPS1='original'\nalias asx=other\n"
        rc.write_text(original)
        (self.home / "keys").unlink()
        (self.home / "config").unlink()
        output = self.call(
            "init",
            "--shell",
            "bash",
            GEN="1",
            data="floci\nfloci\n\n\ngreen\nn\ny\n\ny\nn\n",
        )
        self.assertIn("AWS Switch Exchange", output)
        self.assertIn("Amazon Web Services Command Line Interface", output)
        self.assertIn("function asxctl", rc.read_text())
        self.assertEqual("floci\n", self.call("default"))
        self.call("init", "--shell", "bash", GEN="1", data="n\n\n\nn\n\ny\nn\n")
        self.assertEqual(1, rc.read_text().count("# >>> asx >>>"))
        self.assertTrue(rc.read_text().startswith(original))
        self.call("remove", "--shell", "bash")
        self.assertEqual(rc.read_text(), original)
        self.assertIn("[floci]", (self.home / "keys").read_text())
        self.assertTrue(list(self.home.glob("*.bak")))
        for backup in self.home.glob("*.bak"):
            self.assertEqual(backup.stat().st_mode & 0o777, 0o600)

    def test_sessions(self):
        self.call("default", "work")
        self.call("prompt", "on")
        for shell in ["bash", "zsh", "fish"]:
            if not shutil.which(shell):
                continue
            with self.subTest(shell=shell):
                script = self.home / "hook"
                script.write_text(self.call("shell", shell))
                args = {
                    "bash": ["--noprofile", "--norc"],
                    "zsh": ["-f"],
                    "fish": ["--no-config"],
                }[shell]

                def session(body="", interactive=True, shell=shell, args=args, **env):
                    code = "source ./hook; " + body + 'echo "current=$AWS_PROFILE"'
                    p = subprocess.run(
                        [shell, *args, "-ic" if interactive else "-c", code],
                        check=False,
                        cwd=self.home,
                        env=self.env | env,
                        text=True,
                        capture_output=True,
                        timeout=15,
                    )
                    self.assertEqual(p.returncode, 0, p.stderr)
                    return p.stdout

                self.call("default", "work")
                self.assertIn("current=work", session("asx default list; "))
                self.assertIn("current=list", session())
                self.assertIn("current=work", session(AWS_PROFILE="work"))
                self.assertIn("current=list", session("asx work; asx reset; "))
                self.assertIn(
                    "current=list",
                    session(
                        "asx work; asx use list; aws s3 ls --profile work; asx expired; "
                    ),
                )
                self.assertIn("current=\n", session(interactive=False))
                self.assertIn(
                    "current=work",
                    session("asx '$(touch INJECTED)'; ", AWS_PROFILE="work"),
                )
                self.assertFalse((self.home / "INJECTED").exists())


if __name__ == "__main__":
    unittest.main(verbosity=2)
