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

## Release notes

When a release is created, replace the generated commit list with notes a non-programmer can follow. Cover only what is in that release: the commits reachable from its tag, not later work on `dev` or `main`.

Write what a person can do and how they install it. Name the accounts, shells, and downloads in ordinary words. Leave out commit hashes, pull request numbers, and dependency bumps that do not change how someone uses ASX.

Keep the same published tag and download files. Update the notes on the existing GitHub release. Do not move the tag or rebuild the archives just to change the wording.

## Documentation

When a change affects how someone installs or uses ASX, update the documentation in the same change. That includes the GitHub Pages homepage, the documentation page, `README.md`, and `docs/release.md`.

The version menu on the website is shared by the homepage and the documentation page. Latest shows the newest install command and the newest guide. A published tag shows the install command and the guide for that tag. Add the tag's notes in `docs/site.js` when the release is cut, and leave older tags describing the release they belong to.
