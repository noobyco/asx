# Development and distribution

## Local checks

Use Go 1.26+, Python 3.10+, Bash and a recent AWS CLI. Install Zsh, Fish and PowerShell 7 to exercise all integrations. The terminal suite uses Python's pexpect package.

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
```

The integration suite creates temporary homes with a stub CLI. The native routing test requires free loopback port 4566 and loopback DNS for localhost.floci.io. It starts its own HTTP fixture and uses isolated dummy credentials. Run it separately with CLI v1 and v2 first on PATH. CI exercises both. Real AWS sign-in and identity checks require a separate, authorized account test.

## Release checklist

1. Confirm repository ownership, package names, trademark availability and license before publication. The module and manifest templates assume `github.com/noobyco/asx`. Update all coordinates together if needed.
2. Validate the static guide by opening `docs/index.html`. To publish the guide, serve the docs directory through GitHub Pages. The demo is self-contained.
3. After review, push a semantic version tag such as `v1.0.0`. CI runs the tests and GoReleaser creates a draft GitHub release with six archives, Debian and RPM packages and SHA-256 checksums. Verify on clean Linux, macOS and Windows hosts, including upgrades, repeated setup, hook removal, prompt recovery and native AWS profile retention.
4. Inspect the draft, validate checksums and publish only after approval. A published module can then be installed with `go install github.com/noobyco/asx@latest`.
5. Download the workflow's distribution-manifests artifact. Upload to package channels is disabled. Review URLs and hashes against the published release before promoting the following files.

| Channel | Generated artifact | Verification |
| --- | --- | --- |
| Homebrew | Homebrew tap under `Casks/asx.rb` | Install, upgrade and uninstall the cask on both architectures |
| Scoop | Bucket manifest `asx.json` | Install, update and uninstall through a test bucket |
| Arch AUR | Rename `asx-bin.pkgbuild` to `PKGBUILD` and `asx-bin.srcinfo` to `.SRCINFO` | Build in a clean chroot, inspect contents and exercise the package lifecycle |
| Debian / RPM | GitHub release files for amd64 and arm64 | Verify checksums, inspect and exercise install, upgrade and removal in clean VMs |

Never distribute private backups, preferences or AWS files. Snapshot URLs are placeholders. Do not submit snapshot manifests to package registries.
