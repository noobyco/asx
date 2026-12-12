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
bash tests/install.sh
```

The integration suite creates temporary homes with a stub CLI. The native routing test requires free loopback port 4566 and loopback DNS for localhost.floci.io. It starts its own HTTP fixture and uses isolated dummy credentials. Run it separately with CLI v1 and v2 first on PATH. CI exercises both. Real AWS sign-in and identity checks require a separate, authorized account test.

## Distribution rollout

Use a single version tag and GitHub Release as the source for every channel. The current GoReleaser workflow builds amd64 and arm64 binaries for Linux, macOS and Windows, plus Debian and RPM packages, SHA-256 checksums and package manifests. It stages a draft release and leaves package-channel uploads disabled.

### 1. Publish downloadable packages

- Before changing repository visibility, review package-name availability, Git author email privacy and the release credentials. Keep AWS profiles, local preferences and backups out of the repository and artifacts.
- Run a snapshot build and the native smoke tests below. Once the release is ready for review, push a version tag such as `v0.1.0` to generate the draft. Verify the files and checksums before publishing.
- Offer tarballs on macOS and Linux, ZIP files on Windows, and direct Debian and RPM installation through `apt install ./<package>.deb` or `dnf install ./<package>.rpm`. A public module also enables `go install github.com/noobyco/asx@<version>`.
- Publish the GitHub Release when the draft looks right. `https://noobyco.github.io/asx/install.sh` installs the latest published release into `~/.local/bin/asx` and checks `checksums.txt` before it replaces the binary. A draft release is not downloadable, so the curl command fails until the release is public.
- Evaluate Developer ID signing and notarization on macOS and Authenticode signing on Windows. Test downloaded artifacts with normal OS security settings before advertising either channel.

### 2. Add package managers

| Platform | Channel | Work to ship |
| --- | --- | --- |
| macOS | Homebrew | Create `noobyco/homebrew-tap`, review the generated `Casks/asx.rb`, then publish it after the matching assets are public. Target command: `brew install --cask noobyco/tap/asx`. See [GoReleaser Homebrew casks](https://www.goreleaser.com/customization/publish/homebrew_casks/). |
| Windows | Scoop | Create `noobyco/scoop-bucket`, review the generated `asx.json`, and test install and update via a test bucket before promoting it. |
| Arch Linux | AUR | Confirm `asx-bin` is available. Review the generated `PKGBUILD` and `.SRCINFO`, validate the package in a clean Arch build environment, then submit it. |
| Windows | WinGet | Follow Scoop with a portable ZIP manifest pointing to the same release assets. Validate locally and submit it to the community catalog. See [Microsoft's submission guide](https://learn.microsoft.com/en-us/windows/package-manager/package/repository). |
| Debian and RPM distributions | APT and DNF repositories | Start with the downloadable packages. Add signed APT and RPM repositories if users need automatic updates through their system package manager. |

### 3. Test the installed CLI before promoting each channel

1. On macOS Intel and Apple Silicon, Windows x64 and ARM64, and representative Linux distributions, install the package and check `asx --version` and `asx help`.
2. Run `asx init` in an isolated home, reopen the shell, then verify profile switching, cancellation and prompt recovery. Use dummy profiles and a loopback emulator.
3. Upgrade from the previous release and open a fresh shell without rerunning setup. The hook currently stores an absolute executable path. If a package manager removes a versioned install directory during upgrade, make the hook use a stable executable path before promoting that channel.
4. Run `asx remove` before uninstalling the package. Verify that the shell starts cleanly and AWS profiles are retained.
5. Compare manifest URLs and hashes against the published release. Download the workflow's distribution-manifests artifact for promotion. Snapshot URLs are placeholders.

Keep the first package promotions manual. After two releases, automate the channels whose install, upgrade and removal checks are repeatable. Give each publishing job access only to its destination repository.
