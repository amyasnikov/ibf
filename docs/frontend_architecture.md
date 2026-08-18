# IaCinator Frontend Architecture

## Purpose and status

This document fixes the technical decisions for the first IaCinator frontend.
It complements [the UI design](ui_design.md), which defines the product
experience, screens, and workflows. It is the implementation contract for
humans and AI agents.

Status: approved initial direction. Revisit a decision only when a concrete
MVP requirement no longer fits it.

## Goals

- Build the desktop-first SPA described in `ui_design.md` against the existing
  Go REST API.
- Keep the frontend easy for AI agents to change safely and consistently.
- Reuse accessible, polished primitives instead of designing basic controls
  repeatedly.
- Keep the API contract typed and generated from the backend's OpenAPI spec.

## Non-goals

- Server-side rendering, a frontend backend-for-frontend, or a second
  authentication system.
- A custom design-system package.
- Mobile-first work, a dark theme, dashboards, or a full IDE editor. These are
  explicitly outside the MVP in `ui_design.md`.

## Chosen stack

| Concern | Choice | Reason |
| --- | --- | --- |
| Language | TypeScript | Catches API and UI mistakes before runtime. |
| UI runtime | React | Mature SPA ecosystem and strong AI tooling. |
| Build/dev server | Vite | Fast, simple SPA development and an API proxy. |
| Routing | React Router | Client-side routes match the stable route map. |
| Server state | TanStack Query | Caching, loading/error states, invalidation, and job polling. |
| Styling | Tailwind CSS | Direct, consistent implementation of the specified visual system. |
| UI primitives | shadcn/ui and Lucide icons | Accessible source-owned controls with a restrained operational style. |
| API types | `openapi-typescript` | Generated from the backend OpenAPI document. |
| Package manager | npm | Present with Node.js and sufficient for one frontend package. |
| Formatting/linting | Prettier and ESLint | Deterministic code style and common React checks. |
| Browser testing | Playwright | Verifies the user journeys that matter with the real UI. |

Use Node.js 18.19.1, which is the current project baseline. The scaffold pins
the exact version in `frontend/.nvmrc` and commits `frontend/package-lock.json`.
Upgrade Node and the frontend toolchain together in a dedicated maintenance
change; do not allow an unpinned transitive dependency to raise the runtime
requirement implicitly.

### Deliberate omissions

- Use the browser `fetch` API. Do not add Axios.
- Do not add Redux, Zustand, or another global client-state store. Auth and UI
  state fit React context; API state belongs in TanStack Query.
- Do not add a form framework initially. Native controls plus server-side
  validation are enough for the visual resource-template editor and generated
  Resource Block forms. Reconsider React Hook Form only if repetition becomes
  a measured maintenance problem.
- Keep CodeMirror and YAML parsing limited to data files and structured raw
  values such as validator context. Resource-template fields use native visual
  controls.
- Do not add a component merely because a library can provide it. Add only the
  shadcn/ui primitives used by an implemented screen.

## Application boundary and deployment

The frontend lives in a new top-level `frontend/` directory and is built as a
client-rendered SPA. The Go backend remains the only application API.

### Local development

The browser calls relative paths only, for example `fetch('/api/v1/tenants')`.
The Vite development server proxies `/api` to `http://127.0.0.1:8009`.
This makes local requests same-origin from the browser's perspective and keeps
the existing session-cookie authentication working without CORS configuration.

### Production packaging

`make build-prod` installs the locked frontend dependencies, builds the SPA,
and embeds the generated files in the Go executable at `dist/iacinator`. The
`runweb` command serves the API and frontend from the same address. Local
development continues to use the Vite server and its API proxy.

The Go server returns `index.html` for client-side application routes so that
direct navigation and browser refreshes work with React Router. Missing static
files and unknown API, Swagger, or health routes return 404. Vite's hashed
files under `/assets/` are cached for one year as immutable; `index.html` and
other non-hashed files use `Cache-Control: no-cache`.

## API integration

The source of truth is `backend/internal/api/rest/swagger.json`, exposed by the
running application as `/api/v1/swagger/openapi.json`.

- `npm run generate:api` generates TypeScript schema types from that file into
  `frontend/src/api/schema.ts`.
- The generated file is committed. Regenerate it whenever the backend API
  changes, and do not hand-edit it.
- A small handwritten request function owns the base path, JSON encoding,
  `credentials: 'include'`, and normalized API errors.
