# AGENTS.md

This file is the only project instruction source for coding agents. It follows [AGENTS.md](https://agents.md/), the plain-Markdown format stewarded by the Agentic AI Foundation. OpenAI Codex, Claude Code, Cursor, Grok, GitHub Copilot, and other agents that read `AGENTS.md` use this file.

Do not copy these instructions into a vendor directory or a second file such as `.cursor/rules`, `CLAUDE.md`, or `GEMINI.md`.

## Contribution workflow

New work starts on a feature branch cut from the latest `dev`. `main` changes only after an explicit confirmation.

1. Check out `dev` and pull `origin/dev`.
2. If `main` has commits that are not in `dev`, fast-forward or merge `main` into `dev` and push `dev` before branching. That sync does not add feature commits to `main`.
3. Create `feature/<short-name>` from `dev`.
4. Commit only on that feature branch. Do not commit on `dev` or `main`.
5. Push the feature branch and open a pull request into `dev`.
6. Merge `dev` into `main` only after the maintainer confirms. Do not open a pull request into `main`, push to `main`, or tag a release before that confirmation.

```sh
git checkout dev
git pull origin dev
git checkout -b feature/install-command
# edit and commit on the feature branch
git push -u origin HEAD
# open a pull request into dev
```
