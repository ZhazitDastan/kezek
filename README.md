# Kezek

Backend for an online booking service for barbershops in Kazakhstan.

Goal: replace messenger back-and-forth and scheduling mix-ups with a single booking system.
Built for barbershops for now, with the option to extend to other service businesses later.

> Status: in progress.

## Status

- [x] Skeleton: HTTP server, graceful shutdown, `/healthz` with a DB check
- [x] PostgreSQL schema and 3 migrations (goose)
- [x] Docker Compose, Makefile, Dockerfile, CI
- [ ] Authentication and roles (in progress)
- [ ] Catalog: services, staff, schedules
- [ ] Free slots and booking
- [ ] Telegram bot and notifications

## Stack

- Go (`net/http`)
- PostgreSQL (`pgx`), goose for migrations
- Docker Compose, Make, GitHub Actions
- `log/slog`, `bcrypt`, golangci-lint

## Quick start

```bash
cp .env.example .env
make up
make migrate-up
make run
```

Check it works: `curl http://localhost:8080/healthz`. If the database is unavailable, it returns `503`.

Run `make help` to see all available commands.

## Structure

```
cmd/api/           HTTP server entry point
internal/          config, httpapi, auth
migrations/        SQL migrations
```