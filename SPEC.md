# SPEC — gamekey-market (Eneba-style Digital Key Marketplace)

> **Status:** DRAFT v0.1 · **Author:** Darwin · **Last updated:** 2026-12-12
> **Context:** Eneba Intern Assignment 2027 (Junior Software Developer). Time-box: 7 days.
>
> This document is the source of truth for **scope** and **technical decisions**. Any change of scope must be recorded in the Decision Log (§14). Items marked `TODO` are to be filled in during Day 1.

---

## 1. Goal

Build a marketplace web application styled after eneba.com where a visitor can browse and search digital products, compare offers from several sellers, add products to a cart, sign in, pay (simulated, no real money) and receive the digital key they bought.

The brief states that *a few features done extensively beat many features done minimally*, and that scope is mine to decide and justify. This spec makes those choices explicit.

### 1.1 Where I go deep (depth bets)

| # | Area | Why |
|---|------|-----|
| 1 | **Purchase pipeline integrity** (cart → checkout → payment → key delivery) | It is the core of a key marketplace; the interesting engineering problems live here (server-side pricing, concurrency, idempotency). |
| 2 | **Search quality** (typos, partial names, ranking, suggestions) | Explicitly required, and easy to do badly. |
| 3 | **Offer comparison on the product page** | The defining feature of a marketplace vs. a shop. |
| 4 | **Homepage as independent data blocks** | Explicitly required: each block has its own backend source; nothing hardcoded in the frontend. |

### 1.2 Where I stay deliberately simple

Authentication (solid but basic), visual styling (design tokens + a core set of components rather than pixel-perfect everything), admin tooling (none), and anything not in the brief.

---

## 2. Non-goals (out of scope)

- Seller dashboard, admin panel, product/offer management UI (data comes from a seed script).
- Real payments, refunds, invoices, taxes, multi-currency (single currency: **EUR**).
- Email verification, password reset, OAuth/social login, 2FA.
- Reviews, wishlists, recommendations, notifications.
- i18n / localization, SSR/SEO, native mobile apps. (The web app **is** responsive.)
- Real inventory sync from sellers; keys come from the seed.

---

## 3. Guiding principles

1. **Explainable over clever.** Every line must be explainable by me in an interview. Prefer simple, boring solutions.
2. **Vertical slices.** Deliver end-to-end features (DB → API → UI) one at a time, so something always works.
3. **Never trust the client.** Prices, stock and totals are always computed server-side.
4. **Deploy early.** A deployed "hello world" exists by Day 2; every later slice is deployed.
5. **Everything dynamic comes from the backend.** No hardcoded products, banners or homepage content in the frontend.
6. **Log AI usage from Day 1.** Full agent conversations are a required deliverable (see §13).

---

## 4. Functional scope

Priority: **P0** = must ship · **P1** = should ship if time allows · **P2** = nice to have.

### 4.1 Store (catalog) — P0

- Paginated listing of **all** products (24 per page).
- **Filters:** platform (multi-select), region (multi-select), price range (min/max), product type.
- **Sort:** relevance (only when a search query is present), price low→high, price high→low, best selling, newest, name A–Z.
- **Search by name** within the store.
- All state (filters, sort, page, query) is stored in the **URL query string** (shareable, back-button safe).
- Product card shows the **cheapest available offer** ("from €X"), platform, region and discount badge when applicable.
- Empty and error states handled.

**Acceptance:** applying `platform=PC&price_max=20&sort=price_asc` returns only matching products, ordered correctly, and the URL reproduces the same view on reload.

### 4.2 Homepage — P0

The page is assembled from independent blocks. **Each block has its own endpoint, its own query/table, and its own loading and error state.** If one block fails, the others still render.

| Block | Source | Priority |
|-------|--------|----------|
| Hero banner carousel | `banners` table | P0 |
| Best sellers | `products.sales_count` | P0 |
| Deals | biggest discount vs. product list price | P0 |
| New arrivals | `products.created_at` / release date | P1 |
| Block layout/order | `GET /api/home/layout` returns ordered block descriptors; frontend renders by type | P1 |

**Acceptance:** changing a row in `banners` (or reordering blocks via layout) changes the homepage with **no frontend change or redeploy**.

### 4.3 Search — P0

- Search box in the header on **every page**.
- **Suggestions dropdown** while typing (debounced, top 6).
- **Results page** (`/search?q=`) reusing the store listing and filters.
- **Typo and partial-name tolerance** (see §8).

