---
description: Repository validation commands and CI-owned tool versions
globs:
alwaysApply: true
---

# Repository Validation Commands

Run checks from the directory indicated.

## Backend (`backend/`)

```sh
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 fmt
go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./...
go test ./internal/... -short
go build ./cmd/api
go vet ./...
govulncheck ./...
```

The pinned `fmt` command applies the configured Go formatters. The pinned `run` command checks formatting and runs linters, matching CI.
The race-enabled test suite runs in CI and requires a C compiler.

## Frontend (`frontend/`)

```sh
npm run lint
npm run format:check
npm run typecheck
npm test -- --run
npm run e2e
```

If PowerShell blocks the `npm` or `npx` script shims, use their `.cmd` entry points.

## Infrastructure and security checks

CI runs ShellCheck and actionlint in `lint-infra`, Trivy in `security-scan`, and Semgrep in `sast-semgrep`. Use the tools available in the environment or run the corresponding workflow. CI configuration is the source of truth for tool versions and options.

## Environment-dependent suites

- Go integration tests require local Supabase and `PUBLIC_SUPABASE_URL` plus `SUPABASE_SERVICE_ROLE_KEY`.
- For Playwright E2E environment setup, follow the [frontend testing guide](../../documentation/frontend/testing.md).
