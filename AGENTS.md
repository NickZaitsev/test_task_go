# AGENTS.md

## Project Purpose

This repository contains a Go HTTP API for a medical task tracker service.

The current service supports:
- creating tasks
- updating tasks
- deleting tasks
- fetching a task by ID
- listing tasks
- serving OpenAPI documentation

The target test assignment is to extend this API with recurrence settings so medical staff can create task occurrences according to user-defined schedules.

Core goals:
- keep the existing task tracker API stable where possible
- design recurrence behavior as a real product feature, not as a narrow demo
- preserve clear domain, usecase, repository, and HTTP boundaries
- document assumptions and edge cases in `README.md`
- keep the implementation easy to review for a junior backend test task

## Repository Overview

Important paths:
- `cmd/api/main.go` - application entry point and dependency wiring
- `internal/domain/task/` - task domain model and domain errors
- `internal/usecase/task/` - task application logic, validation, and ports
- `internal/repository/postgres/` - PostgreSQL persistence
- `internal/transport/http/` - router, handlers, DTOs, and API documentation
- `internal/transport/http/docs/openapi.json` - OpenAPI schema served by the app
- `migrations/0001_create_tasks.up.sql` - database schema loaded by Docker Compose
- `README.md` - project setup, API description, and assignment assumptions
- `HISTORY.md` - required exported LLM conversation history for the test assignment

Before making changes, inspect:
- `README.md`
- `migrations/0001_create_tasks.up.sql`
- `internal/domain/task/task.go`
- `internal/usecase/task/service.go`
- `internal/usecase/task/ports.go`
- `internal/transport/http/handlers/dto.go`
- `internal/transport/http/handlers/task_handler.go`
- `internal/repository/postgres/task_repository.go`
- `internal/transport/http/docs/openapi.json`

## Architecture Rules

Keep responsibilities separated:
- HTTP handlers decode/encode JSON, map request data to usecase input, and map errors to HTTP status codes.
- Usecase code owns validation, default values, schedule expansion rules, and application decisions.
- Domain types describe task concepts and recurrence concepts.
- Repository code owns SQL, scanning, and persistence details.
- OpenAPI docs must match the actual HTTP contract.

Do not put recurrence scheduling rules directly in HTTP handlers or SQL if they belong to business logic.

Prefer explicit typed values over unstructured `map[string]any` or raw JSON blobs unless there is a clear reason.

Do not introduce a large framework or background worker unless the feature truly needs it. For this assignment, a straightforward synchronous API design is preferred.

## Recurrence Feature Guidance

The assignment asks for tasks with recurrence settings:
- daily: every n-th day
- monthly: every selected day of month from 1 to 30
- specific dates only
- even or odd days of month

When implementing recurrence, make clear product decisions for undefined parts and document them in `README.md`.

Decide and document:
- whether a recurring task stores a parent/template task, generated task occurrences, or both
- which date range is generated at task creation time
- what date field represents the planned execution date
- how update and delete behave for generated occurrences
- whether recurrence settings can be changed after creation
- how duplicate generated occurrences are prevented
- how invalid or impossible dates are handled
- which timezone/date interpretation is used

Recommended conservative approach:
- keep existing single-task behavior working for clients that do not send recurrence settings
- add a planned date or occurrence date if generated tasks need a date
- validate recurrence input in the usecase layer
- generate deterministic task occurrences inside one repository operation or transaction
- return created records or a clear creation summary
- use database constraints where they protect data integrity

Important edge cases:
- `every_n_days` must be positive
- monthly day must be from 1 to 30, as required by the assignment
- day 30 does not exist in February; behavior must be intentional and documented
- specific dates should be unique after normalization
- date ranges must not allow unbounded generation
- even/odd month-day rules must be based on calendar day number, not day offset
- generated tasks should have predictable status, title, description, timestamps, and recurrence metadata

## Database and Migrations

This project currently mounts `migrations/0001_create_tasks.up.sql` into the PostgreSQL Docker image and applies it only when the database volume is initialized.

