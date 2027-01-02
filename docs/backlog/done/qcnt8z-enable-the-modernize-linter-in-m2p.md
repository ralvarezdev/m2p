---
title: 'Enable the modernize linter in m2p'
priority: p2
section: m2p
topics:
    - lint
    - go
---
`m2p` runs golangci-lint with a broad configuration but never enables `modernize`, even though its `go.mod` targets Go 1.26.3.

Current setup:
- `.golangci.yml` (v2) enables the standard estate set (`govet`, `staticcheck`, `gocritic`, `usestdlibvars`, `wastedassign`, …) without `modernize`.
- `Taskfile.yml` `lint` runs `golangci-lint run` and another task runs `go vet ./...`.
- CI (`.github/workflows/ci.yml`) runs `go vet`, `go test -race` and `golangci/golangci-lint-action@v7`.

Proposed change:
1. Add `modernize` to `linters.enable`.
2. Add `fix:check` running `go fix -diff ./...` and make `lint` or `check` depend on it.
3. Add the `go fix` gate to CI after the golangci-lint step.

Done when: `golangci-lint run` and `go fix -diff ./...` are clean, both run in `task lint`/CI, and the configuration enables `modernize`.

Update 2026-12-10: the configuration, task and CI step are in place, but the gate cannot go green yet: `go build ./...` already fails on `main` in `internal/converter/chromium.go` against `chromedp v0.21.0` (`PrintToPDFParams` fields are pointers now and `page.PrintToPDF` is a `cdp.Command`, not a function). Fix that migration first; then `go fix -inline=false ./...` and `golangci-lint run ./...` can be verified.
