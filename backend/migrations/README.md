# Migrations

SQL migrations are managed by [goose](https://github.com/pressly/goose) and run
with `make migrate`.

Rules:

- Use the `-- +goose Up` / `-- +goose Down` annotations.
- File names are `NNNNN_short_description.sql` (sequential numbers).
- **Never edit a migration that has already been applied** — add a new one.
