# Go-Ent-Quickstart

A minimal quickstart for **[Ent](https://entgo.io)** — Meta's entity framework for Go — using **SQLite** as the database.

It demonstrates defining schemas (`user`, `car`, `group`), generating code, and performing CRUD operations with edges/relationships.

## What's inside

- **`ent/`** — Code-generated Ent schema and client (`go generate ./ent/`)
  - `user/`, `car/`, `group/` — generated entity packages
  - `ent.go`, `client.go`, `tx.go` — generated client, transaction, and query helpers
  - `schema/` — Ent schema definitions (source of truth for codegen)
- **`start.go`** — Entry point: opens the DB, runs auto-migration, and exercises CRUD + edge queries
- **`go.mod`** / **`go.sum`** — Module `entdemo`, depends on `entgo.io/ent v0.14.6` and `github.com/mattn/go-sqlite3`

## Prerequisites

### General

- Go 1.27+
- `github.com/mattn/go-sqlite3` driver (bundled; **CGO required**, so a C compiler and SQLite headers must be installed)

### Arch Linux

```bash
yay -S sqlite atlas-bin sqlitebrowser
```

> **Note:** `entgo.io/ent v0.14.6` has a known incompatibility with Go 1.27.4. See [How to Fix Incompatibility Issue ent 0.14.6 and Go 1.27.4](https://github.com/ent/ent/issues/4516#issuecomment-7423180449) for the workaround.

## Run it

```bash
go run start.go
```

By default it uses an **in-memory** SQLite database, so data disappears when the process exits.

### Use a file-based SQLite database

Edit `start.go` and change the `ent.Open` DSN:

```go
client, err := ent.Open("sqlite3", "file:ent.db?_fk=1")
```

- `file:ent.db` creates/opens `ent.db` in the working directory (use an absolute path if you prefer).
- `_fk=1` enables foreign key enforcement — keep this for Ent edges to work correctly.
- If you change the schema after a file DB already exists, delete `ent.db` first so `Schema.Create` starts clean.

## Regenerate the Ent code

After editing `ent/schema/`, regenerate:

```bash
go generate ./ent/
```

This runs:

```bash
go run -mod=mod entgo.io/ent/cmd/ent generate ./schema
```

## What `start.go` demonstrates

| Function | What it does |
|----------|--------------|
| `CreateUser` | Create a `user` |
| `QueryUser` | Query a single user by name |
| `CreateCars` | Create `car` entities and attach them to a user (`AddCars`) |
| `QueryCars` | Traverse the `user → cars` edge and filter by model |
| `QueryCarUsers` | Traverse the inverse edge `car → owner` |
| `CreateGraph` | Bulk-create users, cars, and groups with multiple edges |
| `QueryGithub` | Chain edges: `group → users → cars` |
| `QueryArielCars` | Compound predicates + `Not` filter + `OnlyX` |
| `QueryGroupWithUsers` | `HasUsers()` existence check |
| `QueryAllCars` | Plain `client.Car.Query().All(ctx)` |

## Useful links

- [Ent Getting Started](https://entgo.io/docs/getting-started)
- [Ent Examples: Start](https://github.com/ent/ent/tree/master/examples/start)
- [Ent documentation](https://entgo.io/)
- [Ent GitHub](https://github.com/ent/ent)
- [Atlas Migration Tool](https://aur.archlinux.org/packages/atlas-bin)
