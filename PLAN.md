# ASX — AWS Switch Exchange

**A visual profile switcher for the AWS CLI**

Implementation is on the local `dev` branch. See [README.md](README.md) for current commands and [release instructions](docs/release.md) for publication steps. The original design follows.

ASX keeps the active AWS profile and destination visible in the terminal. A developer can run Floci locally in one tab, use a company AWS account in another, and keep using familiar commands such as `aws s3 ls` in both.

The project name is **ASX**. The executable and directory use lowercase `asx`. Detect command collisions during setup and offer an alternate shell name without overwriting existing tools. Check package and trademark availability before public release.

## Who it serves

- Developers moving between Floci, LocalStack, custom endpoints and AWS.
- Platform teams separating development, staging and production.
- Freelancers working across client accounts and learners experimenting locally.

The main benefit is seeing where a command will go before running it. AWS CLI already provides named profiles, per-profile endpoints, credential resolution and one-command overrides. ASX adds selection, visibility, checks and preferences around those features.

## First run

Open `asx init` with this introduction before asking for a profile. Show it once per setup session and keep routine switches quiet.

```text
ASX — AWS Switch Exchange
A profile switcher for the Amazon Web Services Command Line Interface (AWS CLI).

Switch between local emulators and AWS accounts.
```

Display the profile picker after discovery. If no profiles exist, offer guided setup first.

### Setup steps

1. Install the binary and run `asx init`.
2. Detect the AWS CLI version, current shell, existing profiles and conflicting environment variables. Report variable names and their source where known. Keep secret values hidden.
3. Offer to reuse existing profiles or guide the user through adding one. Offer local presets for Floci and LocalStack. A machine without an emulator should work equally well.
4. Let the user choose a startup profile, assign colors, mark protected accounts and opt into a prompt indicator.
5. Preview the shell integration and its removal instructions. Enable it only with consent. Repeating setup should leave exactly one hook. Preserve the existing prompt and unrelated settings.
6. Show the effective profile, region and destination. Offer a read-only identity or emulator check.

## Command reference

| Proposed command | Behavior |
| --- | --- |
| `asx` | Open the interactive selector. Arrow keys navigate, Enter selects and Escape cancels without changes. |
| `asx work` | Activate a named profile in this terminal. |
| `asx use <profile>` | Explicit selection, including names that match commands such as `list` or `default`. |
| `asx list` | Show profile, environment, region, color and independent active, default and protected markers. |
| `asx status` | Show effective profile, startup default, destination, region, overrides and verification status. |
| `asx default` | Print the saved startup profile. |
| `asx default floci` | Save Floci for new interactive terminals. Leave open shells unchanged. |
| `asx reset` | Return the current terminal to the saved default through the usual checks. |
| `asx color work blue` | Assign a named terminal color. |
| `asx color work '#FF9500'` | Assign a custom hex color. |
| `asx add <profile>` | Guide setup through native AWS CLI configuration or a local emulator preset. |
| `asx init` | Set up or review shell integration and preferences. |
| `asx help` | Explain usage, native AWS overrides and troubleshooting. |

### Example day

```bash
asx default floci
asx color floci green
asx color production red
asx reset
aws s3 ls
asx work
asx status
aws sts get-caller-identity
asx reset
```

In this example the next terminal opens on Floci. Switching to work leaves other terminals alone. A one-off `aws s3 ls --profile personal` still follows native AWS CLI rules and leaves the selected session profile unchanged.

## What the user sees

Example picker with fictional profiles and illustrative regions.

| Profile | Destination | Region | Color | State |
| --- | --- | --- | --- | --- |
| floci | Local Floci | us-east-1 | Green | Default |
| personal | AWS | ap-south-1 | Blue | |
| work | AWS | us-east-1 | Yellow | Active |
| production | AWS | us-east-1 | Red | Protected |

The optional prompt shows a short label such as `[LOCAL floci]`, `[AWS work]` or `[PROD production]` in the assigned color. Keep text labels visible with colors disabled, respect `NO_COLOR`, and use plain output when piped. Avoid network calls while rendering the prompt. Show an unverified label when appropriate.

## Switching and safety

- Keep the current selection in the shell through `AWS_PROFILE`. Save the startup preference separately from the native AWS `[default]` profile. Respect explicitly inherited profile selections and leave noninteractive shells alone.
- Resolve the candidate profile and check for conflicting endpoint, credential, session, region and profile variables before switching. Explain conflicts without exposing values. Never silently erase user-managed variables or claim success when an override still controls the destination.
- Store emulator URLs on the corresponding AWS profiles. Use separate dummy credentials for local services. Never reuse real credentials for a local preset. Require explicit trust before using a custom endpoint.
- Check emulator reachability with a short timeout. When offline, report the failure and keep the local destination selected if already active. Never retry against AWS. On a failed switch, clearly identify the unchanged active profile, especially when it is production.
- For real AWS, show the destination, then use `aws sts get-caller-identity` with the candidate profile to display account ID and role. Compare with the expected account ID when configured. Handle expired sessions, missing credentials and mismatches before applying the switch.
- Require confirmation for protected profiles, including reset and startup. A default must never bypass protection. If confirmation cannot be obtained, skip activation and explain the effective environment.
- Apply the switch only after checks pass. Cancellation and failure preserve the previous session. Avoid selecting a different account silently if a saved profile disappears.
- The prompt describes the shell selection. Explicit AWS command flags, service-specific endpoints and independent SDK settings can change the actual destination. Surface known overrides in status. Production confirmation covers switches only and cannot enforce IAM permissions or block direct AWS commands.
- Later, suggest project-specific profiles on entering a trusted directory. Require explicit selection and never run instructions supplied by a repository.

