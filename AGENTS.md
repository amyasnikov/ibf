# AGENTS.md

## Project Context

InfraBuffet is a low-code infrastructure change-management application. It has
a Go backend in `backend/` and a React/TypeScript frontend in `frontend/`.

## Repository Map

- `backend/`: API, workers, database migrations, and IaC integrations.
- `frontend/`: single-page web application.
- `docs/`: product, API, authorization, architecture, and UI references.
- `development/`: local development stack and tooling.

## Working Rules

- Keep changes scoped to the requested behavior and preserve existing local changes.
- Before changing files, read and follow the closest applicable `AGENTS.md` in addition to this file. The files are `backend/AGENTS.md` and `frontend/AGENTS.md`
- Do not commit secrets, `.env` files, generated binaries, or unrelated dependency changes.
- Update relevant documentation when externally visible API or product behavior changes.
- Keep Markdown lines at or below 120 characters.
- IF (an only if) in planning mode: intended reader of the plan is someone who's not supposed to know anything about previous versions of the plan. Do not include the history of previous fixes in the plan.
    Bad example: do not implement `OldPlanContract`, do `NewPlanContract` instead of it
    Good example: implement `NewPlanContract`
