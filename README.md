# ASX — AWS Switch Exchange

**See which AWS account or local emulator your terminal is using before you run a command.**

> **Planning stage.** ASX is a proposed profile switcher for the Amazon Web Services Command Line Interface (AWS CLI). The commands and screens below preview the design. No build is available yet.

## One terminal for Floci, another for work

Keep your usual `aws` commands. Give each terminal its own profile and an optional colored prompt that names the destination.

```text
[LOCAL floci]  ~/api  $ aws s3 ls
[AWS work]     ~/api  $ aws s3 ls
```

Run `asx` to open the planned picker. Here, work is active in this terminal and Floci is the default for new ones.

```text
  Choose a profile

    floci         Local     us-east-1     Default
  › work          AWS       ap-south-1    Active
    production    AWS       us-east-1     Protected

  ↑ ↓  Move      Enter  Switch      Esc  Cancel
```

## Planned highlights

- **Catch a leftover local endpoint.** If a global `AWS_ENDPOINT_URL` still points to Floci when you select work, ASX will flag the conflict before applying the switch.
- **Check the account behind the name.** ASX will use AWS STS to verify the candidate identity. Save an expected account ID to reject mismatches and mark production profiles for confirmation.
- **Keep local work local.** If Floci or LocalStack is offline, ASX will report the failure and show which profile remains active. It will never retry a local check against AWS.
- **Make production unmistakable.** Pick a named color or hex value for each profile. Text labels such as `[PROD production]` will stay visible with color disabled.
- **Remember your default.** Change the profile for new terminals without interrupting work in open ones. Use `asx reset` to return the current terminal to that default.

## Native AWS CLI and planned ASX features

| Task | Native AWS CLI | ASX plan |
| --- | --- | --- |
| Choose a profile for one command | `aws s3 ls --profile work` | Keep the same command and leave the terminal selection unchanged |
| Switch a Bash session | `export AWS_PROFILE=work` | `asx work` with endpoint and identity checks |
| Find a profile | `aws configure list-profiles` in CLI v2 | Interactive picker or `asx list` with region, destination and status |
| Set a startup default | Configure the default profile or set `AWS_PROFILE` at shell startup | `asx default floci` saves a separate preference for new interactive shells |
| Use an emulator | Configure a profile endpoint or pass `--endpoint-url` | Guided Floci and LocalStack presets, custom endpoints and reachability checks |
| Verify identity | Run `aws sts get-caller-identity` | Check the candidate account before switching and confirm protected profiles |
| See the current selection | Inspect `aws configure list` or customize the shell prompt | `asx status` plus an optional color-coded prompt |

ASX will use [native AWS profiles](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html) and leave credentials with AWS tooling. The prompt will describe the shell selection. Explicit command options and [endpoint overrides](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-endpoints.html) can change where a request goes. Confirmation applies only to switches made through ASX.

## Proposed first run

```text
$ asx init
ASX — AWS Switch Exchange
A profile switcher for the Amazon Web Services Command Line Interface (AWS CLI).

Switch between local emulators and AWS accounts.
```

Setup will discover existing profiles, offer to add missing ones and preview shell integration before making changes. With the example profiles configured, a session could look like this.

```bash
asx default floci
asx color floci green
asx color work '#FF9500'
asx color production red
asx work
asx status
asx reset
```

See the [project plan](PLAN.md) for the command reference, AWS CLI v1 and v2 support, shell integrations, SSO, project-specific suggestions and release roadmap.
