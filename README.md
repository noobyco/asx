# ASX — AWS Switch Exchange

Switch between AWS accounts and local emulators from your terminal. Each shell can use a different profile, and your usual `aws` commands follow that shell’s selection.

## Quick start

You’ll need a recent AWS CLI v1 or v2. ASX supports Bash, Zsh, Fish, and PowerShell 7. AWS IAM Identity Center (SSO) requires AWS CLI v2.

On macOS or Linux:

```sh
curl -fsSL https://noobyco.github.io/asx/install.sh | bash
```

Open a new terminal and run `asx init`. The installer puts the binary at `~/.local/bin/asx` and adds that directory to your PATH when it is missing.

On Windows, paste this into PowerShell. It downloads the latest release, checks the file, and puts `asx.exe` on your user PATH:

```powershell
powershell -c "irm https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1 | iex"
```

Open PowerShell 7 and run `asx init`. The installer works in Windows PowerShell. The prompt setup is written for PowerShell 7.

To build from a checkout instead, you need Go 1.26.12, the version in `go.mod`. On Unix, use `~/.local/bin` if it’s on your PATH and the `asx` name is free.

```sh
mkdir -p "$HOME/.local/bin"
go build -o ./asx .
cp -n ./asx "$HOME/.local/bin/asx"
asx init
```

On Windows, build with `go build -o asx.exe .` in the directory where you’ll keep the executable, then run `.\asx.exe init --shell pwsh --rc "$PROFILE"`.

During setup, reuse an AWS profile or add one, choose a startup profile, and review the shell hook before installing it. If you already export Floci settings globally in Bash, run `asx migrate` with Floci running before setup.

Open a new interactive terminal after installing the hook.

```sh
asx                 # Pick a profile with the arrow keys and Enter
asx status          # Confirm the account or emulator selected here
aws s3 ls
```

### Using the picker

Move with ↑ and ↓ or `k` and `j`. Press Enter to choose a profile or Esc to leave the current one in place. **Active** marks this terminal’s profile, **Default** marks the startup choice, and **Protected** means ASX will ask you to confirm.

When built from this checkout, ASX briefly lights up the header as the picker opens. You can move immediately. In a narrow terminal, the destination and region move below each profile name. Set `NO_COLOR=1` to turn off the colors and animation. Piping `asx list` or `asx status` keeps the plain text format.

## Add an AWS or local profile

Run `asx add <name>` and choose a profile type when prompted. The name is up to you.

| Type | What setup asks for |
| --- | --- |
| `aws` | AWS CLI prompts for your access key ID, secret access key, default region, and output format. AWS CLI saves the credentials in its shared credentials file. |
| `sso` | AWS CLI v2 guides you through IAM Identity Center sign-in and account and role selection. |
| `floci` | Choose a region for `http://localhost.floci.io:4566`. ASX supplies dummy credentials. |
| `localstack` | Choose a region for `http://localhost:4566`. ASX supplies dummy credentials. |
| `custom` | Enter an HTTP(S) endpoint, then choose a region. ASX supplies dummy credentials. Run `asx trust <name>` before switching to that endpoint. |

For example, run `asx add work`, choose `aws`, and answer each prompt in your terminal. Run `asx check work` to verify the profile without switching, or `asx use work` to verify and switch.

## Everyday commands

| Command | What it does |
| --- | --- |
| `asx` | Open the picker. Escape cancels. |
| `asx work` or `asx use work` | Switch to a profile in this terminal. Use `asx use` for names such as `list` that match commands. |
| `asx list` / `asx status` | List profiles or inspect the active profile and environment overrides. |
| `asx default floci` / `asx reset` | Save a startup profile for new terminals or switch this terminal back to it. |
| `asx check work` | Verify a profile without switching. |
| `asx login work` | Renew an SSO session with AWS CLI v2. |
| `asx prompt on` / `asx color work blue` | Show the active profile in your prompt and assign a color. |
| `asx label work prod` / `asx project work` | Set the prompt label, or suggest a profile for this directory. |
| `asx help` / `asx <command> --help` | See all commands and options. |

## Protect an AWS profile

```sh
asx protect production on
asx expect production 123456789012
```

Replace the example ID with your AWS account ID. ASX asks for confirmation before activating protected profiles, including on startup or reset. When an identity or endpoint check fails, the current profile stays selected. Explicit AWS CLI flags such as `--profile` still apply to individual commands.

## Troubleshooting and removal

- **A switch is blocked.** Run `asx status` and review any reported AWS environment overrides. If the shell hook is missing, rerun `asx init` and open a new terminal.
- **The emulator is offline.** Start it and retry `asx check <profile>`. Emulator checks use the configured endpoint and never fall back to AWS.
- **Remove ASX.** Run `asx remove` with the same `--shell` and `--rc` options used during setup, if any. Restart the shell and delete the binary. Your AWS profiles are preserved.
- **Roll back a Floci migration.** Compare the timestamped `.asx-*.bak` files with your current shell and AWS files before restoring them. Remove only the new Floci profile sections from files created during migration. The backups may contain credentials.

[Install](https://noobyco.github.io/asx/) · [Documentation](https://noobyco.github.io/asx/docs.html) · [Development and release](docs/release.md) · [MIT license](LICENSE)