- Endpoint functions remain small and feature-local. Do not generate a large
  API client, custom hooks, or a second domain model.
- API errors follow the categories in `ui_design.md`: authentication redirects
  to login; authorization preserves loaded data but disables the action;
  validation shows global and field errors where possible.

The session cookie is HTTP-only. Frontend code must never attempt to read or
store it in local storage. On a cold app load, call `GET /api/v1/users/me` to
hydrate the authenticated user. Login and logout use the existing REST
endpoints and invalidate that user query.

## State and data rules

- TanStack Query owns REST data, including loading, error, retry, and cache
  invalidation behaviour.
- Query keys include entity IDs and list URL parameters.
- Foreign-entity pickers use Tom Select virtual scrolling over TanStack Query.
  Their keys include entity type, relationship scope, search text, and page;
  each API request uses `size=10`.
- List-screen `page`, `size`, `sort`, `q`, and filters are read from and
  written to the URL query string. This implements the shareable-table-state
  requirement in `ui_design.md`.
- Mutations invalidate only the affected detail/list queries after success.
- A job poller fetches `GET /api/v1/jobs/:id` while a job is `pending` or
  `running`, stops on a terminal state, and invalidates the affected tenant or
  provider/data-source data. It resumes active work from each entity's
  `locked_by_job` link and exposes confirmed cancellation through
  `POST /api/v1/jobs/:id/cancel`.
- Do not cache authorization decisions separately from API responses. The API
  is authoritative; client role inference only controls initial affordances.

## Code organisation

Start with this small structure and add directories only when a real feature
needs them:

```text
frontend/
  src/
    api/             # generated schema, request function, endpoint helpers
    app/             # providers, router, app shell, auth bootstrap
    components/      # shared application components
      ui/            # shadcn/ui source-owned primitives
    features/        # feature-local views, queries, and forms
    pages/           # route-level composition only
```

Feature-specific code stays with its feature. Promote a component to
`components/` only after a second, genuinely similar use. The reusable
components named in `ui_design.md`—such as Server Table, Delete Preview Modal,
Status Badge, and Job Status Poller—are the expected shared boundary.

## Design and accessibility rules

Implement the visual system in `ui_design.md` with a small set of CSS variables
for semantic colours, spacing, borders, and status colours. Tailwind utilities
consume those variables; do not create arbitrary per-screen palettes.

Every implemented screen must provide:

- a labelled loading state, empty state, and API-error state;
- visible keyboard focus and semantic labels for controls;
- keyboard-operable dialogs, menus, and forms;
- text or tooltips in addition to colour for status and disabled actions; and
- the requested destructive-action delete preview flow.

Use shadcn/ui dialogs, menus, selects, and tooltips rather than custom versions
unless the UI design requires a materially different interaction.

## Quality gates

The scaffold provides these commands:

```text
npm run dev
npm run generate:api
npm run lint
npm run typecheck
npm run format:check
npm run build
npm run test
npm run test:e2e
```

Every frontend change must pass `lint`, `typecheck`, and `build`. Run focused
unit tests when adding non-trivial client logic. Run the relevant Playwright
journey for changes to authentication or a completed workflow; it should use a
real local API and seeded data, not a mocked replacement API.

The frontend `.gitignore` must exclude `node_modules/`, `dist/`, and local
environment files. Never commit credentials or API session data.

## AI implementation workflow

AI tasks must be bounded to a vertical slice, not a request to build the entire
document. Each task states the route(s), API calls, expected states, reusable
components, and verification command.

Before adding a dependency, an AI agent must identify the implemented screen
that needs it and prefer the platform, existing dependencies, or a small shared
component first. It must not refactor unrelated features while delivering a
screen.

Visual review is part of completion: inspect the implemented route at a
desktop viewport and correct obvious layout, hierarchy, empty-state, and
disabled-state defects before moving to the next slice.

## Implementation sequence

1. Scaffold `frontend/`, tooling, the local `/api` proxy, API type generation,
   and the frontend-specific `AGENTS.md`. - implemented
2. Implement authentication bootstrap, login/logout, protected routing, app
   shell, sidebar, and reusable status/error primitives. - implemented
3. Implement the customer vertical slice: available tenants, tenant detail,
   Resource Blocks, diff/apply actions, and job polling.
4. Implement infra configuration and templates, then data sources/files.
5. Implement jobs and administration screens.
6. As a final, separately designed deployment task, embed the compiled SPA in
   the Go application.

Do not start later phases before the preceding flow works end-to-end with the
real backend.
