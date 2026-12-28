---
title: Duplication -> reusable functions (audit 2026-12-27)
priority: p2
section: tech-debt
topics:
    - audit-2026-12-27
---
Audit 2026-12-27 — Duplication -> reusable functions.

- `internal/cli/root.go:28,48` — `~/.config/m2p/config.toml` path literal twice — one constant.

Source: repo-audit-2026-12-27/cluster reports

## Resolution (2026-12-28): ConfigFileHelp constant in internal/cli/constants.go; root.go help text and --config flag usage interpolate it.
