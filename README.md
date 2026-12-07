# go-chi-template

Go REST API template: chi (router), pgx (Postgres), sqlc (generated queries), golang-migrate (migrations), validator (DTOs).

## Requirements

- Go
- PostgreSQL (or Docker, see `docker-compose.yml`)
- [direnv](https://direnv.net) (optional, loads `.env` automatically)

## Setup

Install the CLI tools:

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

Install dependencies:

```bash
go mod download
```

Create your env file and fill it in:

```bash
cp .env.example .env
direnv allow
```

`DATABASE_URL` format:

```
postgres://USER:PASSWORD@HOST:PORT/DATABASE?sslmode=disable
```

## Run

```bash
go run ./cmd/api
```

## Migrations

Create a new migration (makes numbered `.up.sql` and `.down.sql` files):

```bash
migrate create -ext sql -dir db/migrations -seq create_orders
```

- `up.sql`: the change, e.g. `CREATE TABLE orders (...)`
- `down.sql`: how to undo it, e.g. `DROP TABLE orders;`

Apply and manage:

```bash
make migrate-up               # apply all
make migrate-down             # roll back 1
make migrate-down n=3         # roll back 3
make migrate-status           # current version
make migrate-force n=1        # fix a dirty state
```

## sqlc

Write queries in `db/queries/*.sql`, then generate Go code into `internal/database/sqlc/`:

```bash
sqlc generate
```

Keep the generated code committed.

## Rename the module

Commit first, then:

```bash
make mod NEW=github.com/you/newname
```

This updates `go.mod` and all references, runs `sqlc generate` and `go mod tidy`, then builds. Undo with `git checkout .`.

## Make targets

| Target                     | What it does                  |
| -------------------------- | ----------------------------- |
| `make install`             | `go get` the core libraries   |
| `make migrate-up`          | Apply all migrations          |
| `make migrate-down [n=1]`  | Roll back n migrations        |
| `make migrate-status`      | Show current version          |
| `make migrate-force n=<v>` | Force a version (dirty state) |
| `make mod NEW=<path>`      | Rename the Go module          |

## Layout

```
cmd/api/main.go          entrypoint
db/
  migrations/            numbered up/down SQL
  queries/               sqlc input
internal/
  database/              pool setup + sqlc output
  platform/
    apperr/              error types
    config/              env config
    httpx/               JSON and error helpers
  product/               feature: dto.go, handler.go
  server/router.go       mounts each feature's routes
sqlc.yaml
docker-compose.yml
Dockerfile
Makefile
```

New feature = new folder under `internal/` with its own handler, then mount it in `server/router.go`.
