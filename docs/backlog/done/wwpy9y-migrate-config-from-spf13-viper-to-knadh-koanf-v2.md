---
title: Migrate config from spf13/viper to knadh/koanf/v2
priority: p2
section: tech-debt
topics:
    - go-review-2026-12-31
    - koanf-v2
---
## Context
User confirmed `github.com/knadh/koanf/v2` (latest v2.4.1) replaces `spf13/viper`. This repo imports viper/config wrappers at 3 Go import site(s):

- `github.com/ralvarezdev/m2p`: `github.com/spf13/viper`

## Tasks
- [x] Replace viper loading with koanf v2 providers (env, file, flag) and typed unmarshal into config structs; preserve precedence, defaults, env names, validation, tests.
- [x] Update call sites/tests/docs and remove viper from `go.mod`/`go.sum` once no imports remain.
