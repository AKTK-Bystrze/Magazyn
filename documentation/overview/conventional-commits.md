# Conventional Commits

Commit messages and pull request titles use the Conventional Commits format:

## Branch names

Use a lowercase, kebab-case branch name in this format:

```text
<type>/<issue-number>-<short-description>
```

Include the issue number when one exists; otherwise omit it:

```text
feat/183-equipment-view-layouts
fix/412-session-refresh
docs/branch-naming
```

Use a type that matches the primary change, such as `feat`, `fix`, `docs`,
`refactor`, `test`, `ci`, or `chore`. Keep the description short and specific.

## Commit messages and pull request titles

```text
<type>(<scope>): <description>

[optional body]

[optional footer(s)]
```

The scope is optional. Use a lowercase scope when included, and start the description with a lowercase letter. Uppercase acronyms within the description are okay. Headers may be up to 120 characters. Choose one type based on the primary change:

| Type       | Use for                                           |
| ---------- | ------------------------------------------------- |
| `feat`     | New functionality or enhancements                 |
| `fix`      | Bug fixes                                         |
| `docs`     | Documentation-only changes                        |
| `style`    | Formatting or style changes without logic changes |
| `refactor` | Code restructuring without behavior changes       |
| `perf`     | Performance improvements                          |
| `test`     | Test-only changes                                 |
| `build`    | Build system or dependency changes                |
| `ci`       | CI/CD changes                                     |
| `chore`    | Maintenance and tooling                           |
| `revert`   | Reverting a previous commit                       |

Examples:

```text
feat(reservations): add calendar view
fix(auth): resolve login redirect loop
docs: update API documentation
```

For breaking changes, add `!` after the type or include a `BREAKING CHANGE:` footer:

```text
feat!: redesign reservation API

BREAKING CHANGE: The reservation API response format has changed.
```

## Pull request titles

PRs are squash merged, so the PR title becomes the final commit message. Use a Conventional Commit title that summarizes all changes in the PR, selecting the type for the primary change. The PR body template is in `.github/PULL_REQUEST_TEMPLATE.md`.

## Commit template and validation

To use the repository's commit-message template, configure it once from the repository root:

```bash
git config --local commit.template .gitmessage
```

Commitlint is configured in `frontend/commitlint.config.js` and shared by the local Husky hook and PR-title CI. To validate a message manually from `frontend`:

```bash
printf '%s\n' 'feat(auth): add OAuth support' | npm run lint:commit
```

CI checks PR titles automatically. The same check can be run manually from the Actions workflow by enabling title validation and providing a PR title.

## Release impact

| Change                                      | Release impact           |
| ------------------------------------------- | ------------------------ |
| `feat`                                      | Minor version bump       |
| `fix` or `perf`                             | Patch version bump       |
| Breaking change (`!` or `BREAKING CHANGE:`) | Major version bump       |
| Other types                                 | No release by themselves |
