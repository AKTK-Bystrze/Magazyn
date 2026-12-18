# Magazyn Code Review Checklist

Use the checks relevant to the change. The applicable Spec Kit artifacts and constitution are authoritative; this checklist supplements them and must not add conflicting requirements.

The configured Spec Kit workflow runs this checklist as the final code-review gate after implementation. Review the implementation together with `spec.md`, `plan.md`, `tasks.md`, the constitution, relevant feature-specific checklists, and the repository documentation.

## Architecture and security

- Backend requests follow `handler` → `service` → `repository`; business logic remains in services.
- Frontend browser requests use Astro API proxies and the repository's validation and transformer patterns.
- Authentication and authorization follow the server-side session and role model; do not trust client-supplied roles or expose tokens.
- Search terms used in PostgREST `ILIKE` queries use the repository's sanitization helper.
- Database access policies fit the table's purpose and established schema; do not assume a universal role/policy matrix.

See the [Backend Guide](../../documentation/backend/README.md), [Frontend Architecture](../../documentation/frontend/architecture.md), [Authentication Flow](../../documentation/flows/auth-flow.md), and [Database Documentation](../../documentation/database/db-doc.md).

## Data integrity and behavior

- Multi-step reservation and credit mutations preserve atomic RPC behavior and the `credit_history` audit trail.
- Reservation date and pricing behavior follow the [Reservation Flow](../../documentation/flows/reservation-flow.md).
- New or changed behavior has focused automated tests with meaningful assertions, as required by the constitution.
- User-facing and API behavior changes have corresponding documentation updates where required.

## Verification

- Run the smallest relevant formatter, linter, type check, and tests; report results and any unavailable checks.
- For changes affecting critical user flows, run E2E checks when the required environment is available.
