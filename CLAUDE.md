# Tray Young

A Windows tray icon that shows the day's NBA scores and tip-off times.

## Docs

**Read `docs/architecture.md` before writing or reviewing code**, and follow it. It has the design decisions, the code layout and the conventions. When a change makes or alters one (how the app behaves, a new package, a dependency, a convention), update it in the same change, and check that before ending your turn.

## Starting work

- If the work is for an issue, read it and the issues it links to (`gh issue view <number>`).
- Never work on `main` directly. Create a branch from the latest `main` in the main checkout: `git fetch origin`, then `git switch --no-track -c <name> origin/main`. If the checkout has uncommitted changes or is on another piece of work's branch, ask before switching. Use a worktree only when asked to.

## Checking changes

- Run `.\build.ps1`: format check, vet, staticcheck, tests and a build. It doesn't install or start anything.
- Tests never call the live ESPN feed. They use saved responses.
- For anything the user sees, run the built exe with `--run`, which doesn't install it, and look at it. Close only the copy you started.

## Issues and pull requests

- Open work is in [GitHub issues](https://github.com/RyanDBurke/tray-young/issues). Don't keep to-dos anywhere else.
- The repo is public. Create, edit or close issues only when the person you're working with says so. For new work found along the way, check for an existing issue, then show them a draft.
- **Issue format:** `## ISSUE` (one or two short bullets) and `## ACCEPTANCE` (a checklist of what must be true when it's done). One issue is one pull request.
- **Name the issue** in commit messages (`#5: ...`) and put `Fixes #5` in the pull request, or `Part of #5` if it doesn't finish it.
- **No bare `TODO` comments.** Write `// Issue #5: <short note>` above the code, and remove it in the change that fixes it.
- **Never put an exploitable security problem in public**: not in an issue, a code comment, a commit or a pull request. Tell the person you're working with.
