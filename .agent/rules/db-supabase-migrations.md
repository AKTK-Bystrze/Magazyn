---
description: Project-specific Supabase migration guidance
globs:
alwaysApply: false
---

# Supabase Migrations

Use the Supabase CLI migrations in `supabase/migrations/`. Read the current schema, nearby migrations, and [database documentation](../../documentation/database/db-doc.md) before changing the schema.

## Migration requirements

- Name migration files `YYYYMMDDHHMMSS_short_description.sql` using a UTC timestamp.
- Enable Row Level Security on new tables. Define policies for the actual access patterns and roles required by the feature; follow the existing schema rather than applying a blanket policy matrix.
- Keep multi-step changes to balances or reservations atomic in the established RPC patterns and preserve the associated audit trail.
- Explain the intent and safeguards for destructive changes. Keep comments focused on non-obvious intent, invariants, or risks.
- Match the SQL style of the surrounding migrations. Do not impose a repository-wide casing rule.
- Update the database documentation when schema, policies, or RPC behavior changes.