**Acceptance (examples, fictional titles):** `frost` finds "Frostbound Kingdoms"; `kingdoom` (typo) finds "Frostbound Kingdoms"; `fro` returns prefix matches.

### 4.4 Product page — P0

- Cover image, title, platform, region, genre, release date, description.
- **Offers table:** seller name, seller rating, price, availability, "Add to cart". Sorted by price; cheapest offer highlighted.
- Region/platform notice near the buy action.
- Out-of-stock offers shown as unavailable (not hidden).

### 4.5 Cart — P0

- **Client-side cart**, persisted in `localStorage`; items are `{offer_id, quantity}`.
- Guests can add items; **sign-in is required at checkout**, not before.
- Quantity limited by available stock; totals displayed (informational only — the server recalculates).

### 4.6 Checkout, payment and key delivery — P0

Two-phase flow (see §9):

1. **Create order** (auth required): server re-reads prices and stock, **reserves** keys for a limited time.
2. **Pay:** simulated payment provider. On success keys are marked sold and delivered; on failure reservations are released.

- Simulated card form using test-mode conventions: `4242 4242 4242 4242` → success; `4000 0000 0000 0002` → declined. **Card data is never stored.**
- Order confirmation page shows the purchased keys (reveal on click).
- Idempotency: submitting the same order twice never charges or allocates keys twice.

**Acceptance:** two buyers racing for the last key → exactly one gets it. A tampered price in the request is ignored.

### 4.7 Authentication — P0

- Register, login, logout, "who am I".
- Protected routes: checkout, order history, order detail. Redirect to login and return to the intended page afterwards.
- Passwords hashed with bcrypt; basic validation (valid email, password ≥ 8 chars).

### 4.8 Order history — P0

- List of the user's orders (status, date, total); detail page with keys. Users can only see **their own** orders.

### 4.9 Eneba styling — P0

See §11.

---

## 5. Architecture

```
┌────────────────────┐   HTTPS / JSON (REST)   ┌──────────────────────────────┐
│  React + TS (Vite) │ ──────────────────────► │  Go API (modular monolith)   │
│  Vercel            │                         │  Render                      │
└────────────────────┘                         │  modules: auth, catalog,     │
                                               │  search, offers, home,       │
                                               │  orders, payments, keys      │
                                               └──────────────┬───────────────┘
                                                              │ SQL
                                                    ┌─────────▼──────────┐
                                                    │ PostgreSQL         │
                                                    │ (managed free tier)│
                                                    └────────────────────┘
```

| Layer | Choice |
|-------|--------|
| Frontend | React + TypeScript (strict), Vite, React Router, TanStack Query, CSS Modules + CSS variables (design tokens) |
| Backend | Go, `chi` router, `pgx` for Postgres, `goose` for migrations, `golang-jwt`, `bcrypt` |
| API style | REST + JSON |
| Database | PostgreSQL (+ `pg_trgm` extension) |
| Local dev | Docker Compose for Postgres; `Makefile` for common commands |
| Hosting | Frontend: Vercel · Backend: Render · DB: Supabase (managed Postgres) |

**Backend layering (per module):** `handler` (HTTP, validation) → `service` (business rules) → `repository` (SQL). Handlers never contain SQL; repositories never contain business rules.

**Homepage "services":** each block is its own backend module with its own handler and repository. They are separate *services* in the code-boundary sense (independently owned data and endpoints), deployed together as a modular monolith. Splitting them into separate deployables would add operational cost without benefit at this scale; this is recorded in the Decision Log.

---

## 6. Data model

Prices are stored as **integer cents** (`*_cents`). IDs are UUIDs unless noted.

