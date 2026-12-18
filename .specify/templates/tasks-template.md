---

description: "Task list template for feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Include focused test tasks for new or changed behavior, as required by the project constitution. Order tests before implementation tasks when following the test-first workflow.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Monorepo**: `backend/`, `frontend/`, `supabase/`, `infra/`, `documentation/`
- **Backend**: `backend/internal/handler/`, `backend/internal/service/`, `backend/internal/repository/`, `backend/internal/types/`
- **Frontend**: `frontend/src/components/`, `frontend/src/hooks/`, `frontend/src/lib/`, `frontend/src/pages/`
- **Database**: `supabase/migrations/`
- Paths shown below assume the Magazyn monorepo structure - adjust based on plan.md structure

<!--
  ============================================================================
  IMPORTANT: The tasks below are SAMPLE TASKS for illustration purposes only.

  The /speckit-tasks command MUST replace these with actual tasks based on:
  - User stories from spec.md (with their priorities P1, P2, P3...)
  - Feature requirements from plan.md
  - Entities from data-model.md
  - Endpoints from contracts/

  Tasks MUST be organized by user story so each story can be:
  - Implemented independently
  - Tested independently
  - Delivered as an MVP increment

  DO NOT keep these sample tasks in the generated tasks.md file.
  ============================================================================
-->

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [ ] T001 Create project structure per implementation plan
- [ ] T002 Initialize [language] project with [framework] dependencies
- [ ] T003 [P] Configure linting and formatting tools

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

Examples of foundational tasks (adjust based on your project):

- [ ] T004 Setup database schema and migrations framework
- [ ] T005 [P] Implement authentication/authorization framework
- [ ] T006 [P] Setup API routing and middleware structure
- [ ] T007 Create base models/entities that all stories depend on
- [ ] T008 Configure error handling and logging infrastructure
- [ ] T009 Setup environment configuration management

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - [Title] (Priority: P1) 🎯 MVP

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 1 (REQUIRED for changed behavior)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T010 [P] [US1] Handler test for [endpoint] in backend/internal/handler/[domain]/[name]_test.go
- [ ] T011 [P] [US1] Frontend unit test for [user journey] in frontend/src/components/[domain]/__tests__/[name].test.tsx

### Implementation for User Story 1

- [ ] T012 [P] [US1] Create [Entity1] types and DTOs in backend/internal/types/[entity1].go
- [ ] T013 [P] [US1] Create [Entity1] repository interface and implementation in backend/internal/repository/[domain]/[entity1]_repository.go
- [ ] T014 [US1] Implement [Service] in backend/internal/service/[domain]/[name]_service.go (depends on T012, T013)
- [ ] T015 [US1] Implement [endpoint/feature] in backend/internal/handler/[domain]/[name]_handler.go
- [ ] T016 [US1] Add validation and error handling
- [ ] T017 [US1] Add logging for user story 1 operations

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - [Title] (Priority: P2)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 2 (REQUIRED for changed behavior)

- [ ] T018 [P] [US2] Contract test for [endpoint] in backend/internal/handler/[domain]/[name]_test.go
- [ ] T019 [P] [US2] Integration test for [user journey] in backend/internal/repository/supabase/[name]_integration_test.go

### Implementation for User Story 2

- [ ] T020 [P] [US2] Create [Entity] component in frontend/src/components/[domain]/[Entity].tsx
- [ ] T021 [US2] Implement [Service] in backend/internal/service/[domain]/[name]_service.go
- [ ] T022 [US2] Implement [endpoint/feature] in frontend/src/pages/api/[domain]/[name].ts
- [ ] T023 [US2] Integrate with User Story 1 components (if needed)

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - [Title] (Priority: P3)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 3 (REQUIRED for changed behavior)

- [ ] T024 [P] [US3] Handler test for [endpoint] in backend/internal/handler/[domain]/[name]_test.go
- [ ] T025 [P] [US3] Playwright E2E test for [user journey] in frontend/e2e/tests/[feature]/[name].spec.ts

### Implementation for User Story 3

- [ ] T026 [P] [US3] Create [Entity] types in frontend/src/types/[entity].ts
- [ ] T027 [US3] Implement [hook] in frontend/src/hooks/use[Entity].ts
- [ ] T028 [US3] Implement [endpoint/feature] in frontend/src/components/[domain]/[name].tsx

**Checkpoint**: All user stories should now be independently functional

---

[Add more user story phases as needed, following the same pattern]

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] TXXX [P] Documentation updates in documentation/
- [ ] TXXX Code cleanup and refactoring
- [ ] TXXX Performance optimization across all stories
- [ ] TXXX [P] Additional cross-cutting tests where needed in the project's test directories
- [ ] TXXX Security hardening
- [ ] TXXX Run quickstart.md validation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - May integrate with US1 but should be independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - May integrate with US1/US2 but should be independently testable

### Within Each User Story

- Tests (if included) MUST be written and FAIL before implementation
- Models before services
- Services before endpoints
- Core implementation before integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# Launch all tests for User Story 1 together:
Task: "Handler test for [endpoint] in backend/internal/handler/[domain]/[name]_test.go"
Task: "Integration test for [user journey] in backend/internal/repository/supabase/[name]_integration_test.go"

# Launch all models for User Story 1 together:
Task: "Create [Entity1] types in backend/internal/types/[entity1].go"
Task: "Create [Entity2] types in backend/internal/types/[entity2].go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
