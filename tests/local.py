"""Native CLI routing test. Requires a free loopback port 4566 and loopback Floci DNS."""

import http.server
import ipaddress
import os
import shutil
import socket
import subprocess
import sys
import tempfile
import threading
from pathlib import Path

BIN = Path(sys.argv[1]).resolve()
AWS = shutil.which("aws")
assert AWS
assert all(
    ipaddress.ip_address(addr[4][0]).is_loopback
    for addr in socket.getaddrinfo("localhost.floci.io", 4566)
)
requests = []


class Emulator(http.server.BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass

    def do_GET(self):
        self.rfile.read(int(self.headers.get("content-length", 0)))
        auth = self.headers.get("Authorization", "")
        if auth:
            assert "Credential=test/" in auth
            service = auth.split("/")[3]
            requests.append(service)
        else:
            service = "probe"
        xml = {
            "probe": "<OK/>",
            "s3": "<ListAllMyBucketsResult><Buckets/></ListAllMyBucketsResult>",
            "ec2": "<DescribeRegionsResponse><regionInfo/></DescribeRegionsResponse>",
            "sts": "<GetCallerIdentityResponse><GetCallerIdentityResult><Account>123456789012</Account></GetCallerIdentityResult></GetCallerIdentityResponse>",
        }[service].encode()
        self.send_response(200)
        self.send_header("Content-Type", "text/xml")
        self.send_header("Content-Length", str(len(xml)))
        self.end_headers()
        self.wfile.write(xml)

    do_POST = do_GET


with tempfile.TemporaryDirectory() as home:
    root = Path(home)
    env = {
        "HOME": home,
        "XDG_CONFIG_HOME": home + "/xdg",
        "PATH": os.environ["PATH"],
        "AWS_MAX_ATTEMPTS": "1",
        "AWS_EC2_METADATA_DISABLED": "true",
        "AWS_PAGER": "",
        "NO_PROXY": "localhost.floci.io,127.0.0.1,localhost",
        "HTTPS_PROXY": "http://127.0.0.1:1",
        "HTTP_PROXY": "http://127.0.0.1:1",
    }

    def run(*args, ok=True, data="", **extra):
        p = subprocess.run(
            args,
            check=False,
            env=env | extra,
            cwd=root,
            text=True,
            input=data,
            capture_output=True,
            timeout=25,
        )
        assert "DO_NOT_EMIT" not in p.stderr + p.stdout
        assert ok == (p.returncode == 0), (args, p.returncode, p.stderr)
        return p.stdout if ok else p.stderr

    print(run(AWS, "--version").strip())
    rc = root / ".bashrc"
    original = """export KEEP=1
export AWS_ENDPOINT_URL=http://localhost.floci.io:4566
export AWS_ACCESS_KEY_ID=DO_NOT_EMIT
export AWS_SECRET_ACCESS_KEY=DO_NOT_EMIT
export AWS_DEFAULT_REGION=us-east-1
PS1='keep'
"""
    rc.write_text(original)
    with http.server.HTTPServer(("127.0.0.1", 4566), Emulator) as server:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        run(BIN, "migrate", ok=False, data="n\n")
        assert rc.read_text() == original
        run(
            BIN,
            "migrate",
            data="y\n",
            AWS_ACCESS_KEY_ID="DO_NOT_EMIT",
            AWS_ENDPOINT_URL="DO_NOT_EMIT",
        )
        assert rc.read_text() == "export KEEP=1\nPS1='keep'\n"
        assert requests == ["s3", "ec2", "sts"], requests
        assert "floci" in run(BIN, "list")
        assert run(BIN, "__select", "use", "floci").startswith("floci:")
        for args in (
            ["s3", "ls"],
            ["ec2", "describe-regions"],
            ["sts", "get-caller-identity"],
        ):
            run(AWS, *args, AWS_PROFILE="floci")
        assert requests == ["s3", "ec2", "sts"] * 2, requests
        run(BIN, "add", "localstack", data="localstack\n\n")
        run(BIN, "check", "localstack")
        run(BIN, "add", "private", data="custom\nhttp://127.0.0.1:4566\ny\n\n")
        run(BIN, "check", "private")
        cfg = root / ".aws/config"
        cfg.write_text(cfg.read_text().replace("127.0.0.1:4566", "127.0.0.1:9999"))
        assert "trust" in run(BIN, "check", "private", ok=False)
        server.shutdown()
    assert "Unchanged selection: floci" in run(
        BIN, "__select", "use", "floci", AWS_PROFILE="floci", ok=False
    )
    backup = next(root.glob(".bashrc.asx-*.bak"))
    assert backup.stat().st_mode & 0o777 == 0o600
    shutil.copyfile(backup, rc)
    assert rc.read_text() == original
    print(
        "Passed migration, native S3/EC2/STS routing, local and custom checks, offline failure and rollback."
    )
