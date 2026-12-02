---
description: Inventory of local static-check and verification tools available in this workspace
globs:
alwaysApply: true
---

# Local Static-Check & Verification Tools

Reference for which project checks run natively on this Windows workstation vs. which require Docker Desktop or GitHub Actions CI.

## Available Natively

### Backend (`backend/`)

- **`go`** (`C:\Program Files\Go\bin\go.exe`, downloads toolchain version from `go.mod`):
  - `go test ./internal/... -short` (Note: `-race` requires `CGO_ENABLED=1` and a C compiler; runs on `ubuntu-latest` CI)
  - `go build ./cmd/api`
  - `go vet ./...`
- **`golangci-lint`** (`C:\Users\mateo\go\bin\golangci-lint.exe`):
  - `golangci-lint run` (uses `backend/.golangci.yml`, including `errcheck` with `check-blank: true` and `depguard`)
- **`govulncheck`** (`C:\Users\mateo\go\bin\govulncheck.exe`):
  - `govulncheck ./...`

### Frontend (`frontend/`)

In Windows PowerShell, invoke `npm.cmd` / `npx.cmd` instead of `npm` / `npx` when `.ps1` script execution is blocked by ExecutionPolicy.

- **ESLint**: `npm.cmd run lint` (`eslint .`)
- **Prettier**: `npm.cmd run format:check` (`prettier --check .`) / `npx.cmd prettier --write <path>`
- **Astro / TypeScript check**: `npm.cmd run typecheck` (`astro check`)
- **Vitest unit tests**: `npm.cmd test -- --run`
- **Git commit hooks (Husky)**: `npx.cmd lint-staged`, `npx.cmd --no -- commitlint`

### Shell Scripts

- **Bash syntax check**: `bash -n <script.sh>` (`C:\windows\system32\bash.exe`)

## Not Installed Natively (CI / Docker Required)

`shellcheck`, `actionlint`, `trivy`, and `semgrep` are not installed natively (`docker` CLI is installed at `D:\docker\Docker\resources\bin\docker.exe`, requiring Docker Desktop daemon to be running).

- **`shellcheck`**: Runs in CI `lint-infra` (`find . -name '*.sh' -not -path '*/node_modules/*' -print0 | xargs -0 -r shellcheck`).
  - Docker fallback: `docker run --rm -v "${PWD}:/mnt" -w /mnt koalaman/shellcheck:stable <script.sh>`
- **`actionlint`**: Runs in CI `lint-infra` (`v1.7.7`).
  - Local Go fallback: `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.7`
- **`trivy`**: Runs in CI `security-scan` (`vuln,misconfig,secret`, `severity: HIGH,CRITICAL`, `ignore-unfixed: true`).
  - Docker fallback: `docker run --rm -v "${PWD}:/src" aquasec/trivy:latest fs --scanners vuln,misconfig,secret --severity HIGH,CRITICAL --ignore-unfixed /src`
- **`semgrep`**: Runs in CI `sast-semgrep` (`semgrep/semgrep:1.187.0`; unsupported natively on Windows without Docker/WSL2).
  - Docker fallback: `docker run --rm -v "${PWD}:/src" semgrep/semgrep:1.187.0 semgrep scan --config p/default --config p/golang --config p/typescript --config p/react --error --quiet`

## Runtime-Dependent Suites (Not Static Checks)

- **Go integration tests** (`//go:build integration`): Require Supabase env vars (`PUBLIC_SUPABASE_URL`, `SUPABASE_SERVICE_ROLE_KEY`).
- **Playwright E2E tests** (`npm.cmd run e2e`): Require local Supabase + Docker Compose E2E stack.
