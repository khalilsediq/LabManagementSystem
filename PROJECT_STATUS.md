# PROJECT STATUS — Lab Management System (v1)

**Build date:** 2026-06-21 · **Author:** automated overnight build · **For:** owner review

This document records what was built, **every non-trivial decision (each marked
`AWAITING OWNER REVIEW`)**, the verification evidence, the assumptions, the
architectural risks, and the known gaps / next-session plan.

> Sections 4 (Functional Requirements) and 5 (Database Schema) of the spec were
> "To be defined." The domain model and schema below were designed for this build
> and are **open for the owner to change** — nothing here is locked in.

---

## 1. Executive summary

A coherent, working **v1 Lab Management System** was built across all three
layers and verified end-to-end:

- **Backend (Go, transport → service → repository):** patients, test catalog with
  sex/age reference ranges, panels, orders/transactions, result entry with
  out-of-range flagging, and per-transaction reports (JSON + printable HTML).
  **`go build`/`go vet`/`go test` clean; all endpoints exercised against a real
  PostgreSQL 16 with sample requests/responses (below).**
- **Database (PostgreSQL 16 + Goose):** 7 versioned migrations, **verified
  reversible** (`up → reset → up`). Migrations are embedded and run from the
  server binary.
- **Frontend (react-native-windows + Redux Toolkit, TypeScript):** 6 screens
  covering the full feature set, Redux store with slices/thunks. **`npm install`,
  `tsc --noEmit`, Jest (17 tests), and a Metro `--platform windows` bundle all
  pass.** The **native Windows `.exe` build is BLOCKED** (no Visual Studio /
  MSBuild on the build machine — see Risk R2).

**Phase 0 is GREEN and committed separately** (commit `4396a32`). Phase 1 builds
on the proven rail and does not break Phase 0.

---

## 2. Domain model & schema (ER overview)

```
            ┌───────────┐
            │ patients  │
            │  id (PK)  │
            │  mrn (UQ) │
            │  sex      │  sex ∈ {male,female,other,unknown}
            │  dob?     │
            └─────┬─────┘
                  │ 1
                  │            (ON DELETE RESTRICT — can't delete a patient with visits)
                  │ N
            ┌─────┴──────┐         ┌──────────────────┐
            │  orders    │         │     panels       │
            │  id (PK)   │         │  id (PK)         │
            │ accession  │         │  code (UQ)       │
            │ patient_id │         └───────┬──────────┘
            │ status     │                 │ N  (panel_tests, M:N)
            │ ordered_at │                 │
            └─────┬──────┘         ┌────────┴─────────┐
                  │ 1             │   panel_tests     │
                  │  (CASCADE)    │ (panel_id,test_id)│
                  │ N             └────────┬──────────┘
            ┌─────┴────────┐               │ N
            │ order_tests  │  N   ┌────────┴───────┐ 1   ┌──────────────────┐
            │  id (PK)     ├──────┤     tests      ├─────┤ reference_ranges │
            │  order_id    │ (RESTRICT) id (PK)    │ 1  N│  id (PK)         │
            │  test_id     │      │  code (UQ)     │     │  test_id         │
            │  panel_id?   │      │  result_type   │     │  sex             │ {male,female,any}
            │  status      │      │  unit          │     │  age_min_days?   │
            └─────┬────────┘      │  decimal_places│     │  age_max_days?   │
                  │ 1             └────────────────┘     │  range_low?      │
                  │ (UNIQUE order_test_id, CASCADE)      │  range_high?     │
                  │ 0..1                                 │  normal_text?    │
            ┌─────┴────────┐                             └──────────────────┘
            │   results    │   reference_range_id ───────────────▲ (SET NULL; snapshot link)
            │  id (PK)     │
            │ value_numeric│   flag ∈ {none,low,high,abnormal,no_range}
            │ value_text   │   reference_low/high/text  ← SNAPSHOT of the applied range
            │ flag         │
            └──────────────┘
```

