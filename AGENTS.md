# AGENTS.md — gamekey-market

Instructions for AI coding agents working in this repository.
**Read this file and `SPEC.md` before making any change.** If they conflict with a request, stop and ask.

## 1. Project snapshot

An Eneba-style marketplace for digital keys (assignment for a Junior Software Developer position). Visitors browse, search, compare seller offers, add to a cart, sign in, pay (simulated) and receive a digital key. Scope, priorities and decisions are defined in `SPEC.md`.

**The human owner is a junior developer who must be able to explain every line of code in an interview.** Prefer simple, readable code over clever abstractions. Briefly explain what you did and why.

## 2. Stack

- **Frontend:** React + TypeScript (strict), Vite, React Router, TanStack Query, CSS Modules + CSS variables (design tokens).
- **Backend:** Go, `chi`, `pgx`, `goose` migrations, `golang-jwt`, `bcrypt`. REST + JSON.
- **Database:** PostgreSQL with the `pg_trgm` extension.
- **Local dev:** Docker Compose (Postgres) + Makefile.
- **Hosting:** Vercel (frontend), Render (backend), managed free-tier Postgres.

Do **not** add a new dependency, framework or service without asking first and explaining why it is needed.

## 3. Repository layout

```
gamekey-market/
├─ AGENTS.md  SPEC.md  README.md  Makefile  docker-compose.yml
├─ docs/
│  ├─ ai-notes.md            # curated notes per slice (see §10)
│  ├─ chat-logs/             # full exported agent conversations (.md)
│  └─ design-tokens.md
├─ backend/
│  ├─ cmd/api/main.go
│  ├─ internal/
│  │  ├─ auth/  catalog/  search/  offers/  home/  orders/  payments/  keys/
│  │  └─ platform/           # config, db, http helpers, middleware
│  ├─ migrations/
│  └─ seed/
└─ frontend/
   └─ src/
      ├─ app/                # router, providers, layout
      ├─ features/           # home, store, search, product, cart, checkout, auth, orders
      └─ shared/             # api client, ui components, styles/tokens.css, hooks
```

## 4. Commands

Create these Makefile targets in Slice 0 and keep them working:

```
make dev        # run db + api + frontend for local development
make db-up      # start local Postgres
make migrate    # apply migrations
make seed       # load seed data
make test       # backend + frontend tests
make lint       # go vet/gofmt + eslint + tsc --noEmit
```

Run `make test` and `make lint` before reporting a task as done.

## 5. How to work (workflow)

1. **Plan first.** For any non-trivial task, write a short plan (files to touch, approach, risks) and wait for approval before implementing.
2. **One vertical slice per task** (DB → API → UI). Keep changes small and focused; do not refactor unrelated code.
3. **Show what you changed.** End each task with: what was done, how to run/verify it, and any assumptions or open questions.
4. **Explain on request.** When asked, explain the code in plain language, aimed at a junior developer, including *why* a design was chosen.
5. **Ask when unsure.** If the spec is ambiguous, ask instead of guessing. Record resolved questions as decisions in `SPEC.md` (§14).
6. **Respect priorities.** P0 before P1 before P2. Do not build out-of-scope items from `SPEC.md` §2.

## 6. Backend conventions (Go)

- Layering per module: `handler` (HTTP + validation) → `service` (business rules) → `repository` (SQL). No SQL in handlers; no business rules in repositories.
- Always pass `context.Context`; return errors with `%w` wrapping; never ignore errors.
- Money is **integer cents**. Never use floats for money.
- All SQL is **parameterized**. Never build SQL by string concatenation.
- Consistent error response: `{ "error": { "code": "...", "message": "..." } }` with correct HTTP status codes.
- Migrations: never edit an already-applied migration; add a new one.
- Keep functions small; format with `gofmt`; pass `go vet`.

## 7. Frontend conventions (React + TypeScript)

- `strict` TypeScript; **no `any`**. Type all API responses in `shared/api`.
- Server state through TanStack Query; local UI state through React state. No global state library unless approved.
- Feature folders own their components, hooks and API calls.
- **Styling uses design tokens only** (`tokens.css`). No hardcoded colors, font sizes or spacing in feature code.
- Every data-driven view must handle **loading, error and empty** states. Homepage blocks fail independently.
- No `dangerouslySetInnerHTML`. Accessible basics: semantic HTML, labels on inputs, keyboard-usable controls, alt text.
- Filters, sort, page and search query live in the **URL query string**.

## 7.1 Domain rules (non-negotiable)

- **Never trust the client for money.** Prices, stock and totals are computed server-side from the database. Requests carry only `offer_id` and `quantity`.
- **Key allocation must be concurrency-safe:** use a transaction with `SELECT … FOR UPDATE SKIP LOCKED`. Two buyers must never receive the same key.
- **Checkout is two-phase:** create order (reserve keys, 10 min) → pay (deliver keys or release). Reservations expire lazily.
- **Idempotency:** `POST /orders` requires an `Idempotency-Key`; repeats return the original result.
- **Order ownership:** a user can only read their own orders and keys.
- **Homepage content is never hardcoded in the frontend.** Every block reads from its own backend endpoint.
- **Never store card data.** The fake payment provider only reads the number to decide the outcome and discards it.

## 8. Security checklist

- No secrets in code or git. Use environment variables; commit only `.env.example`.
- Hash passwords with bcrypt; never log passwords, tokens or keys.
- Validate and sanitize all input at the handler boundary.
- CORS limited to the configured frontend origin.
- Authorization checks live in the service layer, not only in routing.

## 9. Testing

- Backend integration tests run against a real Postgres test database.
- **Must-have tests:** concurrent key allocation, price tampering ignored, idempotent order creation, protected routes, order ownership, search cases (exact, partial, prefix, typo, transposed, missing letter, no results).
- Write or update tests in the **same task** as the code they cover.
- A bug fix starts with a failing test that reproduces it.

## 10. Git and AI-usage logging

- Small commits, one logical change each. Conventional Commit style: `feat(search): add trigram suggestions`.
- Do not commit generated files, build artifacts or secrets.
- At the end of each task, **draft an entry for `docs/ai-notes.md`**: what was requested, what you produced, assumptions made, and anything the owner should double-check. The owner edits it to add what they rejected or changed.
- Full conversation logs are exported by the owner to `docs/chat-logs/`. Remind the owner to export at the end of each working session.

## 11. Definition of done

A task is done only when:

- [ ] It meets the acceptance criteria in `SPEC.md`.
- [ ] `make test` and `make lint` pass.
- [ ] Loading, error and empty states are handled (UI work).
- [ ] No hardcoded content, colors or secrets.
- [ ] It runs locally and does not break the deployed configuration (env vars documented).
- [ ] You have summarized the change and how to verify it.

## 12. Do NOT

- Do not expand scope or add features not in `SPEC.md`.
- Do not add dependencies or services without approval.
- Do not use real third-party brand assets, logos or copyrighted game art; use original placeholders.
- Do not rewrite large parts of the codebase when a small change is enough.
- Do not skip tests or silence linters to make a task "pass".
- Do not make architectural decisions silently; propose them and wait for approval.