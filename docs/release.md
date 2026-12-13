# Development and release

## Local checks

Use Go 1.26.12, Python 3.10+, Bash and a recent AWS CLI. Install Zsh, Fish and PowerShell 7 to exercise all integrations. The terminal suite uses Python's pexpect package.

```sh
go vet ./...
go test -race ./...
go build .
python3 tests/integration.py ./asx
python3 tests/terminal.py ./asx
python3 tests/local.py ./asx
goreleaser check
goreleaser release --snapshot --clean
bash tests/release.sh
bash tests/install.sh
pwsh -File tests/install.ps1
```

The integration suite creates temporary homes with a stub CLI. The native routing test requires free loopback port 4566 and loopback DNS for localhost.floci.io. It starts its own HTTP fixture and uses isolated dummy credentials. Run it separately with CLI v1 and v2 first on PATH. CI exercises both. Real AWS sign-in and identity checks require a separate, authorized account test.

To check the terminal layout, run the built binary with test profiles in a wide window and a narrow split pane. Move the selection while the ASX header lights up, resize the pane, then press Escape. Check that the active, default and protected labels stay readable. Repeat with `NO_COLOR=1` for a static picker. Redirect `asx list` and `asx status` to check their plain text output.

## Releases

People install the latest published GitHub Release. The homepage at [noobyco.github.io/asx](https://noobyco.github.io/asx/) shows the install command. The [documentation page](https://noobyco.github.io/asx/docs.html) follows the version chosen in the header. On macOS and Linux, [install.sh](https://noobyco.github.io/asx/install.sh) checks `checksums.txt` and copies `asx` to `~/.local/bin/asx`. On Windows, [install.ps1](https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1) does the same for `asx.exe` and adds that folder to the user PATH. [v0.3.0](https://github.com/noobyco/asx/releases/tag/v0.3.0) is the current release.

A tag named `v*.*.*` runs the release workflow. GoReleaser builds amd64 and arm64 archives for Linux, macOS and Windows, plus Debian and RPM packages and `checksums.txt`. It leaves the GitHub Release as a draft. Follow the [release notes guide](../AGENTS.md#release-notes) to replace the generated commit list. Publish the draft after the asset names and checksums match the snapshot tests. The installer does not see drafts.

The next release is a new tag. Do not move a tag that was already published. When you cut it, add that tag's install notes in `docs/site.js` and refresh the homepage, documentation page, README, and this file.

Homebrew, Scoop and AUR manifests are generated only. `.goreleaser.yaml` sets `skip_upload: true`, and the workflow saves them as the `distribution-manifests` artifact. They are not install channels. macOS and Windows binaries are not signed.

The shell hook stores the absolute path of the `asx` binary. The curl installer overwrites `~/.local/bin/asx`, so an upgrade does not require `asx init` again. Keep AWS profiles, local preferences and backups out of the repository and release artifacts.
