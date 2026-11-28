# Contributing

1. Go 1.25 or newer (1.26+ for staticcheck), Node.js 22.12 or newer.
2. `npm ci` in `ts/`; enable the hook: `git config core.hooksPath .githooks`.
3. Before committing: `scripts/ci.sh` (Windows: `scripts/ci.ps1`).

Rules:

- This library is used by several tools. Keep APIs stable; when an exported
  name changes, update `churchtools-invite`, `churchtools-dup` and
  `DienstOverview` in the same step and run their CI scripts.
- Only tool-independent code belongs here. Tool-specific endpoints use the
  exported request layer of `ctapi` (`CallAPI`, `GetJSONData`, …).
- Slot and category rules exist in Go (`ctapi`) and TypeScript (`ts/`); change
  both with tests.
- Bump `version.json` and add a `Changelog.md` entry for every change.
- New dependencies only in versions published at least 14 days ago.
- User-facing text German, code comments English.
