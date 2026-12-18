# Magazyn Constitution

## Core Principles

### I. Layered Architecture & Standard Library Discipline

The Go backend MUST enforce strict layered architecture (`handler` → `service` → `repository`), keeping all business logic in the `service` layer. Routing MUST use the Go standard library `net/http` with `http.NewServeMux()`, without external web frameworks. Dependencies MUST be provided via constructor injection with zero global state, and `context.Context` MUST be propagated from HTTP requests through services to repositories. Domain errors MUST use structured error types mapped to HTTP status codes at the handler layer. The frontend MUST use Astro SSR with React interactive islands, route client API calls through Astro BFF `/api` proxy endpoints, and apply Single Responsibility Principle separation between container components, presentation islands, and custom hooks.

*Rationale*: Clear layer boundaries and standard-library discipline prevent framework lock-in, keep business logic testable in isolation, and maintain predictable request and UI state flows.

### II. Atomic Data Integrity & Auditability

Database schema changes MUST be authored as timestamped Supabase PostgreSQL migrations (`YYYYMMDDHHMMSS_*.sql`). Multi-step state mutations—including reservation creation, date modifications, and credit deductions or refunds—MUST execute atomically inside PostgreSQL `SECURITY DEFINER` RPCs and record an audit trail in `credit_history`. Pricing calculations MUST remain centralized in `backend/internal/validation/date.go`. All `ILIKE` search inputs MUST be sanitized with `validation.SanitizeSearchTerm()` to prevent PostgREST injection.

### III. Test-First & Real Assertions

All new features and bug fixes MUST be covered by automated tests with real assertions—dummy facades or tautological mocks are prohibited. Backend tests MUST use table-driven `t.Run()` subtests, verify `context.Context` extraction explicitly, and reuse centralized mocks in `backend/internal/testutils/mocks/`. Frontend unit tests MUST use Vitest and React Testing Library with shared fixtures and `renderWithQueryClient`, and critical user flows MUST be verified with Playwright E2E tests.

*Rationale*: High-confidence automated suites catch regressions across credit math, authorization boundaries, and multi-item reservation flows before deployment.

### IV. Code Quality & Documentation Standards

Documentation MUST stay concise and high-signal: use Godoc (Go) and TSDoc (TypeScript) for public contracts, and reserve inline comments strictly for non-obvious "why", invariants, edge cases, or race-condition guards. Comments that restate obvious code, add low-signal bloat, or are outdated MUST be cut or updated. Mechanical rules MUST be enforced via tooling (`golangci-lint`, ESLint, Prettier, type checks, tests) rather than prose comments. Code MUST remain DRY with shared helpers, constants, and early-return guard clauses, with no idle formatting changes.

*Rationale*: Writing for intent rather than mechanics prevents comment drift, keeps code readable, and relies on automated checks to enforce style and correctness.

### V. Observability & Simplicity

Services MUST emit structured logs and expose metrics compatible with the Prometheus and Grafana Alloy observability stack. Implementations MUST follow YAGNI and prefer the simplest solution that satisfies current requirements; any added abstraction, dependency, or architectural exception MUST be explicitly justified in the design or PR description.

*Rationale*: Built-in observability accelerates production diagnostics, while disciplined simplicity prevents unnecessary maintenance overhead.

## Technology Stack & Constraints

- **Frontend**: Astro (SSR), React, TypeScript, Tailwind CSS, Shadcn/ui, TanStack Query, Zod.
- **Backend**: Go (`net/http`), `supabase-go`, `gotrue-go`.
- **Database & Auth**: Supabase (PostgreSQL, passwordless magic-link Auth, Storage).
- **Infrastructure & Observability**: Docker Compose, Caddy, Prometheus, Grafana Alloy, `admin.sh` operations cockpit.
- **Project Structure**: All changes MUST conform to the established monorepo layout (`frontend/src/`, `backend/cmd/api/`, `backend/internal/`, `supabase/migrations/`, `infra/`, `documentation/`).

## Development Workflow & Quality Gates

- **Planning & Approval**: Non-trivial changes MUST be planned proportionately before execution. When the configured Spec Kit workflow defines review gates, those gates MUST be completed as configured and MUST NOT be waived by other agent instructions or documentation. Outside those gates, approval is required when a consequential decision is unresolved, work would exceed the agreed scope, or the user explicitly requests approval before implementation; routine implementation steps MUST NOT pause for approval.
- **Commit Standards**: Commits MUST follow Conventional Commits enforced by Husky and `commitlint`.
- **Verification Gates**: Relevant linters (`golangci-lint`, ESLint), formatters (Prettier), and unit/E2E test suites MUST pass before merging or completing tasks.
- **Documentation Sync**: Code, API, and database schema or RPC changes MUST update the corresponding scoped repo docs in the same PR so drift is caught before merge.

## Governance

This constitution supersedes all ad-hoc development practices in the Magazyn repository. All pull requests, specifications, plans, and code reviews MUST verify compliance with these principles; any intentional deviation or added complexity MUST be documented and justified.

Amendments require documented rationale, explicit maintainer approval, and a semantic version bump:
- **MAJOR**: Backward-incompatible removal or redefinition of an existing principle or governance rule.
- **MINOR**: Addition of a new principle or section, or material expansion of existing guidance.
- **PATCH**: Clarifications, wording improvements, or non-semantic refinements.

**Amendment history**: Version 1.1.0 establishes configured Spec Kit review gates as authoritative and clarifies the task-generation requirement for tests. Version 1.0.2 clarifies approval requirements to support autonomous execution within the agreed task scope.

**Version**: 1.1.0 | **Ratified**: 2026-12-02 | **Last Amended**: 2026-12-15
