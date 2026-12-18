---
description: Frontend implementation guidance for Magazyn
globs:
alwaysApply: false
---

# Frontend Implementation

This command supplements Spec Kit; it does not replace or override the constitution, configured workflow gates, feature specification, plan, or task list. Use it for frontend-specific implementation details.

## Read the relevant references

- `documentation/README.md`: task-to-code map and technical references
- `documentation/frontend/architecture.md`: frontend architecture and API proxy flow
- `documentation/frontend/guidelines.md`: TypeScript and React conventions
- `documentation/frontend/testing.md`: unit and Playwright test practices
- `documentation/overview/api.md`: API and BFF contracts
- `.agent/rules/api-supabase-astro-init.md`: only when changing authentication or session integration

Read only the references relevant to the task and verify their paths and patterns in code before relying on them.

## Implementation requirements

- Route browser requests through same-origin Astro API proxies; do not call the Go backend directly from React.
- Use the existing validation, DTO, and transformer patterns at API boundaries.
- Follow the repository's component, hook, route, constants, and styling conventions.
- Add or update focused tests for behavior changes, in line with the constitution.
- Update relevant documentation when behavior, APIs, schema, or operational procedures change.
- Complete the requested work end to end; do not stop at an arbitrary checkpoint or pause for routine approval.

## Verification

Use the [repository validation commands](../rules/local-tools.md) to select the smallest relevant checks. For E2E environment setup, follow the [frontend testing guide](../../documentation/frontend/testing.md). Run E2E tests for critical user flows when the required environment is available, and report checks that could not be run.
