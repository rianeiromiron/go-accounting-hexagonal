# Personal Accounting System (Go + Hexagonal Architecture)

A double-entry bookkeeping system built in Go, originally a personal project, refactored module by module into **hexagonal architecture** (ports & adapters) as a hands-on exercise in isolating business logic from infrastructure.

> This project intentionally documents its own evolution: it started as a single-file, tightly-coupled application and was incrementally refactored — one bounded context at a time — while keeping the application working and tested at every step.

## Why hexagonal architecture?

The original codebase mixed SQL queries, HTTP handlers, and business rules in the same functions. That made two things hard: writing tests without a running MySQL instance, and reasoning about business rules independently of how they were persisted or exposed.

Each module (`cuentas`, `clientes`, `proveedores`, `partidas`) was restructured into four layers:

```mermaid
flowchart LR
    HTTP["adapters/httpapi<br/>(HTTP handlers, form parsing)"] --> SVC["service.go<br/>(use case orchestration)"]
    SVC --> DOM["domain<br/>(pure business rules)"]
    SVC --> PORT["ports<br/>(interfaces)"]
    PORT --> MYSQL["adapters/mysql<br/>(database/sql implementation)"]
    SVC --> PORT
```

- **domain** — plain Go structs and validation functions. No imports of `database/sql` or `net/http`. Fully unit-testable in isolation.
- **ports** — interfaces describing what the domain needs (`Repository`, and cross-module contracts like `CuentaValidator` / `UsoEnPartidas`).
- **service.go** — orchestrates domain validation + repository calls (e.g. "reject if this NIT already exists", "reject if the account code doesn't exist in the catalog").
- **adapters/mysql** — the only place that knows SQL exists.
- **adapters/httpapi** — the only place that knows HTTP exists (form values, JSON encoding, status codes).

One concrete payoff of this structure: the `partidas` module needs to verify that an account code exists before accepting a journal entry line, and that a client/provider has no journal entries before allowing deletion. Both checks are done through small interfaces (`ports.CuentaValidator`, `ports.UsoEnPartidas`) that the *other* modules' existing MySQL repositories already satisfy structurally — no new adapter code, no import cycle.

## Tech stack

| Layer | Choice |
|---|---|
| Language | Go 1.23 |
| Database | MySQL 8 (InnoDB) |
| DB driver | `database/sql` + `go-sql-driver/mysql` |
| HTTP | Standard library `net/http` (no framework) |
| Frontend | Vanilla HTML/CSS/JS (jQuery for a couple of AJAX calls) |
| Local infra | Docker Compose (MySQL container) |
| Testing | Go's built-in `testing` package, no external assertion library |

## Project structure

```
contabilidad/
├── main.go                    # wiring: opens DB, builds services, registers routes
├── internal/
│   ├── cuentas/                # chart of accounts
│   │   ├── domain/             # Cuenta struct + validation
│   │   ├── ports/               # Repository interface
│   │   ├── service.go
│   │   └── adapters/
│   │       ├── mysql/
│   │       └── httpapi/
│   ├── clientes/                # customers
│   ├── proveedores/              # suppliers
│   └── partidas/                 # journal entries + entry lines (aggregate root)
├── cuentas/, clientes/, proveedores/, partidas/   # static HTML/JS views
└── mysql/                        # docker-compose init scripts
```

Each of `clientes`, `proveedores`, and `partidas` mirrors the same four-layer structure as `cuentas`.

## Business rules implemented

These were added deliberately during the refactor — the original version had little to no validation:

**Clientes / Proveedores**
- Name and NIT (Guatemalan tax ID) required
- NIT must match `NNNNNNN-D` format (digits, hyphen, a digit or `K` check digit)
- NIT must be unique across all customers / all suppliers
- Email and phone are optional, but validated if provided
- A customer/supplier **cannot be deleted** while it has journal entries (`partidas`) referencing it

**Cuentas (chart of accounts)**
- Account code required, 1–20 characters
- Description and type required
- Account code must be unique

**Partidas (journal entries) — double-entry bookkeeping**
- A journal entry needs at least 2 lines (`movimientos`)
- Each line must have **exactly one** of debit (`debe`) or credit (`haber`) — never both, never neither
- The sum of all debits must equal the sum of all credits (the entry must balance) before it can be saved or updated
- Every account code referenced by a line must exist in the chart of accounts
- A customer and a supplier can both be attached to the same entry (not mutually exclusive)
- Editing an entry re-validates all of the above; a failed edit leaves the original entry untouched
- Deleting an entry removes its lines in the same transaction

## Getting started

**Prerequisites:** Go 1.23+, Docker (for MySQL), or an existing MySQL 8 instance.

```bash
# 1. Start MySQL
docker-compose up -d

# 2. Configure the connection (config.cfg)
DRIVER=mysql
HOST=localhost
PORT=3306
USER=contabilidad
PASSWORD=contadocker
DBNAME=contabilidad

# 3. Run the app
go run main.go
```

The app serves static HTML pages for each module (e.g. `/cuentas`, `/clientes`, `/partidas`) plus the JSON/form endpoints listed below.

## Running tests

All domain and service-layer tests run without a database connection — they use hand-written fakes for repositories and cross-module validators.

```bash
go test ./internal/...
```

65 tests across the four modules, covering validation rules, uniqueness checks, double-entry balancing, and referential integrity.

## API overview

| Module | Endpoints |
|---|---|
| Cuentas | `POST /procesaingresoCuenta`, `GET /cuentasConsulta`, `POST /editarCuenta`, `POST /eliminarCuenta` |
| Clientes | `GET /clientes`, `GET /clientes/nuevo`, `POST /clientes/guardar`, `GET /clientes/editar`, `POST /clientes/actualizar`, `POST /clientes/eliminar` |
| Proveedores | same shape as Clientes, under `/proveedores` |
| Partidas | `POST /crear-partida`, `GET /consultar-partidas`, `GET /obtener-movimientos/{id}`, `GET /obtener-partida/{id}`, `POST /partidas/actualizar`, `POST /partidas/eliminar` |

## Possible next steps

- Containerize the Go app itself (currently only MySQL runs in Docker)
- Deploy to a free-tier host (Railway / Fly.io / Render) so the project is reachable outside `localhost`
- Add database-level `UNIQUE` constraints on `nit` columns as defense-in-depth alongside the application-level checks
- Replace `float64` with a fixed-point/decimal type for monetary values

## Author

Rianeiro Ernesto Mirón Recinos — Senior Golang Backend Engineer