| Table | Key columns | Notes |
|-------|-------------|-------|
| `users` | `id`, `email` (unique), `password_hash`, `display_name`, `created_at` | |
| `platforms` | `id`, `slug`, `name` | e.g. PC, Xbox, PlayStation, Switch |
| `regions` | `id`, `code`, `name` | e.g. GLOBAL, EU, US |
| `products` | `id`, `slug` (unique), `name`, `description`, `type`, `genre`, `cover_url`, `platform_id`, `region_id`, `release_date`, `list_price_cents`, `sales_count`, `created_at` | A product is a specific title **on a platform in a region**. `list_price_cents` is the reference price used for discounts. |
| `sellers` | `id`, `name`, `rating`, `created_at` | |
| `offers` | `id`, `product_id`, `seller_id`, `price_cents`, `active`, `created_at` | One seller's offer for a product. Stock is **derived** from available keys. |
| `game_keys` | `id`, `offer_id`, `key_value`, `status` (`available`/`reserved`/`sold`), `reserved_until`, `order_item_id`, `created_at` | |
| `banners` | `id`, `title`, `subtitle`, `image_url`, `link_url`, `position`, `active`, `starts_at`, `ends_at` | |
| `orders` | `id`, `user_id`, `status` (`pending`/`paid`/`failed`/`fulfilled`), `total_cents`, `payment_ref`, `idempotency_key` (unique per user), `created_at` | |
| `order_items` | `id`, `order_id`, `offer_id`, `product_id`, `product_name`, `unit_price_cents`, `quantity` | Name and price are **snapshots** so history survives catalog changes. |

**Indexes (minimum):** GIN trigram index on `products.name`; B-tree on `products(platform_id, region_id)`, `offers(product_id, price_cents)`, `game_keys(offer_id, status)`, `orders(user_id, created_at)`.

**Seed data:** fictional titles and generated placeholder cover art (no third-party IP), ~60–100 products, 2–5 offers per product, enough keys per offer, 3–5 banners, a handful of sellers.

---

## 7. API surface (REST)

Base path `/api`. JSON in/out. Errors use a consistent shape: `{ "error": { "code": "...", "message": "..." } }`.

**Public**

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/health` | Liveness (also used to wake the free-tier server); always 200 while the process is up |
| GET | `/api/health` | Readiness; checks the database and returns 503 when it is unreachable |
| GET | `/home/layout` *(P1)* | Ordered list of homepage blocks |
| GET | `/home/banners` | Hero banners |
| GET | `/home/best-sellers` | Best-selling products |
| GET | `/home/deals` | Biggest discounts |
| GET | `/home/new-arrivals` *(P1)* | Newest products |
| GET | `/products` | List/search: `q, platform, region, price_min, price_max, type, sort, page, page_size` |
| GET | `/products/{slug}` | Product details |
| GET | `/products/{slug}/offers` | Offers for a product |
| GET | `/search/suggestions?q=` | Top suggestions |
| GET | `/filters` | Available platforms, regions, price bounds |
| POST | `/auth/register` | Create account |
| POST | `/auth/login` | Returns JWT |

**Authenticated**

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/auth/me` | Current user |
| POST | `/orders` | Create order + reserve keys (requires `Idempotency-Key` header) |
| POST | `/orders/{id}/pay` | Simulated payment; delivers keys on success |
| GET | `/orders` | Order history |
| GET | `/orders/{id}` | Order detail (+ keys if fulfilled; owner only) |

---

## 8. Search design

- **Engine:** PostgreSQL `pg_trgm` (trigram similarity) — no extra service to deploy or explain.
- **Matching:** `name ILIKE '%q%'` (partial) **OR** `similarity(name, q) > threshold` (typos). Threshold tuned against the test cases below.
- **Ranking:** exact match > prefix match > substring > similarity score; ties broken by `sales_count`.
- **Suggestions:** same logic, limited to 6, returning `name`, `slug`, `platform`.
- **Input handling:** trim, collapse whitespace, case-insensitive, minimum 2 characters.
- **Test cases** (kept as automated tests): exact, partial, prefix, one-letter typo, transposed letters, missing letter, no results.
- **Risk:** the free-tier database may not allow `pg_trgm`. Verified on Day 1 when choosing the provider; fallback is `ILIKE` + application-side fuzzy ranking.

---

## 9. Checkout and key delivery design

```
Cart (client) ──► POST /orders ──► validate + price from DB ──► reserve keys (10 min)
                                                                      │
                  POST /orders/{id}/pay ──► payment provider (simulated)
                                     ├─ success ──► keys = sold, order = fulfilled, sales_count++
                                     └─ failure ──► keys released, order = failed
```

