# Lab Management System

A fully-offline **Lab Management System** desktop application for Windows.

- **Backend:** Go, strict three-layer architecture (transport → service → repository), PostgreSQL, Goose migrations.
- **Frontend:** React Native (react-native-windows) with Redux Toolkit.
- **Database:** PostgreSQL with versioned up/down Goose migrations.

> **Status:** See [`PROJECT_STATUS.md`](./PROJECT_STATUS.md) for the full build status,
> domain-model decisions (each marked *AWAITING OWNER REVIEW*), verification evidence,
> architectural risks, and known gaps.

---

## Repository layout

```
LabManagementSystem/
├── backend/                  Go API + migrations (the three layers)
│   ├── cmd/server/           main: serve | ensure-db | migrate
│   ├── internal/
│   │   ├── config/           env/.env configuration loading
│   │   ├── domain/           entities, enums, errors (no deps)
│   │   ├── transport/http/   TRANSPORT layer: routing, JSON, error mapping
│   │   ├── service/          SERVICE layer: business logic + repo interfaces
│   │   ├── repository/postgres/  REPOSITORY layer: SQL via database/sql + pgx
│   │   └── migrate/          Goose-as-a-library runner (embedded migrations)
│   └── migrations/           Goose *.sql versioned migrations (embedded)
├── frontend/                 React Native (Windows) + Redux Toolkit client
│   ├── src/api/              typed fetch client + shared types
│   ├── src/store/            Redux store + typed hooks
│   ├── src/features/         feature slices + screens
│   └── __tests__/            Redux logic unit tests
├── tools/pg/                 project-local Postgres binaries (gitignored)
├── REQUIREMENTS.md           original owner spec
└── PROJECT_STATUS.md         decisions, evidence, risks, gaps
```

---

## Prerequisites

| Tool        | Version used | Notes |
|-------------|--------------|-------|
| Go          | 1.26.x       | builds the backend |
| Node.js     | ≥ 18 (26 used) | frontend tooling |
| PostgreSQL  | 16.x         | a **project-local** cluster is used in dev (see below) |
| Visual Studio 2022 + Windows SDK | — | **only** needed to compile the native react-native-windows app (see *Frontend* + `PROJECT_STATUS.md`) |

The standalone `goose` CLI is **not** required — migrations run from the server
binary (`server migrate ...`), which embeds them.

---

## 1. Database (development): project-local Postgres

This repo uses a **project-local PostgreSQL cluster** for development so nothing
has to be installed system-wide and no admin rights are needed. The binaries live
under `tools/pg/` and the data directory under `backend/.pgdata/` (both gitignored).

Helper scripts (Git Bash):

```bash
# one-time: download binaries + initdb a cluster on port 5433
bash backend/scripts/pg-setup.sh

# start / stop / status the local cluster
bash backend/scripts/pg-start.sh
bash backend/scripts/pg-stop.sh
bash backend/scripts/pg-status.sh
```

> Production/offline packaging of PostgreSQL is an **open question** — see the
> *Architectural Risks* section of `PROJECT_STATUS.md`.

## 2. Backend

```bash
cd backend
cp .env.example .env            # defaults already target the local cluster on :5433

go build ./...                  # compile everything
go run ./cmd/server ensure-db   # create the 'labdb' database if missing
go run ./cmd/server migrate up  # apply migrations
go run ./cmd/server             # run the API on http://127.0.0.1:8080
```

Configuration is via environment variables (or `.env`); see `backend/.env.example`.
By default the server **auto-migrates** on startup (`LMS_AUTO_MIGRATE=true`).

### Migration commands (Goose, via the server binary)

```bash
go run ./cmd/server migrate up      # apply all pending
go run ./cmd/server migrate down    # roll back the most recent
go run ./cmd/server migrate status  # show applied/pending + current version
```

### Key API endpoints

| Method | Path | Purpose |
|-------|------|---------|
| GET  | `/health` | liveness + DB check |
| GET/POST | `/api/patients` | list/search · register |
| GET/PUT | `/api/patients/{id}` | fetch · edit |
| GET/POST | `/api/tests` | test catalog list · create |
| GET/PUT | `/api/tests/{id}` | test detail (with ranges) · edit |
| POST/PUT/DELETE | `/api/tests/{id}/ranges[/{rangeId}]` | manage reference ranges |
| GET/POST | `/api/panels` · `/api/panels/{id}` | panels |
| GET/POST | `/api/orders` | list · create a visit/transaction |
| GET | `/api/orders/{id}` | order detail (items + results) |
| PUT | `/api/orders/{id}/status` | advance order status |
| PUT | `/api/order-tests/{id}/result` | enter/update a result (auto-flags) |
| GET | `/api/orders/{id}/report` · `/report.html` | report (JSON · printable) |

## 3. Frontend

```bash
cd frontend
npm install
npm run typecheck     # tsc --noEmit
npm test              # Redux logic unit tests (Jest)
npm start             # Metro bundler

# Requires Visual Studio 2022 + the Windows toolchain:
npx react-native-windows-init --overwrite   # one-time: generate windows/ native project
npm run windows                              # build + launch the Windows desktop app
```

> The native Windows build requires the Visual Studio C++/Windows-SDK toolchain.
> See `PROJECT_STATUS.md` for what was verified on the build machine and what is
> blocked by the absence of that toolchain.

---

## Architecture notes

- **Three layers, interfaces at the seams.** The service layer declares the
  repository interfaces it needs; the `postgres` package implements them. The
  transport layer depends on small service interfaces. No layer skips another and
  there is no business logic in transport or repository.
- **Results are tied to the order line item, not the patient.** A repeat visit is
  a new order with its own results, so patient history is first-class.
- **Reference ranges are sex- and age-specific.** The service selects the most
  specific applicable range when a result is entered and snapshots it onto the
  result so historical reports stay stable.

See `PROJECT_STATUS.md` for the full ER model and every design decision.