When changing schema:
- update `migrations/0001_create_tasks.up.sql`
- update `README.md` if users must recreate the Docker volume
- keep SQL readable and explicit
- add indexes for common list/filter lookups if new fields are used in queries
- avoid storing important queryable fields only inside opaque JSON

If adding constraints, make validation errors user-friendly in the usecase or handler layer when practical.

## API and Documentation

For any HTTP contract change:
- update request/response DTOs in `internal/transport/http/handlers/dto.go`
- update handler mapping in `internal/transport/http/handlers/task_handler.go`
- update usecase input structs in `internal/usecase/task/ports.go`
- update `internal/transport/http/docs/openapi.json`
- update `README.md` examples and assumptions

Keep JSON field names stable and idiomatic:
- use `snake_case`
- omit optional fields only when that is already the chosen contract
- reject unknown request fields consistently with the existing decoder behavior

## Tests and Validation

There are no dedicated tests in the initial project. Add focused tests when changing business rules, especially for recurrence validation and date generation.

Prefer tests around pure usecase/domain logic before integration-heavy tests.

Useful checks:

```bash
go test ./...
go test ./internal/usecase/task
go test ./internal/transport/http/handlers
go test ./internal/repository/postgres
go vet ./...
```

Run at least:

```bash
go test ./...
```

Before finishing a larger feature, also run:

```bash
go vet ./...
```

If Docker is available and the change touches persistence or startup, validate:

```bash
docker compose up --build
```

If PostgreSQL was already initialized with an old schema, recreate the volume:

```bash
docker compose down -v
docker compose up --build
```

If checks cannot be run, state exactly which checks were skipped and why.

## Documentation Requirements

The assignment requires `HISTORY.md` with exported LLM conversation history.

Do not remove `HISTORY.md`. If it does not exist, create it before final delivery and add the relevant conversation/history content available to you.

Update `README.md` for user-visible behavior, including:
- recurrence request examples
- recurrence response examples
- assumptions made where the assignment is ambiguous
- validation rules
- setup notes for schema changes

Do not rewrite unrelated README sections unless they become outdated.

## Change Philosophy

Prefer the smallest complete implementation that closes the user need.

Prefer:
- explicit validation
- deterministic recurrence generation
- clear error messages
- tests for edge cases
- simple database schema that can be explained in review
- preserving existing API behavior for non-recurring tasks

Avoid:
- unrelated refactors
- changing route names without need
- hidden behavior changes
- unbounded task generation
- silently ignoring invalid recurrence settings
- adding dependencies for simple date calculations
- placing business rules only in comments or docs

## Code Style

Follow the existing Go style:
- use `gofmt`
- keep package names short and conventional
- keep errors explicit
- keep SQL constants close to repository methods
- keep DTOs separate from domain/usecase structs
- avoid unnecessary abstractions

Use standard library date/time functionality unless a dependency is clearly justified.

Keep edits focused. Do not rename public fields, routes, packages, or files unless the task requires it.

## Git and Repository Hygiene

Do not commit generated caches, local binaries, database data, or temporary files.

Do not run destructive git commands such as `git reset --hard` or `git checkout --` unless explicitly requested.

Before summarizing work, inspect the working tree:

```bash
git status --short
```

## Final Task Output

Every final answer must include:
- what changed
- which checks/tests were run
- any remaining risks or skipped checks
- TL;DR in Russian
- a proposed Conventional Commits commit message

Because the user explicitly requested this, every assistant response should end with a Conventional Commits description.

Use this format:

```text
Commit: <type>(<scope>): <short imperative summary>
```

Examples:
- `Commit: docs(agents): add repository workflow instructions`
- `Commit: feat(tasks): add recurring task generation`
- `Commit: test(tasks): cover recurrence validation rules`

## Instruction Priority

If instructions conflict, follow this order:
1. explicit user request
2. correctness and data integrity
3. existing project architecture
4. this `AGENTS.md`
5. local cleanup preferences

When uncertain, choose the option that is easiest to explain in `README.md`, safest for existing clients, and covered by tests.