- **Server-side pricing:** the request contains only `{offer_id, quantity}`. Unit prices, availability and totals are read from the database.
- **Concurrency-safe allocation:** keys are selected inside a transaction with `SELECT … FOR UPDATE SKIP LOCKED`, so two buyers can never receive the same key.
- **Reservations expire lazily:** a `reserved` key whose `reserved_until` is in the past is treated as available during allocation (no background job needed).
- **Idempotency:** `Idempotency-Key` header stored on the order; a repeated request returns the original result.
- **Payment abstraction:** a `PaymentProvider` interface with a `FakeProvider` implementation, so a real provider (e.g. a test-mode integration) could be swapped in without touching order logic.
- **Order states:** `pending → paid → fulfilled`, or `pending → failed`.

---

## 10. Authentication and security

- bcrypt password hashing; JWT (HS256) with 24 h expiry, sent as `Authorization: Bearer`.
- All SQL is parameterized. Input validated in handlers. CORS uses an exact allow-list from `CORS_ALLOWED_ORIGINS` (comma-separated); the Vercel production origin is the only one in production by default.
- Authorization checks in the service layer: a user can only access their own orders.
- Secrets only via environment variables; `.env` is git-ignored; `.env.example` is committed.
- **Known shortcut:** JWT stored in `localStorage` (simple across Vercel/Render domains; exposed to XSS). A production system would prefer httpOnly cookies with CSRF protection. Recorded in §14.

---

## 11. Eneba styling approach

I do not guess the visual language; I **extract it** on Day 1 from eneba.com and encode it as design tokens.

1. Inspect eneba.com and capture: colors, typography, spacing scale, border radii, shadows, breakpoints.
2. Store tokens in `frontend/src/shared/styles/tokens.css` and document them in `docs/design-tokens.md`.
3. Build a small shared component set that every screen uses: Header (with search), Footer, Button, Input, ProductCard, PriceTag/DiscountBadge, FilterSidebar, OffersTable, Skeleton, Modal/Dropdown.
4. **No hardcoded colors or spacing** in feature code — tokens only.

| Token group | Values |
|-------------|--------|
| Colors (background, surface, primary, accent, text, muted, success, error) | `TODO` |
| Typography (family, sizes, weights) | `TODO` |
| Spacing scale / radii / shadows | `TODO` |
| Breakpoints | `TODO` |

Cover art and logos in the app are original placeholders; I replicate the *style*, not third-party brand assets.

---

## 12. Testing strategy

| Level | What | Priority |
|-------|------|----------|
| Backend integration (real test DB) | Concurrent key allocation (two buyers, one key); price tampering ignored; idempotent order creation; protected routes; order ownership | P0 |
| Backend unit | Search ranking and typo cases; order state transitions; validation | P0 |
| Frontend | Core components and URL ↔ filter state | P1 |
| E2E (Playwright) | Happy path: search → product → cart → login → pay → key | P2 |
| Manual QA checklist | Run before each deploy and before submission | P0 |

---

## 13. How AI is used in this project

The brief asks to understand *how* I use AI. My approach:

- **Roles:** I own scope, architecture and every decision. The agent implements one vertical slice at a time from a written plan.
- **Workflow:** plan first → I review/adjust the plan → implement → I read every diff, run the code and tests → I ask the agent to explain anything I cannot explain myself → commit.
- **Rule:** no code is merged that I cannot explain.
- **Full logs:** complete agent conversations (prompts and responses) are exported to `docs/chat-logs/` as `.md` at the end of every working session. Export is verified on Day 1.
- **Curated notes:** `docs/ai-notes.md` records, per slice: what I asked for, what the agent produced, what it got wrong or I rejected, and what I changed. This shows judgment, not just usage.
- **Guardrails for the agent:** see `AGENTS.md`.

---

## 14. Decision log

