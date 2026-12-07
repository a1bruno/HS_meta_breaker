# HS Meta Breaker

## Project
Hearthstone companion: reads the game's `Power.log`, ranks the opponent's likely deck from a daily meta snapshot, and will suggest plays. See `README.md`.

## Architecture decisions
Recorded in `docs/adr/`. Read them before proposing structural changes. New structural decisions get a new numbered ADR (context, decision, alternatives, consequences).

## Stack
- Client: Go, shipped as a single binary per OS. Not containerised.
- Server-side services (meta sync): Docker.
- Local store engine: not decided yet.

## Commands
<!-- TODO: install, dev, test, lint, build. -->

## Structure
<!-- TODO: main folders and what lives in each. -->

## Conventions
- Language for code, identifiers and commit messages: English.
- Conversation with the user, code comments and documentation (`README.md`, `docs/adr/`): Portuguese (pt-BR).
- Secrets live only in `.env` (git-ignored). Every variable the app reads must also appear in `.env.example` with a safe placeholder.
- Never commit `.env`, keys or `.claude/settings.local.json`.
- Small, focused commits. `main` stays deployable.
- Every commit must build and pass the tests on its own: a test goes in the same commit as the code that makes it pass.
- Every development task starts on a new branch created from an up-to-date `main`.
- Integrate with rebase, never merge: rebase the branch onto `main` (`git rebase main`) before integrating, and bring it into `main` as a fast-forward. No merge commits.

## Environment
- OS: Windows 10, shells: PowerShell and Git Bash.
- Remote: https://github.com/a1bruno/HS_meta_breaker (branch `main`)
