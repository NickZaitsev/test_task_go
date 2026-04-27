# HISTORY.md

This file contains a readable summary of the LLM-assisted work performed for the test assignment.

The original interaction happened in ChatGPT/Codex. The extension did not provide a direct export button, so the conversation was summarized manually while preserving the relevant decisions, prompts, and outcomes.

## 2026-04-27 - Repository Instructions

### User Request

The user provided the original junior backend developer test assignment and asked to write `AGENTS.md` for this repository.

Additional instruction:

> In the end of every response, include a Conventional Commits commit description.

### Assistant Work

Codex inspected the repository structure:

- Go API service
- `cmd/api/main.go`
- `internal/domain/task`
- `internal/usecase/task`
- `internal/repository/postgres`
- `internal/transport/http`
- `migrations/0001_create_tasks.up.sql`
- `README.md`

Codex wrote `AGENTS.md` with project-specific instructions:

- architecture boundaries
- recurrence feature guidance
- migration and OpenAPI update rules
- test and validation commands
- `HISTORY.md` requirement
- final response format
- Conventional Commits requirement

### Result

Committed as:

```text
docs(agents): add project workflow instructions
```

## 2026-04-27 - Recurrence Design Discussion

### User Request

The user asked for an implementation plan for the recurring tasks feature.

### Initial Assistant Proposal

Codex proposed generating concrete task occurrences at creation time instead of introducing a background scheduler.

Proposed base idea:

- add a planned execution date field
- keep non-recurring task creation backward compatible
- accept optional recurrence settings
- validate and expand recurrence rules in the usecase layer
- insert generated task occurrences transactionally
- document all assumptions in `README.md`

### User Feedback

The user argued that a technical API like `daily/monthly/specific/even` is not ideal from a UX/UI perspective.

The user proposed a more natural UI model inspired by Google Tasks and calendar products:

- repeat every `N`
- choose unit: days, weeks, months, years
- choose time
- choose start time/date
- choose when repetition ends:
  - never
  - on a date
  - after a number of repetitions
- add good defaults for fast task creation
- add quick preset buttons:
  - daily
  - monthly
  - even days
  - odd days

### Revised Assistant Proposal

Codex agreed with following the spirit of the assignment and proposed a backend contract closer to recurrence rules:

- `frequency`: `day`, `week`, `month`, `year`, `specific_dates`, `month_day_parity`
- `interval`
- `due_at`
- `month_day`
- `parity`
- `dates`
- `ends`

Important product decision:

- the API creates concrete task occurrences immediately
- there is no background scheduler in this version
- `never` is supported by generating a bounded number of future tasks instead of infinite tasks

## 2026-04-27 - Implementation

### User Request

The user asked Codex to proceed with implementation and explicitly allowed Codex to create real git commits independently.

Additional instruction:

> Make conventional commits yourself in git as the work progresses. Before every commit, run tests and linter.

### Implemented Architecture

Codex implemented recurring task creation across the existing layers:

- domain model
- usecase ports
- usecase service
- recurrence expansion logic
- PostgreSQL repository
- HTTP DTOs and handlers
- initial migration

### Key Technical Decisions

Recurring tasks are stored as generated task occurrences.

Each generated occurrence:

- has its own task row
- has a concrete `due_at`
- shares a `recurrence_series_id` with the rest of the generated series
- has status `new` by default unless another status is provided

The usecase layer owns recurrence validation and date generation.

The PostgreSQL repository owns persistence and inserts recurring occurrences in one transaction through `CreateMany`.

### Supported Recurrence Rules

The implementation supports:

- every N days
- every N weeks
- every N months
- every N years
- selected monthly day from 1 to 30
- specific dates
- even days of month
- odd days of month
- ending after N occurrences
- ending on a date
- ending with `never`, bounded to a maximum number of generated occurrences

### Safety Limit

The maximum number of generated occurrences is limited to `366`.

This prevents accidental unbounded task generation while still allowing useful real-world schedules for the test assignment.

### Result

Committed as:

```text
feat(tasks): implement recurring task creation
```

## 2026-04-27 - Tests

### Assistant Work

Codex added unit tests for recurrence generation in `internal/usecase/task/recurrence_test.go`.

Covered cases:

- every second day
- weekly recurrence
- monthly recurrence on day 30, skipping February
- sorting specific dates
- rejecting duplicate specific dates
- even days of month
- yearly recurrence
- invalid repeat count

### Validation Before Commit

Codex ran:

```bash
go test ./...
go vet ./...
```

### Result

Committed as:

```text
test(tasks): cover recurrence date generation
```

## 2026-04-27 - API Payload Cleanup

### Assistant Work

Codex noticed that using one mutation DTO for both create and update allowed `recurrence` in `PUT /api/v1/tasks/{id}` even though editing a whole recurrence series was not implemented.

Codex split request DTOs:

- `createTaskDTO` supports `recurrence`
- `updateTaskDTO` does not support `recurrence`

Because JSON decoding rejects unknown fields, `PUT` now cleanly rejects accidental `recurrence` payloads.

### Validation Before Commit

Codex ran:

```bash
go test ./...
go vet ./...
```

### Result

Committed as:

```text
fix(tasks): restrict recurrence payload to creation
```

## 2026-04-27 - Documentation

### Assistant Work

Codex updated public documentation for the recurrence feature:

- expanded `README.md`
- documented the task model
- documented recurrence examples
- documented validation rules and assumptions
- updated OpenAPI from version `1.0.0` to `1.1.0`
- added schemas for recurrence requests and generated occurrence responses

### Documented Product Assumptions

The documentation now states:

- recurrence creates concrete task occurrences immediately
- the service does not run a background scheduler
- `never` is bounded to `366` generated occurrences
- `PUT /api/v1/tasks/{id}` updates one task only and does not accept `recurrence`
- monthly day values are limited to `1..30`
- impossible month days are skipped
- generated occurrences share one `recurrence_series_id`

## Current Notes

Remaining work after this documentation update:

- run final validation
- create final documentation commit
- inspect final git status and log
