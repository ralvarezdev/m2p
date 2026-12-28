---
title: Constants & magic values (audit 2026-12-27)
priority: p2
section: tech-debt
topics:
    - audit-2026-12-27
---
Audit 2026-12-27 — Constants & magic values.

- `internal/converter/native.go:194,197,221,224,358,360` — `SetLineWidth(0.7/0.2/0.6/1.2)` inline — named line-width constants.
- `internal/converter/native.go:266,365` — `MultiCell(..., 5.5, ...)` line height while `:299` has `const lineH = 4.5` for code boxes — one named body line height used everywhere.

Source: repo-audit-2026-12-27/cluster reports
