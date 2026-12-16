# gamekey-market

An Eneba-style marketplace for digital game keys, built for the
**Eneba Intern Assignment 2027** (Junior Software Developer).

> **Status:** Slice 2 in progress — schema migrations, deterministic seed data
> and generated placeholder cover art are in place. Authentication arrives next;
> catalog, search, cart and checkout follow as described in [SPEC.md](SPEC.md).

## What it will do

Browse and search products, compare offers from several sellers, add items
to a cart, sign in, pay (simulated, no real money) and receive a digital key.

## Stack

React + TypeScript (Vite) · Go · PostgreSQL

## Requirements

- Node.js 20+
- Go 1.27+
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
make seed                 # load the fictional catalog (idempotent)
make api                  # run the Go API
make web                  # run the Vite dev server
```

The seed is safe to re-run: catalog rows are upserted by natural keys and game
keys are only inserted when missing, so existing/sold keys are never duplicated
or resurrected.

> If your `.env` points at a hosted database (for example Supabase), pass
> `DATABASE_URL="postgres://gamekey:gamekey@localhost:5433/gamekey?sslmode=disable"`
> to `make migrate` and `make seed` when you want to target the local database.

### Placeholder cover art

All product and banner images are original SVGs generated from the seed catalog
and committed under `frontend/public/covers/` — no external image service or
third-party art is used. Re-run `make covers` after changing
`backend/seed/data.go` and commit the updated files.

### Tests

`make test` needs local Postgres running (`make db-up`). It creates and migrates
a separate `gamekey_test` database automatically, then runs the backend tests.
Test helpers truncate application tables and refuse any database whose name
does not end in `_test`; override the connection with `TEST_DATABASE_URL` only
if it still points at a `_test` database.

```bash
make test
make lint
```

## Deployment

Three services, configured only through environment variables:

```
Vercel (React)  ──HTTPS/JSON──►  Render (Go API)  ──SQL──►  Supabase (Postgres)
```

### 1. Database — Supabase

1. Create a project and store the database password safely.
2. Copy the **Session pooler** connection string (port `5432`, IPv4-friendly)
   and append `?sslmode=require&pool_max_conns=5`
   (the connection cap keeps the free tier within its limits).
3. Apply migrations and seed the catalog from your machine. Pass the URL as a
   make argument so it overrides any local `.env`:

   ```powershell
   make migrate DATABASE_URL="postgresql://...pooler.supabase.com:5432/postgres?sslmode=require&pool_max_conns=5"
   make seed    DATABASE_URL="postgresql://...pooler.supabase.com:5432/postgres?sslmode=require&pool_max_conns=5"
   ```

   Migrations are never run automatically by Render; run them manually whenever
   a new migration is added. The seed is idempotent and can be re-run safely.

4. Verify in the Supabase SQL editor that trigram search and row level security
   are in place:

   ```sql
   select extname from pg_extension where extname = 'pg_trgm';

   select tablename, rowsecurity
   from pg_tables
   where schemaname = 'public'
   order by tablename;
   ```

   All 10 application tables (plus `goose_db_version`) should exist and every
   application table should have `rowsecurity = true`. RLS has no policies, so
   the auto-generated Supabase Data API cannot read or write these tables for
   `anon`/`authenticated`; only the Go API, connecting as the table owner,
   accesses them. Optionally disable the Data API in Supabase project settings
   as extra defense in depth.

> Use the session pooler. The transaction pooler (port `6543`) needs
> `default_query_exec_mode=simple_protocol`, because pgx uses prepared
> statements.

### 2. API — Render

The committed [`render.yaml`](render.yaml) is a Blueprint: **New → Blueprint**
and select this repository. Manual equivalents if you prefer a Web Service:

| Setting | Value |
|---|---|
| Root Directory | `backend` |
| Runtime | Go |
| Build Command | `go build -o bin/api ./cmd/api` |
| Start Command | `./bin/api` |
| Health Check Path | `/health` (liveness; stays up when the DB sleeps) |
| Plan | Free |

Environment variables (dashboard → Environment):

| Variable | Value |
|---|---|
| `DATABASE_URL` | Supabase session-pooler string (secret) |
| `CORS_ALLOWED_ORIGINS` | Vercel production URL, e.g. `https://gamekey-market.vercel.app` (secret) |
| `APP_ENV` | `production` |
| `JWT_SECRET` | generated by the blueprint, or a long random value |
| `PORT` | **do not set** — Render provides it |

### 3. Frontend — Vercel

1. **Add New → Project** and import this repository.
2. **Root Directory: `frontend`** (important in this monorepo). Framework
   preset **Vite**; `frontend/vercel.json` sets the build command, output
   directory and SPA rewrite.
3. Environment variable: `VITE_API_BASE_URL` = the Render URL
   (e.g. `https://gamekey-market-api.onrender.com`) for Production and, if
   needed, Preview.
4. Deploy, copy the production URL, then add it to Render's
   `CORS_ALLOWED_ORIGINS` and restart the API.

> Vite inlines `VITE_API_BASE_URL` at build time: changing it requires a new
> Vercel build. CORS origins must match exactly — scheme, host, no trailing
> slash. Each Vercel **preview** deployment has a unique URL, so previews must
> be added to the allow-list individually (or use the production domain).

### 4. Verify the deployment

```bash
curl -i https://<api>.onrender.com/health        # 200, db: ok (liveness)
curl -i https://<api>.onrender.com/api/health    # 200, db: ok (readiness)
curl -i -X OPTIONS https://<api>.onrender.com/api/health \
  -H "Origin: https://<app>.vercel.app"          # Access-Control-Allow-Origin present
```

Open the Vercel URL: the homepage must show **API: ok · database: ok** with no
console errors, including in an incognito window.

### Free-tier notes

- Render free services sleep after inactivity; the first request can take
  30–60 seconds. `/health` wakes the API.
- Supabase free projects pause after long inactivity. The API stays up
  (liveness) and reports `db: error` until the database resumes.
- Run `make test` and `make lint` before every deploy.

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
