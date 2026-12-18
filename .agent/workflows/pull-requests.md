---
description: Project-specific pull request guidance
globs:
alwaysApply: false
---

# Pull Requests

- Name branches `<type>/<issue-number>-<short-description>` when an issue exists, or `<type>/<short-description>` otherwise. Use lowercase kebab-case; see the [Conventional Commits guide](../../documentation/overview/conventional-commits.md).
- Use the [Conventional Commits guide](../../documentation/overview/conventional-commits.md) for PR title format and type selection.
- Since PRs are squash merged, the title becomes the final commit message. Summarize all changes in the PR and choose the type for its primary change.
- Fill the [PR template](../../.github/PULL_REQUEST_TEMPLATE.md) from the actual diff. Link a related issue when one exists; do not invent references.
- Include a Testing section only for meaningful manual or exploratory checks not covered by CI. Omit it when there are none; never list routine CI checks such as builds, lint, type checks, or automated tests.
- Describe blast radius, migration or compatibility risks, and rollout or rollback options when relevant. Use `N/A` when there is no meaningful risk to report.
- Follow the repository's CI requirements; PR titles are validated with the same commitlint configuration as local commits.
