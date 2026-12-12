# ASX — AWS Switch Exchange

ASX gives each interactive terminal its own AWS CLI profile. Switch from Floci to a work account, check the account ID and role, then keep using ordinary `aws` commands.

```console
[LOCAL floci] $ asx work
work → AWS · ap-south-1
Account 123456789012 · assumed-role/Dev/session
[AWS work] $ aws s3 ls
[AWS work] $ asx reset
floci → Local Floci http://localhost.floci.io:4566 · us-east-1
[LOCAL floci] $
```

[Try the interactive demo](docs/index.html) by opening the file in a browser. It uses fictional profiles and makes no network requests.

## Install from this checkout

Use Go 1.26 or later and a recent AWS CLI v1 or v2. AWS IAM Identity Center setup and login require v2. Supported shells are Bash, Zsh, Fish and PowerShell 7.

```sh
go build -o asx .
./asx list
./asx status
```

On Unix, check `type -a asx` before installing. Choose an unused path on your PATH, for example `~/.local/bin/asx`. The following command refuses to replace an existing file.

```sh
mkdir -p "$HOME/.local/bin"
cp -n ./asx "$HOME/.local/bin/asx"
```

If that path is taken, install under a free name and run the new binary with `init --name asxctl`. On Windows, build with `go build -o asx.exe .`, put the executable in a stable directory, and run `.\asx.exe init --shell pwsh`. For redirected Documents folders pass `--rc "$PROFILE"`.

**Existing global Floci exports** should be migrated before setup. See [Migration and rollback](#migration-and-rollback).

## First run

1. Run `asx init` from your interactive shell. Review the AWS CLI version, detected shell, profile list and environment overrides. Use `--shell bash|zsh|fish|pwsh` or `--rc PATH` to override detection.
2. Reuse a profile or add one. The AWS and SSO options open the native AWS configuration wizard. The emulator presets write dedicated test credentials and a profile-specific endpoint. Custom HTTP(S) origins require explicit trust.
3. Choose a startup profile with the arrow keys and Enter. Choose colors, protection, optional account IDs and the prompt indicator.
4. Review the generated hook and removal command. Installation requires consent. Open a new interactive terminal after accepting. Run `asx status` to confirm the selection.

The hook stores an absolute binary path. Re-run setup after moving the executable. To manage your startup file yourself, inspect `asx shell bash` or the corresponding command for your shell. Use `asx init --rc PATH` with a regular file if your startup file is symlinked.

## Daily commands

| Command | Result |
| --- | --- |
| `asx` | Pick with arrows or j/k, Enter to select, Escape or q to cancel |
| `asx work` or `asx use list` | Switch in this terminal, including names reserved for commands |
| `asx list` / `asx status` | Inspect profiles, independent markers, region, destination and verification |
| `asx default` / `asx default floci` | Print or save the startup preference separately from AWS's native default |
| `asx reset` | Check and switch to the saved profile |
| `asx check work` | Run a read-only identity or endpoint check without switching |
| `asx add NAME` | Add AWS, SSO, Floci, LocalStack or a custom emulator |
| `asx login work` | Start a native v2 SSO login. Retry the switch after signing in |
| `asx protect production on` | Require typing the profile name at switch, reset and startup |
| `asx expect work 123456789012` | Reject a different STS account. Use `off` to clear |
| `asx prompt on` / `asx label work DEV` | Show a selection indicator or set a short label. Both accept `off` |
| `asx color work blue` / `asx color work '#FF9500'` | Set an ANSI name or 6-digit hex color |
| `asx project work` | Trust this directory and suggest work here and below. Use `off` to forget it |
| `asx trust NAME` | Confirm a changed emulator origin after inspecting it |
| `asx help` | Show commands and troubleshooting |

Use letters, digits, underscores, dots, plus, hyphen or @ in profile names and labels. Start with a letter, digit or underscore. Named colors are black, red, green, yellow, blue, magenta, cyan and white. Set `NO_COLOR` to keep plain labels. The prompt reads only local files. Project suggestions come exclusively from your preferences and never trigger a switch.

## What a switch checks

- ASX checks [shared AWS files](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html), including `AWS_CONFIG_FILE` and `AWS_SHARED_CREDENTIALS_FILE`. AWS CLI v2 also supplies native profile names. The selected profile lives in `AWS_PROFILE` and the shell keeps a verification stamp in `ASX_VERIFIED`. Explicitly inherited selections take precedence over startup. Noninteractive shells skip the hook.
- Global credentials, session, region, profile and [endpoint overrides](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-endpoints.html) can alter the effective destination. ASX blocks conflicting switches, including profiles with service-specific mappings, and reports setting names. Review the source of each export. ASX leaves your variables alone.
- For AWS, ASX displays the destination and calls STS with the candidate profile. A failed check, account mismatch, missing profile or cancelled confirmation leaves the old selection in place. Verification records a successful check at selection time. Sessions can expire later.
- Emulator profiles require dummy credentials and an HTTP(S) origin. ASX rejects additional identity sources, checks the CLI endpoint and probes it with a two-second timeout, without following redirects or retrying against AWS. An HTTP authentication error can still establish reachability. No emulator service operations run during routine switching.
- Protection covers switches through ASX. IAM permissions, explicit flags, other SDKs and direct AWS commands remain independent. For example, `aws s3 ls --profile personal` leaves the shell selection intact. Only use trusted AWS config files, including any native credential helpers.

Preferences live in `$XDG_CONFIG_HOME/asx/config.toml` or `~/.config/asx/config.toml`. ASX stores colors, labels, startup profile, protection, expected IDs, endpoint trust fingerprints and directory mappings. Credentials and SSO caches stay with AWS.

## Migration and rollback

`asx migrate` handles four simple exports dedicated to Floci in `~/.bashrc`. It recognizes the original `http://localhost.floci.io:4566` endpoint and `us-east-1` region. Start Floci first. Review the paths and confirm only if the two credential exports are also for Floci. The command refuses an existing floci profile. It stages new dummy credentials, verifies the endpoint and checks local S3, EC2 and STS. Only then does it back up existing files and remove the four exports. Start a fresh login session free of inherited overrides and run `asx init`.

Existing files changed by setup or migration receive private timestamped `.asx-*.bak` siblings. To roll back, close affected shells, compare changes privately and restore the corresponding backups of the startup file and both shared AWS files. For files created during migration, remove only the new floci sections. Preserve subsequent edits. Treat backups as sensitive.

## Troubleshooting and uninstall

- **Selection stays unchanged.** Use `type asx` or `Get-Command asx` to check that you have a function. A standalone binary cannot change its parent shell. Review `asx status` for conflicts.
- **Expired credentials.** Run `asx login NAME` for [SSO](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html) or renew your credentials through AWS tooling. Retry `asx check NAME`.
- **Endpoint offline.** Start your emulator and retry. Check the profile URL, local DNS and CLI version. Existing custom profiles must have dedicated dummy keys. Use a fresh name with `asx add` to avoid overwriting credentials.
- **Uninstall.** Run `asx remove --shell bash` with the same shell and optional `--rc` used during setup. Restart the shell, then remove the installed executable. Delete the ASX preferences only if you want to discard them. AWS profiles are preserved.

See [testing and release instructions](docs/release.md) and the [original plan](PLAN.md). This is a local development build. No public package channels have been announced.
