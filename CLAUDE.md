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
- Conversation with the user and documentation (`README.md`, `docs/adr/`): Portuguese (pt-BR).
- Secrets live only in `.env` (git-ignored). Every variable the app reads must also appear in `.env.example` with a safe placeholder.
- Never commit `.env`, keys or `.claude/settings.local.json`.
- Small, focused commits. Branch off `main` for features; `main` stays deployable.

## Environment
- OS: Windows 10, shells: PowerShell and Git Bash.
- Remote: https://github.com/a1bruno/HS_meta_breaker (branch `main`)
