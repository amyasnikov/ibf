# AGENTS.md

## Project Context

IaCinator is a Go backend for low-code infrastructure change management. It exposes a Gin REST API, runs background jobs with River, stores data in Postgres, manages schema changes with Goose, and integrates with Terraform/OpenTofu-style IaC workflows.

The backend follows clean architecture and DDD-style boundaries. Prefer existing local patterns over new abstractions.

## Repository Map

- `backend/cmd`: Cobra CLI commands for `runweb`, `runworker`, `migrate`, and `addsuperuser`.
- `backend/internal/domain`: domain entities, validation, and domain/meta errors.
- `backend/internal/service`: use cases, DTOs, authorization checks, and UoW-facing orchestration.
- `backend/internal/api/rest`: Gin controllers, request parsing, route registration, and HTTP error mapping.
- `backend/internal/infra`: adapters for Postgres repositories, River workers, and IaC tooling.
- `backend/internal/entrypoints`: dependency wiring for API, workers, migrations, and CLI entrypoints.
- `backend/migrations`: Goose migrations, including SQL migrations and Go-backed River migrations.
- `docs`: product design, API conventions, and authorization model references.
- `development`: Docker Compose, Air configs, Dockerfile, and local API tooling.

## Architecture Guidelines

- Preserve layer boundaries. Keep business rules in `domain` or `service`, HTTP concerns in `api/rest`, and external adapters in `infra`.
- Use the existing repository and Unit of Work patterns for persistence. Do not add direct database access outside `backend/internal/infra/db`.
- Enforce permissions through the existing authorization service and the team/user model described in `docs/authorization.md`.
- Follow `docs/api_design.md` for route naming, CRUD conventions, and custom actions. Update the docs when API behavior changes.
- Edit Goose migration 0001 in case of schema changes. The project is not released yet, it's ok to edit this migration.
- Avoid broad refactors, dependency churn, or touching generated/binary artifacts unless the task requires it.

## Commands

Run commands from the repository root unless noted.

- Unit tests: `cd backend && go test ./...`
- Integration tests: `cd backend && go test -tags=integration ./...`
- Format Go code: `golangci-lint fmt --config backend/.golangci.yml ./backend/...`
- Check formatting: `golangci-lint fmt --config backend/.golangci.yml --diff ./backend/...`
- Lint: `golangci-lint run --config backend/.golangci.yml ./backend/...`
- Local dev stack: `docker compose -f development/docker-compose.yml up --build`

The CLI reads the database URL from `--dburl` or `ICN_DBURL`. `runweb` defaults to `127.0.0.1:8009`; Docker Compose binds the API to `8009`.

## Testing Policy

- Do code review with a focus on code design after you're done coding. Act like a senior engineer, don't let code smells, style violations or non-SOLID approaches come through
- Run focused tests for changed packages while iterating.
- Run `cd backend && go test ./...` before handoff when Go code changes.
- Run integration tests when touching migrations, repositories, REST API behavior, workers, authorization paths, or IaC integration.
- Run lint and formatting checks for Go changes. If a check cannot be run, report why.

## Working Rules

- You're using go 1.26, don't hesitate to use all the new features it has
- Don't ever try to do duct tape stuff or something similar. Always write production-quality code that is going to pass strict review.
- Don't plumb the code with a lot of private helper functions. Most of them are trash that you tried to hide instead of doing proper code design. One line helper is ALWAYS trash. Helper that compares something to nil (3 LoC ususally) is likely trash as well. Although the helpers may exist and take place, think twice before using them.
- Do not write long functions in production code. If a function does not fit the screen (50 LoC), you should refactor it. Tests are out of scope.
- In most cases less code is better than more code, and less diff is better than more diff. This point is NOT the reason to write duct tape stuff.
- Keep changes scoped to the requested behavior and leave unrelated files alone.
- Do not overwrite local user changes. If the worktree is dirty, inspect the relevant files before editing.
- Do not commit secrets or `.env` files.
- Keep `go.mod` and `go.sum` changes tied to actual dependency needs.
- Prefer small, direct tests near the changed behavior over large unrelated test rewrites.
- In the middle of the chat do not "fix" something that were changed in your code by human. It was done on purpose.


## Code Design specifics
* interfaces required by the code of the package are declared in `interface.go`
* Domain objects: connections to other objects can be expressed with two different approaches:
  - Domain object contains related object (or meta.Link) directly in the struct IF this related field IS IMPORTANT TO THE DOMAIN - it participates in business logic
  - Domain object contains related object Link inside Meta.relatedFieldLinks IF this relation field is not important and required only for the API representation