**Tables:** `patients`, `tests`, `reference_ranges`, `panels`, `panel_tests`,
`orders`, `order_tests`, `results` (+ `goose_db_version`). Full DDL is in
`backend/migrations/0000{1..7}_*.sql`.

---

## 3. Decisions (each AWAITING OWNER REVIEW)

| # | Decision | Rationale |
|---|----------|-----------|
| **D1** | **Results are keyed to the order line item (`order_tests`), never directly to the patient.** | Makes repeat visits first-class: each visit is a new `order` with its own line items and independent results. Longitudinal history = the patient's set of orders. |
| **D2** | **Reference ranges are sex- (`male`/`female`/`any`) and age-specific (`age_min_days`/`age_max_days`).** A test may have many ranges; the service selects the **most specific applicable** range and **snapshots** it onto the result. | Clinically correct (HGB, creatinine etc. differ by sex/age); snapshotting keeps historical reports stable if the catalog is later edited. |
| **D3** | **Patients with non-standard sex (`other`/`unknown`) match only `any` ranges.** If none applies, the result is flagged **`no_range`** and **still shown on the report** (never hidden). | Safety + transparency — explicitly required by the brief ("do NOT silently hide parameters"). |
| **D4** | **Missing date of birth → only age-agnostic ranges apply; otherwise `no_range`.** | Same non-hiding principle for unknown age. |
| **D5** | **One current result per ordered test** (`UNIQUE(order_test_id)`); re-entry overwrites. **No result-history/audit table in v1.** | Scope control. Flagged as a gap (G2 / Risk R3) — real labs usually need an audit trail. |
| **D6** | **Order status:** `ordered → collected → in_progress → completed` (+ `cancelled`). Entering a result auto-advances to `in_progress`, or `completed` when all line items are resulted. Manual transitions are also allowed. | Simple, legible lab workflow. |
| **D7** | **Numeric values stored as `double precision`** (not `NUMERIC`). | Simpler, predictable Go scanning for v1; precision is adequate for lab values. Revisit if exact decimal is required. |
| **D8** | **UUID primary keys**, plus human-friendly **MRN** (`P######`) and **accession** (`A########`) generated by DB sequences. | Stable internal ids; friendly external ids without app-side generation. |
| **D9** | **A test is ordered once per visit** (`UNIQUE(order_id, test_id)`); a test requested both directly and via a panel collapses to one line item. | Avoids duplicate results within a visit. |
| **D10** | **Goose runs as a library inside the server binary** (`server migrate up/down/reset/status`) rather than via the standalone `goose` CLI. | The standalone CLI pulls in many DB drivers that would not download on the build machine's flaky network; embedding migrations gives a **single offline binary** while preserving versioned up/down semantics. |
| **D11** | **Dev database = a project-local portable PostgreSQL 16 cluster** on port **5433** (trust auth, no admin, no Windows service), data under `backend/.pgdata`. | Offline-friendly, reproducible, no system install / admin rights. See Risk R1 for production. |
| **D12** | **A reference catalog is seeded** (migration `00005`, ordered **before** orders/results): 14 tests, sex/age ranges, 3 panels (CBC/BMP/Lipid). | Makes the app immediately usable and demonstrates every flagging path. Placing the seed before orders keeps rollback safe with data present (the seed's `tests`/`panels` are referenced by `order_tests` with `ON DELETE RESTRICT`, so order line items must be dropped first on rollback). |
| **D13** | **Backend deps kept minimal:** stdlib `net/http` routing (Go 1.22 method patterns), `pgx` (via `database/sql`), `goose`, `google/uuid`. | Small, auditable dependency surface for an offline build. |
| **D14** | **Frontend navigation is Redux-driven (no `react-navigation`).** | Fewer native modules to build for the offline Windows target; simpler. |
| **D15** | **Qualitative results** are compared case-insensitively to the range's `normal_text` (→ `abnormal` if different); **free-text** results are never flagged. | Sensible defaults for non-numeric analytes. |

---

## 4. Phase 0 status — **GREEN** (committed `4396a32`)

Phase 0 = repo structure + config + DB pool + three-layer skeleton with the
Patient entity flowing transport → service → repository + initial Goose migration
+ RN/Redux scaffold calling the backend.

| Gate | Result |
|------|--------|
| `go build ./...` | ✅ clean |
| Migrations reversible (`up → down → up`) | ✅ (see §6) |
| Backend runs; health + Patient endpoints exercised | ✅ (see §6) |
| Frontend builds (install + typecheck + tests + bundle) | ✅ |

---

## 5. Phase 1 feature status

| # | Feature | Status | Evidence |
|---|---------|--------|----------|
| 1 | **Patient management** (register, list, search, edit) | **VERIFIED** | §6.3 — create→MRN `P001000`, get, update, search, 422 validation, 404 |
| 2 | **Test catalog & panels** (units, sex/age reference ranges) | **VERIFIED** | §6.4 — seeded catalog, HGB shows 3 ranges (child/adult-M/adult-F), CBC panel detail |
| 3 | **Orders / transactions** (order tests/panels for a patient) | **VERIFIED** | §6.5 — order created (accession `A00010002`), panel CBC expanded into HGB/WBC/PLT |
| 4 | **Result entry + out-of-range flagging** | **VERIFIED** | §6.5/§6.6 — HGB→low, GLU→high, qualitative→abnormal, unknown-sex→`no_range`, female vs male specificity, auto status |
| 5 | **Report per transaction** (printable/exportable) | **VERIFIED** | §6.5 — JSON report with age/abnormal counts; `report.html` renders |
| — | **Frontend screens** (Patients, Catalog, Panels, Orders, Order detail/result entry, Report) | **VERIFIED (JS)** / native build **BLOCKED** | §6.7 — typecheck, Jest 17/17, Metro windows bundle 1.06 MB. Native `.exe` blocked (Risk R2) |

All three layers are implemented for every feature. Backend Go unit tests cover
the clinical flagging logic (range selection, numeric/qualitative flags, snapshot).

---

## 6. Verification evidence (actual command output)

### 6.1 `go build` / `go vet` / `go test`
```
$ go build ./...      -> exit 0 (clean)
$ go vet ./...        -> exit 0 (clean)
$ go test ./...
ok  	labms/internal/service   (range selection, numeric/qualitative flags, snapshot, validation)
```

### 6.2 Goose migrations — reversible **even with data present**
Migration order (note: the reference-catalog **seed is `00005`, before orders/results** —
see D12 — so that on rollback the order line items are dropped before the seed
deletes the tests they reference):
```
00001_init_patients  00002_test_catalog  00003_reference_ranges  00004_panels
00005_seed_catalog   00006_orders        00007_results
```
Proof, with a real order + result in the database (this previously failed with a
`order_tests_test_id_fkey` violation before the reorder):
```
$ # (DB has patient + order A00010000 + a result referencing seeded tests)
$ server migrate reset            # DownTo 0, newest Down first
down 7 00007_results.sql   down 6 00006_orders.sql   down 5 00005_seed_catalog.sql
down 4 00004_panels.sql    down 3 00003_reference_ranges.sql
down 2 00002_test_catalog.sql   down 1 00001_init_patients.sql      -> exit 0
$ server migrate up               # full re-apply
up   1 ... up   7                 -> current DB version: 7
```

### 6.3 Patients (health + CRUD + validation + 404)
```
GET  /health                       -> {"status":"ok","database":"up"}
POST /api/patients {Ada Lovelace}  -> 201 {"mrn":"P001000", ...}
GET  /api/patients/{id}            -> 200 {...}
PUT  /api/patients/{id}            -> 200 {phone updated, updated_at advanced}
GET  /api/patients?q=lov           -> 200 {"items":[...],"total":1}
POST /api/patients {no last_name}  -> 422 {"fields":{"last_name":"is required"}}
GET  /api/patients/<random uuid>   -> 404
```

### 6.4 Test catalog & panels (seeded)
```
GET /api/tests?limit=3   -> 200 total=14 (CREA, GLU, HDL, ...)
GET /api/tests/{HGB}     -> 200 reference_ranges: [
    any  age 0-4380d  11.0-14.0 "Child (<12y)",
    female age>=4380d 12.0-15.5 "Adult female",
    male   age>=4380d 13.5-17.5 "Adult male" ]
GET /api/panels          -> 200 [BMP, CBC, LIPID]
GET /api/panels/{CBC}    -> 200 tests: [HGB(1), WBC(2), PLT(3)]
```

### 6.5 Full order → result → report workflow (male adult)
```
POST /api/orders {patient, panel_ids:[CBC], test_ids:[GLU]}
  -> 201 accession A00010002, status "ordered", 4 line items pending
PUT  /api/order-tests/{HGB}/result {11.0} -> flag=low   ref 13.5..17.5   (adult-male range)
PUT  /api/order-tests/{WBC}/result {7.0}  -> flag=none  ref 4..11
PUT  /api/order-tests/{PLT}/result {90}   -> flag=low   ref 150..400
PUT  /api/order-tests/{GLU}/result {130}  -> flag=high  ref 70..99
GET  /api/orders/{id}   -> status auto-advanced to "completed"
GET  /api/orders/{id}/report ->
  age "46 y" | abnormal 3/4 | resulted 4
  GLU 130 mg/dL  ref 70–99      [High]
  HGB 11.0 g/dL  ref 13.5–17.5  [Low]
  PLT 90 10^3/uL ref 150–400    [Low]
  WBC 7.0 10^3/uL ref 4.0–11.0  [Normal]
GET  /api/orders/{id}/report.html -> 200 text/html (printable)
```

### 6.6 Domain-correctness edge cases
```
UNKNOWN-sex adult, HGB=14.0 -> flag=no_range; report STILL lists it:
   "HGB 14.0  [No range]  No reference range for patient sex/age"   (never hidden)
FEMALE adult, HGB=13.0      -> flag=none  (female 12.0–15.5)  — a MALE would be Low (<13.5)
Qualitative UGLU "Positive" -> flag=abnormal   ("Negative" -> none)
Order without tests         -> 422 {"tests":"order at least one test or panel"}
Numeric result w/o value    -> 422 {"value_numeric":"is required for a numeric test"}
Manual status -> "cancelled"
```

### 6.7 Frontend
```
$ npm install                 -> 825 packages
$ npx tsc --noEmit            -> exit 0 (clean)
$ npx jest                    -> 3 suites, 17 tests passed
$ react-native bundle --platform windows  -> dist/index.windows.bundle (1.06 MB) OK
```

---

## 7. Assumptions

- **Single trusted local operator;** v1 has **no authentication/authorization** (offline desktop on a trusted machine).
- **One lab/site** (no multi-tenancy).
- Timestamps stored UTC (`timestamptz`); displayed in local time by the UI.
- Patient **age = whole days** between DOB and the order's `ordered_at`.
- English-only UI; no localization/units conversion.
- Network access exists at *build* time (to fetch toolchains/deps); the *app* itself requires none.

---

## 8. Architectural risks

- **R1 — Offline + PostgreSQL (production packaging UNRESOLVED).** PostgreSQL is a
  server database; a fully-offline single-machine deployment needs a managed
  per-machine Postgres. **Dev uses a project-local portable cluster** (D11), which
  is reproducible but is *not* a production install story. Options to decide:
  (a) bundle a portable Postgres + register a per-machine Windows service/installer;
  (b) switch the production engine to an embedded DB (e.g. SQLite) — would change
  repository SQL but not the service/transport layers. **Flagged for the owner.**
- **R2 — react-native-windows native build BLOCKED on this machine.** RNW requires
  Visual Studio 2022 + the C++/Windows-SDK workload + MSBuild, none of which are
  installed here (`dotnet`, `msbuild`, VS all absent). The JS/TS app is fully
  verified (typecheck, tests, Metro windows bundle), but a runnable `.exe` could
  not be produced. To ship: install the VS toolchain and run
  `npx react-native-windows-init` + `npm run windows`, **or** choose a different
  desktop shell (Electron/Tauri) — the Redux/app code would largely carry over.
- **R3 — No result history / audit trail (v1).** Result edits overwrite (D5). Real
  labs typically require an immutable audit log (who/when/old value).
- **R4 — `double precision` for lab numerics** (D7) — not exact decimal.
- **R5 — No authentication / user accounts / RBAC.**

---

## 9. Open questions for the owner

1. **Confirm the domain model & workflow** (entities, relationships, order
   statuses, and the decision to key results to the visit line item — D1).
2. **Offline-Postgres production packaging** — which approach (R1)?
3. **Confirm react-native-windows as the Windows UI target** (and provide a VS
   toolchain), or choose an alternative desktop shell (R2)?
4. Is a **result-history / audit trail** required for v1.x (R3, D5)?
5. Are **authentication / multiple user accounts / roles** required (R5)?
6. Who maintains the **test catalog & reference ranges**, and whose reference
   values are authoritative? (The seeded values in D12 are illustrative.)

---

## 10. Known gaps / next-session plan

- **Produce the native Windows build** once a VS toolchain is available (R2).
- **Result history/audit table** + “amend result” flow (R3).
- **Production Postgres packaging** decision + installer/service script (R1).
- **AuthN/AuthZ** if required (R5).
- **More automated tests:** repository integration tests (against the local
  cluster) and HTTP handler tests; currently the service-layer flagging logic and
  the Redux slices are unit-tested.
- **UI polish:** server-side pagination is implemented; the frontend lists fetch
  up to 100–200 rows — add paged scrolling. Add deactivate/delete flows for tests
  and panels in the UI.
- **Reports:** add PDF export (currently JSON + printable HTML via the browser).

---

## 11. How to run (quick reference)

```bash
# 1) Dev database (project-local portable Postgres on :5433)
bash backend/scripts/pg-setup.sh && bash backend/scripts/pg-start.sh

# 2) Backend
cd backend
go run ./cmd/server ensure-db      # create labdb if missing
go run ./cmd/server                # auto-migrates, serves http://127.0.0.1:8080

# 3) Frontend (JS verification on any machine)
cd frontend && npm install
npm run typecheck && npm test
# Native Windows app (needs Visual Studio 2022 + Windows SDK):
#   npx react-native-windows-init --overwrite && npm run windows
```

See `README.md` for the full setup and the API table.

---

## 12. Post-build adversarial review (multi-agent)

A multi-agent review was run over the codebase (5 dimensions — Go layering, repo
SQL, clinical flagging, transport/security, frontend — with each finding
independently verified by a skeptic). Of 26 raised findings, the verifiers
confirmed a handful as genuine; **all confirmed issues were fixed and the build
re-verified** (`go build/vet/test`, `tsc`, Jest all green):

| Area | Issue | Fix | Severity |
|------|-------|-----|----------|
| Migrations | Rollback failed once orders existed (seed deletes `tests` referenced by `order_tests`) | Reordered seed before orders/results (commit `b3fa1f7`) | high |
| Clinical | `patientAgeDays` clamped a negative age (order predating DOB = corrupt data) to 0, selecting a neonatal range | Return `nil` (unknown age → `no_range`); regression test added | high |
| Transport | HTTP server only had `ReadHeaderTimeout` (Slowloris/DoS exposure) | Added `ReadTimeout`/`WriteTimeout`/`IdleTimeout` | high |
| Transport | `ensure-db` identifier check allowed a leading digit | Require leading letter/underscore (PG rule) | medium |
| Transport | Panic handler could write a 500 after the body was already sent | Track whether headers were written; skip if so | medium |
| Clinical | `selectRange` tie-break behavior undocumented | Documented (first match wins; overlap = catalog error) | low |
| Frontend | `ResultRow` kept stale local state after the order refetched | Added `useEffect` to re-sync on prop change | high |
| Frontend | Empty numeric input sent `Number('')===0` instead of null | Send `null` when empty (backend then rejects with 422) | high |

Findings the verifiers correctly **dismissed** (not bugs) included: the
exclusive age upper-bound (`>=`) is intentional and documented; `flagQualitative`
defensive nil-handling is unreachable given DB + service constraints.