| # | Decision | Alternatives considered | Reason |
|---|----------|-------------------------|--------|
| D1 | **Go** backend | PHP (Laravel/Symfony) | Statically typed (close to my Java background), simple single-binary deployment on free tiers. *(Revisit only on Day 1.)* |
| D2 | **PostgreSQL** | MySQL, MongoDB | Relational model fits orders/keys; transactions and `SKIP LOCKED` are central; `pg_trgm` covers search. |
| D3 | Search via **`pg_trgm`** | Meilisearch, Typesense, Elasticsearch | No extra service to host/justify; adequate for the dataset size. |
| D4 | **REST** | GraphQL | Simpler to build, test and explain in the time-box. |
| D5 | **Modular monolith**, homepage blocks as separate modules/endpoints | Microservices | Same data-ownership benefit without operational overhead. |
| D6 | **Client-side cart**, server re-prices at checkout | Server-side cart | Fewer endpoints; the server is the authority on price anyway. |
| D7 | **Two-phase checkout** (reserve → pay) | Single transaction incl. payment | Avoids holding DB locks during the payment call; models real providers. |
| D8 | **Simulated payment** behind an interface | Stripe test mode | Saves time; interface keeps a real provider swappable. |
| D9 | **JWT in localStorage** | httpOnly cookies | Avoids cross-domain cookie issues between Vercel and Render; tradeoff documented. |
| D10 | **CSS Modules + tokens** | Tailwind, component library | Few dependencies; tokens map directly to the Eneba style extraction. |
| D11 | **Fictional seed data** | Real game titles/art | Avoids third-party IP; sufficient for demonstrating features. |
| D12 | **Single currency (EUR)** | Multi-currency | Out of scope; integer cents keep money math safe. |
| D13 | **Supabase** for managed Postgres | Neon, Render Postgres | Owner choice; free tier supports `pg_trgm`, which the search design depends on. Resolves the §5 hosting TODO. |
| D14 | **Liveness vs readiness**: `/health` always 200, `/api/health` 503 when the DB is down; CORS allow-list via `CORS_ALLOWED_ORIGINS` | Single health endpoint, wildcard CORS | Render health checks must not restart-loop the API when the free-tier database sleeps; exact origins keep CORS narrow across Vercel/Render domains. |
| D15 | **Row Level Security enabled with no policies** on all application tables | Leaving RLS off; adding policies | The frontend never calls Supabase directly; only the Go API connects as the table owner (which bypasses RLS). No policies deny `anon`/`authenticated` via Supabase's auto-generated Data API, protecting `users.password_hash` and `game_keys`. |
| D16 | **Deterministic, idempotent seed** (upsert catalog by natural keys, insert keys with `ON CONFLICT DO NOTHING`) and **static generated SVG covers** committed under `frontend/public/covers` via `make covers` | Random seed data; runtime image service | Re-running `make seed` never duplicates rows or resurrects sold keys; committed SVG placeholders need no extra hosting/API and avoid third-party art. Integration tests use a separate `gamekey_test` database with a `_test` suffix guard. |
| D17 | Product `type` ∈ `game`/`dlc`/`bundle`; `genre` from a fixed list (Action, Adventure, RPG, Strategy, Simulation, Horror, Sports), both enforced with DB `CHECK` constraints | Free-text type/genre | Keeps filters and seeding consistent; the database rejects invalid values even if code changes later. |

---

## 15. Known shortcuts and risks

| Item | Impact | Mitigation |
|------|--------|------------|
| Keys stored as plain text | Not production-grade | Documented; production would encrypt at rest |
| JWT in `localStorage` | XSS exposure | Documented; strict input handling, no `dangerouslySetInnerHTML` |
| No rate limiting / password reset / email verification | Out of scope | Documented |
| Free-tier cold starts | First request is slow | Loading state + `/health` warm-up; note in README |
| Free-tier DB limits / `pg_trgm` availability | Could block search design | Verify on Day 1 before committing |
| Scope creep | Misses the 7-day deadline | P0/P1/P2 discipline; cut P1/P2 first |

---

## 16. Delivery plan (7 days)

| Day | Focus | Exit criteria |
|-----|-------|---------------|
| 1 | Spec, design tokens, repo, AI-log export verified, hello-world deployed (front + API + DB) | Public URL answers `/health`; frontend reaches API |
| 2 | Schema, migrations, seed, auth | Register/login works; seed loads |
| 3 | Store: listing, filters, sort, URL state | Acceptance in §4.1 passes |
| 4 | Search + product page with offers | Acceptance in §4.3 passes; offers table live |
| 5 | Cart, checkout, simulated payment, key delivery, order history | Full purchase works; concurrency test green |
| 6 | Homepage blocks, styling polish, responsive pass | Acceptance in §4.2 passes |
| 7 | Final deploy, README, QA checklist, log export, rehearse explaining the code | All deliverables below ticked |

---

## 17. Deliverables checklist

- [ ] GitHub repository link: `TODO`
- [ ] Public deployed URL: `TODO`
- [ ] Full agent chat history (prompts + responses) in `docs/chat-logs/*.md`
- [ ] `README.md`: how to run locally, how to deploy, scope, decisions summary
- [ ] `docs/ai-notes.md` curated AI-usage notes
- [ ] Reply to the registration email with all of the above within 7 days