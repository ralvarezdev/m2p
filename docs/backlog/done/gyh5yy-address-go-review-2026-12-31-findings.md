---
title: Address Go review 2026-12-31 findings
priority: p2
section: tech-debt
topics:
    - go-review-2026-12-31
related:
    - m2p#wwpy9y
---
## Context
Portfolio Go review 2026-12-31: 1941 non-generated Go LOC across 1 module(s). Use go.ralva.dev/* personal libraries. Keep go-architect conventions; keep this task scoped.

## Findings
- [x] Standalone app has no `go.ralva.dev` deps: `go.ralva.dev/lib/config/koanf` is already adopted (`wwpy9y`); `termkit`/`svckit`/`sqlitekit` remain tracked in `4e3ds3`, `4n734c`, `3g5vtd`. Decision: keep module path `github.com/ralvarezdev/m2p` unchanged for now (do not rename to `go.ralva.dev/m2p` without an explicit migration decision, since release/goreleaser/vanity redirect implications need separate sign-off).
- [x] Remove 5 `init()` setup funcs (`internal/cli/{config.go:49,convert.go:148,root.go:45,version.go:50}`, `internal/converter/highlight.go:14`) and reduce package-level mutable vars via explicit constructors (`NewRootCmd`, `app` struct, lazy `sync.Once` highlight/markdown registration).
- [x] Replace 1 old 3-clause index loop with Go 1.22+ `for i := range n` (`internal/converter/native.go`).
- [x] Review ignored `_ = call()` / discarded error sites: checked `tmp.Close()` happy path in `internal/converter/chromium.go`, propagated `lexer.Tokenise` and `tokenize` errors in `internal/converter/highlight.go` and `internal/converter/native.go`, checked `cmd.Flags().GetString` and `strconv.ParseBool` errors in `internal/cli/`; left intentional defer cleanup discards (`restoreEnv`, `os.Remove`, write-error `tmp.Close`).
- [x] Split/review functions >80 lines: split `internal/converter/highlight.go` `init` (100L) into `ensureHighlightStyle`, `registerHighlightStyle`, `tokyoNightCoreEntries`, `tokyoNightNameEntries`, and `tokyoNightLiteralEntries`.
- [x] Replace `init()` setup with explicit constructors: `internal/cli/{config.go,convert.go,root.go,version.go}` via `NewRootCmd` / `*app` methods, `internal/converter/highlight.go` via `ensureHighlightStyle` (`sync.Once`).
- [x] Extract repeated string literals to constants: `fontHelvetica`, `fontCourier` in `internal/converter/constants.go`; `flagConfig`, `flagOutput` in `internal/cli/constants.go`.
