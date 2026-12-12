"""Pseudo-terminal tests for the actual picker and confirmation, using the stub CLI."""

import shutil
import subprocess
import unittest

import integration as suite
import pexpect


class Terminal(unittest.TestCase):
    setUp = suite.CLI.setUp
    call = suite.CLI.call

    def spawn(self, *args, **extra):
        child = pexpect.spawn(
            str(args[0]),
            list(args[1:]),
            cwd=str(self.home),
            env=self.env | extra,
            encoding="utf-8",
            timeout=8,
            dimensions=(30, 110),
        )
        self.addCleanup(child.close, force=True)
        return child

    def test_picker(self):
        child = self.spawn(suite.BIN, "__select", "use", AWS_PROFILE="work")
        child.expect("Choose a profile")
        child.send("\x1b")
        child.expect("Unchanged selection: work")
        child.expect(pexpect.EOF)
        child = self.spawn(suite.BIN, "__select", "use", AWS_PROFILE="list")
        child.expect("Choose a profile")
        child.send("\x1b[A")
        child.send("\r")
        child.expect("extra:[a-f0-9]{64}")

    def test_color_picker_keeps_shell_output_clean(self):
        self.env.pop("NO_COLOR")
        child = self.spawn(
            "bash", "-c", '"$1" __select use > selection', "bash", str(suite.BIN),
            AWS_PROFILE="work", TERM="xterm-256color", COLORTERM="truecolor",
        )
        child.expect_exact("38;2;255;79;163m")
        child.expect_exact("Choose a profile")
        child.send("\r")
        child.expect(pexpect.EOF)
        self.assertRegex((self.home / "selection").read_text(), r"^work:[a-f0-9]{64}\n$")

    def test_terminal_and_redirected_output(self):
        self.env.pop("NO_COLOR")
        for command in ("list", "status", "--help"):
            self.assertNotIn("\x1b", self.call(command))
            child = self.spawn(suite.BIN, command)
            child.expect_exact("38;2;255;79;163m")
            child.expect(pexpect.EOF)
            for plain in ({"NO_COLOR": ""}, {"TERM": "dumb"}):
                child = self.spawn(suite.BIN, command, **plain)
                child.expect(pexpect.EOF)
                self.assertNotIn("\x1b", child.before)

    def test_protected(self):
        self.call("protect", "prod", "on")
        self.call("default", "prod")
        for action, answer, expected in [
            ("startup", "wrong", "Unchanged selection: default"),
            ("reset", "prod", "prod:[a-f0-9]{64}"),
        ]:
            child = self.spawn(suite.BIN, "__select", action)
            child.expect("Type prod")
            child.sendline(answer)
            child.expect(expected)

    def test_parallel_terminals(self):
        self.call("prompt", "on")
        self.call("default", "work")
        (self.home / ".bashrc").write_text(self.call("shell", "bash"))

        def start():
            child = self.spawn("bash", "--noprofile", "--norc", "-i")
            child.expect(r"[^\r\n]*[>$] ")
            child.sendline("PS1='ready> '; source .bashrc")
            return child

        first = start()
        first.expect_exact("[AWS work] ready> ")
        first.sendline("asx default list")
        first.expect_exact("[AWS work] ready> ")
        second = start()
        second.expect_exact("[AWS list] ready> ")
        second.sendline("aws s3 ls --profile work")
        second.expect_exact("[AWS list] ready> ")
        first.sendline("asx status")
        first.expect_exact("Profile: work")
        first.expect_exact("[AWS work] ready> ")
        first.sendline("asx reset")
        first.expect_exact("[AWS list] ready> ")
        first.sendline("asx work")
        first.expect_exact("[AWS work] ready> ")
        second.sendline("asx status")
        second.expect_exact("Profile: list")

    def test_colored_prompt(self):
        self.call("prompt", "on")
        self.call("color", "work", "#FF9500")
        self.env.pop("NO_COLOR")
        child = self.spawn(suite.BIN, "__prompt", "bash", AWS_PROFILE="work")
        child.expect_exact("\\[\x1b[38;2;255;149;0m\\][AWS work unverified]")

    def test_bash_prompt(self):
        self.call("prompt", "on")
        self.call("color", "work", "blue")
        (self.home / "hook").write_text(self.call("shell", "bash"))
        child = self.spawn(
            "bash", "--norc", "--noprofile", "-i", PS1="original> ", AWS_PROFILE="work"
        )
        child.expect_exact("original> ")
        child.sendline("source ./hook")
        child.expect_exact("[AWS work unverified] original> ")
        child.sendline("asx work")
        child.expect_exact("[AWS work] original> ")
        child.sendline("asx expired")
        child.expect_exact("Unchanged selection: work")
        child.expect_exact("[AWS work] original> ")

    @unittest.skipUnless(shutil.which("pwsh"), "PowerShell unavailable")
    def test_powershell(self):
        self.call("default", "work")
        (self.home / "hook.ps1").write_text(self.call("shell", "pwsh"))
        rc = self.home / "xdg/powershell/Microsoft.PowerShell_profile.ps1"
        rc.parent.mkdir(parents=True, exist_ok=True)
        rc.write_text(""". ./hook.ps1
Write-Host "first=$env:AWS_PROFILE"
asx use list
asx expired
Write-Host "second=$env:AWS_PROFILE"
asx reset
Write-Host "third=$env:AWS_PROFILE"
exit
""")
        child = self.spawn("pwsh", "-NoLogo", TERM="dumb")
        for text in ("first=work", "second=list", "third=work"):
            while child.expect_exact([text, "\x1b[6n"]) == 1:
                child.send("\x1b[1;1R")
        child.close(force=True)
        p = subprocess.run(
            ["pwsh", "-NoProfile", "-NoLogo"],
            cwd=self.home,
            env=self.env,
            capture_output=True,
            text=True,
            input='. ./hook.ps1\nWrite-Host "selected=$env:AWS_PROFILE"\nexit\n',
            check=True,
            timeout=15,
        )
        self.assertNotIn("selected=work", p.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
