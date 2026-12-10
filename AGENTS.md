# Laravel for Go Application

This is a full-stack Laravel for Go **Modular Monolith** (WMS: Inventory Gudang → Shipping) with an Inertia v3 + Svelte 5 + Bootstrap 5.3 + Font Awesome 7 frontend and MariaDB persistence.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers (`go.laravel.com/db/mysql` with `mariadb://`), migrations, seeders, commands, schedule, listeners, jobs, and services.
- `modules/` — Domain vertical slices (`modules/shared/` for generic `Base[T]` repository & `Transactor`; `modules/catalog/` for products & multiple barcodes; future WMS phases add `inventory/`, `inbound/`, `outbound/`, `shipping/`, `auth/`). Modules must never import `app/services` or `app/routes`.
- `services/services.go` — Composition root wiring module repositories and `shared.Transactor` into module services, accessed via `services.From(ctx)`.
- `routes/` — Route registration (`web.go`, `api.go`, `channels.go`) delegating to `modules/*` (`RegisterWeb`, `RegisterAPI`).
- `models/` — Shared auth model (`user.go` and `CurrentUser`). Domain models live inside their own `modules/<domain>/` package.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Forward-only migrations, idempotent seeders (`seeders/`), and factories.
- `resources/js/` — Inertia Svelte 5 entry (`app.js`), reusable components (`components/`), formatting helpers (`lib/`), and pages (`pages/`).
- `tests/feature/` — Feature tests using `tests.New(t)` (paired with unit tests in `modules/*/*_test.go` using fake repositories and `shared.NoopTransactor`).

## Commands

- Run tests: `go test ./modules/... ./tests/...` (filter by name, e.g. `go test ./tests/feature -run Products`)
- Run app commands: `go run . <command>` or `./app <command>` (e.g. `go run . route:list`, `go run . migrate`, `go run . db:seed`)
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Build frontend assets: `npm run build`
- Run dev watchers (Go + queue + Vite): `npm run dev`
- One-command Termux startup: `./start.sh`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Respect Modular Monolith boundaries: each module owns its own models, repositories, services, validation forms, HTTP handlers, and route registration. Cross-module calls go through public module services and `shared.Transactor` for concurrency-safe transactions (`db.TransactionWithAttempts`).
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`).
- Write expressive, direct, idiomatic Go. Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior: unit-test module services with in-memory fake repositories + `shared.NoopTransactor`, and write HTTP/Inertia feature tests (`client.Get`, `client.Post`, etc.) in `tests/feature/`.
- Keep documentation in sync with every meaningful change: update `CHANGELOG.md` (under `## [Unreleased]` or the target release), `README.md` (features, tech stack versions, layout, app version), `docs/badges/` when versions change, and relevant guides under `docs/` (`API_AND_ROUTES.md`, `SECURITY.md`, `ARCHITECTURE.md`, `CONCURRENCY.md`). Use `./scripts/release.sh` for SemVer tag releases.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
