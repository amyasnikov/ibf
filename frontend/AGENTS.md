# Frontend Instructions

## Scope

The frontend is a React and TypeScript SPA for the existing IaCinator Go API.
Follow `../docs/frontend_architecture.md` for technical decisions and
`../docs/ui_design.md` for product behaviour and visual design.

## Commands

Run commands from `frontend/`.

- `npm run dev` starts Vite. It proxies `/api` to the Go API on port 8009.
- `npm run generate:api` updates `src/api/schema.ts` from the backend OpenAPI
  specification. Commit the generated file; never edit it manually.
- `npm run lint`, `npm run typecheck`, `npm run format:check`, and `npm run build`
  are required for every change.
- `npm run test` runs unit tests. Run `npm run test:e2e` when an implemented
  workflow has browser coverage.

## Implementation rules

- Use relative `/api/v1/...` requests with `credentials: 'include'`; do not
  store or read the HTTP-only session cookie.
- Use the small API request layer and generated OpenAPI types. Do not add Axios,
  a generated API client, or hand-maintained API response types.
- TanStack Query owns API state. Keep URL-backed list filters, sorting, and
  pagination in the URL query string.
- Keep feature-specific code in `src/features/`. Promote components to
  `src/components/` only after a second genuinely similar use.
- Use Tailwind and add shadcn/ui primitives only when a screen needs them.
- The backend is authoritative for authorization and validation. Handle the
  documented API error categories rather than inventing client-side rules.
- Do not implement production packaging or Go embedding; it is explicitly
  deferred in the frontend architecture document.

## Verification

Every screen must include loading, empty, and API-error states. Preserve
keyboard accessibility, clear focus indicators, labels, and the delete-preview
flow required by `ui_design.md`.
