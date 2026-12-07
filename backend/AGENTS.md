# Backend Instructions

## Project Context

The backend is a Go service for low-code infrastructure change management. It
exposes a Gin REST API, runs background jobs with River, stores data in
Postgres, manages schema changes with Goose, and integrates with
Terraform/OpenTofu-style IaC workflows.

It follows clean architecture and DDD-style boundaries. Prefer existing local
patterns over new abstractions.

## Repository Map

- `cmd`: Cobra CLI commands for `run`, `runweb`, `runworker`, `migrate`, and `addsuperuser`.
- `internal/domain`: domain entities, validation, and domain/meta errors.
- `internal/service`: use cases, DTOs, authorization checks, and UoW-facing orchestration.
- `internal/api/rest`: Gin controllers, request parsing, route registration, and HTTP error mapping.
- `internal/api/mcp`: Streamable HTTP MCP server, operation catalog, discovery tools, guides, and service adapters
  using the official `modelcontextprotocol/go-sdk`.
- `internal/infra`: adapters for Postgres repositories, River workers, and IaC tooling.
- `internal/entrypoints`: dependency wiring for API, workers, migrations, and CLI entrypoints.
- `migrations`: Goose migrations, including SQL migrations and Go-backed River migrations.

## Architecture Guidelines

- Preserve layer boundaries. Keep business rules in `domain` or `service`, HTTP concerns in `api/rest`, and external adapters in `infra`.
- Use the existing repository and Unit of Work patterns for persistence. Do not add direct database access outside `internal/infra/db`.
- Enforce permissions through the existing authorization service and the team/user model described in `../docs/authorization.md`.
- Follow `../docs/api_design.md` for route naming, CRUD conventions, and custom actions. Update the docs when API behavior changes.
- Don't create new goose migration files unless explicitly asked. The common approach is to edit the last existing
  migration because it was not yet released. Name of the migration can be adjusted if it is suitable.
- Avoid broad refactors, dependency churn, or touching generated/binary artifacts unless the task requires it.

## Commands

Run commands from `backend/` unless noted.

- Unit tests: `go test ./...`
- Integration tests: `go test -tags=integration ./...`
- Format: `golangci-lint fmt --config .golangci.yml ./...`
- Check formatting: `golangci-lint fmt --config .golangci.yml --diff ./...`
- Lint: `golangci-lint run --config .golangci.yml ./...`

The CLI reads the database URL from `--dburl` or `IBF_DBURL`. `runweb`
defaults to `127.0.0.1:8009`; Docker Compose binds the API to `8009`.

## Testing Policy

- Review code design after implementation; avoid code smells and non-SOLID approaches.
- Run focused tests while iterating, then `go test ./...` before handoff for Go changes.
- Run integration tests when touching migrations, repositories, REST API behavior, workers, authorization paths, or IaC integration.
- Run formatting and lint checks for Go changes. Report any check that cannot run.
- API and repository concerns are tested via integration tests only, no unit tests required for them.

## Working Rules

- Use Go 1.26 and 1.27 features where appropriate, e.g. prefer `errors.AsType` over `errors.As`.
- Write production-quality code; avoid duct-tape fixes.
- Keep functions under roughly 50 lines in production code. Do not add private helpers merely to hide trivial logic.
- Keep `go.mod` and `go.sum` changes tied to actual dependency needs.
- Prefer small, direct tests near the changed behavior over broad test rewrites.
- Do not change code already edited by a human during the conversation unless explicitly asked.

## Code Design Specifics

- Declare interfaces required by a package in `interface.go`.
- Put relationships directly on a domain object only when they participate in business logic; otherwise expose related-object links through `Meta.relatedFieldLinks` for API representation.