## Migration for the first development machine

At planning time, the machine used Bash and AWS CLI v1.46.1. Interactive Bash exported a global Floci endpoint, access key, secret key and region. No named profiles were found. Recheck before implementation.

1. Back up affected user files before approved changes. Keep backups private.
2. Move local settings into a dedicated `floci` profile with the existing endpoint `http://localhost.floci.io:4566` and region `us-east-1`. Keep credentials out of the plan, project and logs.
3. Remove only the superseded global Floci exports from the user's Bash configuration after verifying the replacement. Preserve Omarchy system files, unrelated shell settings and prompt styling.
4. Offer Floci as the initial default for this machine. Let each developer choose their own default.
5. Configure real accounts separately through AWS tooling. Verify endpoint resolution before making any approved live identity check. Test a fresh terminal and two independent sessions.
6. Provide rollback instructions for restoring the prior setup. Uninstalling ASX should preserve AWS profiles.

## Technical design

| Component | Proposed choice |
| --- | --- |
| Core | Go binary with Cobra for commands |
| Interactive interface | Bubble Tea and Lip Gloss |
| Preferences | TOML at `$XDG_CONFIG_HOME/asx/config.toml`, falling back to `~/.config/asx/config.toml` |
| AWS configuration | Native shared config and credentials files, respecting custom AWS file locations |
| Shell integration | Bash and Zsh first, Fish and PowerShell later |
| Release automation | GitHub Actions and GoReleaser |
| License | MIT proposed for public distribution |

A child process cannot change its parent shell. A small shell function will call the binary and apply validated selection data in the current shell. Keep the binary responsible for the picker, validation, status and preferences. Avoid evaluating arbitrary output or treating profile names as shell code.

Store only preferences such as the startup profile, colors, display labels, protection flags and expected account IDs. Delegate credentials, role assumption and SSO sessions to AWS tooling. Use native profile discovery when available. For CLI v1 installations lacking `aws configure list-profiles`, enumerate profile section names from both shared files, deduplicate them and exclude unrelated sections. Detect capabilities before offering SSO commands.

## Delivery roadmap

### v0.1 — Usable locally

- [x] Verify that interactive setup introduces both ASX and AWS CLI by their full names.
- [x] Support AWS CLI v1 and v2 discovery, selection, list, status, add, help and reset.
- [x] Add Bash and Zsh integration, per-terminal switching, persistent defaults and colors.
- [x] Add the picker, Floci and LocalStack presets, custom endpoints, conflict detection and offline handling.
- [x] Verify STS identity handling with a stub and test migration with rollback in isolated homes.
- [ ] Complete an approved live identity check and first-machine migration with Floci running.

### v0.2 — Daily use

- [x] Add optional colored prompt integration, protected account confirmation and expected account checks.
- [x] Add trusted project suggestions and Fish and PowerShell integration.
- [x] Test accessibility, startup behavior, cancellation and recovery from expired sessions.

### v1.0 — Public release

- [x] Implement AWS IAM Identity Center (SSO) configuration and login through CLI v2.
- [ ] Verify a live SSO session with an authorized account.
- [ ] Publish source, installation and uninstall guides, examples, troubleshooting, a demo and a documentation website.
- [x] Build versioned Linux, macOS and Windows snapshots with checksums for amd64 and arm64.
- [ ] Publish reviewed binaries on GitHub Releases.
- [ ] Add a Homebrew tap, Arch AUR package, Debian and RPM packages and a Scoop bucket. Offer Go installation from the published module.
- [x] Automate builds, snapshot checks and Linux archive lifecycle tests.
- [ ] Verify clean installs, upgrades and removal before announcing each channel.

## Acceptance tests

- Two terminals can use different accounts. Changing the saved default affects a new terminal and reset leaves other sessions untouched.
- A native one-command override works without changing the prompt selection. A stale global Floci override is detected before an AWS switch.
- Local S3, EC2 and STS resolve to the intended emulator. A stopped emulator generates zero fallback requests to AWS.
- Wrong account IDs, canceled production prompts and expired credentials leave the prior selection intact and visible.
- Profile colors survive restart. Labels remain readable without color. Shell startup and prompt rendering do not trigger repeated authentication.
- Test with isolated home directories, fake profiles, a stub AWS CLI and local endpoints before live checks. Confirm secret values never appear in output, logs, preferences or release artifacts.
- Verify both AWS CLI generations, clean installs, repeated setup, safe removal and recovery of the original shell configuration.

## AWS references

- [Named profiles and shared configuration](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html)
- [Endpoint configuration and precedence](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-endpoints.html)
- [AWS CLI v1 endpoint configuration](https://docs.aws.amazon.com/cli/v1/userguide/cli-configure-endpoints.html)
