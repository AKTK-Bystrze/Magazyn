# Repository Instructions

Use this file as a navigation entry point.

## Authority and workflow

- Follow the [Spec Kit constitution](../.specify/memory/constitution.md), [configured workflow](../.specify/workflows/speckit/workflow.yml), templates, and applicable feature artifacts under `specs/`.
- Spec Kit is authoritative; agent-specific guidance and technical documentation supplement it and must not conflict.

## Find task guidance

- **Spec Kit**: [workflows](../.specify/workflows/), [templates](../.specify/templates/), and applicable feature artifacts under `specs/`.
- **Agent integration guidance**: [rules](../.agent/rules/), [commands](../.agent/commands/), and [workflows](../.agent/workflows/). For PRs, follow the [PR workflow](../.agent/workflows/pull-requests.md) and [Conventional Commits guide](../documentation/overview/conventional-commits.md).
- **Project documentation and task-to-code map**: [documentation index](../documentation/README.md).

Read only the relevant guidance, verify paths and patterns in the code, and follow the selected workflow for implementation and verification.

## Implementation routing

- Before executing frontend implementation tasks, read [the frontend implementation command](../.agent/commands/implementation.md).
- Read only relevant entries from [.agent/rules/](../.agent/rules/) and [documentation/](../documentation/) for the task.
- The constitution and configured Spec Kit workflow remain authoritative.
