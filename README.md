# gamekey-market

An Eneba-style marketplace for digital game keys, built for the
**Eneba Intern Assignment 2027** (Junior Software Developer).

> **Status:** Step 0 complete — foundation and hello-world (API + frontend +
> local Postgres). The catalog, search, cart and checkout arrive in later
> slices as described in [SPEC.md](SPEC.md).

## What it will do

Browse and search products, compare offers from several sellers, add items
to a cart, sign in, pay (simulated, no real money) and receive a digital key.

## Stack

React + TypeScript (Vite) · Go · PostgreSQL

## Requirements

- Node.js 20+
- Go 1.24+
- Docker Desktop (local PostgreSQL)
- GNU Make (`winget install ezwinports.make` on Windows)

## Local development

```bash
cp .env.example .env      # optional: override defaults
make install              # install frontend dependencies
make dev                  # Postgres + API + frontend in separate windows
```

- Frontend: <http://localhost:5173>
- API health: <http://localhost:8080/health> → `{"status":"ok","db":"ok"}`

> Local PostgreSQL is published on port **5433** because port 5432 may already
> be used by a system-wide PostgreSQL service. Change `POSTGRES_PORT` and
> `DATABASE_URL` in `.env` if you prefer another port.

Run pieces separately if you prefer separate terminals:

```bash
make db-up                # start Postgres in Docker
make migrate              # apply migrations
make api                  # run the Go API
make web                  # run the Vite dev server
```

Test and lint before committing:

```bash
make test
make lint
```

## Deployment

| Part | Platform | Environment variables |
|------|----------|-----------------------|
| Database | Supabase | — (copy the connection string) |
| API | Render | `DATABASE_URL` (append `?sslmode=require`), `CORS_ORIGIN`, `JWT_SECRET`, `PORT` |
| Frontend | Vercel | `VITE_API_BASE_URL` = deployed API URL |

After creating the Supabase project, run the migrations against it:

```bash
DATABASE_URL="<supabase-connection-string>?sslmode=require" make migrate
```

## Documentation

- [SPEC.md](SPEC.md): scope, architecture, data model and decisions
- [AGENTS.md](AGENTS.md): instructions for AI coding agents
- [docs/design-tokens.md](docs/design-tokens.md): styling tokens (placeholder)
- [docs/ai-notes.md](docs/ai-notes.md): curated AI-usage notes

## Built with AI agents

This project is built with AI coding agents. The rules the agents follow are
in [AGENTS.md](AGENTS.md), and the full conversation logs will be published
in `docs/chat-logs/`.

## Disclaimer

Not affiliated with Eneba. All products, keys and sellers are fictional, and
no real payments are processed.
