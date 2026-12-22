# HIVE-X Project Audit

> **Historical snapshot:** this audit describes the repository before the root-level consolidation. The Go/React application is now the single project at the repository root; the duplicate Python/SQLite implementation has been retired. See [the installation guide](INSTALLATION.md) for the current layout and run instructions.

**Audit scope:** checked the repository at the start of `feature/hive-x-platform`, including the Windows-facing Python application, the embedded Go honeypot project, container definitions, SQL migrations, frontend, tests, and user documentation. This is a source review; it does not certify that the containers or runtime services start successfully. Runtime verification belongs to the baseline phase.

## Executive summary

The checkout contains two substantially different applications:

1. A small Python/SQLite app at the repository root. The current root README and root `docker-compose.yml` describe this version. It has a dashboard, simple JSON endpoints, server-sent events, and six raw TCP listeners.
2. A much larger Go/React honeypot network in `honeypot-network/`. Its nested README describes a fuller system with PostgreSQL, Redis Streams, REST/WebSocket APIs, ATT&CK rules, IOC extraction, session replay, and six protocol implementations.

The Go tree is the closest match to the requested architecture and is substantial reusable source, but it is not currently the root deployment. The root Docker Compose builds only the Python app. The documentation currently mixes these two versions, which makes setup instructions, features, ports, and license obligations easy to misinterpret. No Kali Docker service, incident management, cross-service investigation correlation, or explainable risk-rule module is present in the checked-in implementation.

## 1. Repository structure

| Path | Role |
| --- | --- |
| `server.py`, `honeypots.py` | Root Python HTTP server, SQLite event storage, and six simplified socket listeners |
| `static/` | Root dashboard HTML, CSS, and JavaScript |
| `Dockerfile`, `docker-compose.yml` | Root Python-only container definition and port publishing |
| `start_hive.ps1`, `setup_wsl.ps1`, `attacks.sh` | Windows launcher, optional WSL installer, and shell-based test traffic generator |
| `honeypot-network/cmd`, `internal`, `pkg` | Go CLI and service implementations, event pipeline, database/API, and domain types |
| `honeypot-network/frontend/` | React 19, TypeScript, Vite dashboard with dashboard, events, sessions, attackers, MITRE, and intel pages |
| `honeypot-network/migrations/` | Eleven PostgreSQL Goose migrations |
| `honeypot-network/infra/`, `*.compose.yml` | Go/frontend container builds, Redis/nginx configuration, production/dev/Cloudflare compose files |
| `honeypot-network/learn/` | Project learning and implementation notes |
| `HIVE-X Intelligent Honeypot Network and Threat Intelligence Platform.pptx` | Presentation artifact; not inspected as source code |
| `docs/` | Did not exist before this audit |

There is no root-level Go module or root React application. The Go module is nested at `honeypot-network/go.mod`; its module path is `github.com/CarterPerez-dev/hive`.

## 2. Existing architecture

### Root application currently documented and launched

```mermaid
flowchart LR
  Client[Browser / test client] -->|HTTP :8080| Py[Python ThreadingHTTPServer]
  Client -->|TCP :2222, :8081, :2121, :4455, :3307, :6380| Decoys[Six simplified socket listeners]
  Decoys --> Store[SQLite events table]
  Py --> Store
  Py -->|JSON API + SSE| Client
```

`server.py` starts an in-process HTTP server and calls `start_honeypots()` to launch daemon listener threads. The server and decoys share a single `EventStore` and SQLite connection protected by an `RLock`. The browser uses the root `static/` bundle.

### Embedded Go application

```mermaid
flowchart LR
  Services[SSH / HTTP / FTP / SMB / MySQL / Redis services] --> Bus[In-process buffered event bus]
  Bus --> Workers[Go processor worker pool]
  Workers --> Enrich[GeoIP + ATT&CK detection + IOC handling]
  Enrich --> PG[(PostgreSQL)]
  Enrich --> RS[(Redis Streams)]
  API[Chi REST + WebSocket API] --> PG
  Frontend[React / TypeScript dashboard] --> API
  Compose[Docker Compose] -. runs .-> Services
  Compose -. runs .-> PG
  Compose -. runs .-> RS
  Compose -. runs .-> Frontend
```

The Go `serve` command loads configuration, creates the event bus and session tracker, connects PostgreSQL and Redis, ensures time partitions, sets up GeoIP and MITRE detection, builds enabled protocol services plus the API, and runs them with an `errgroup`. The event processor enriches and persists events and publishes them to Redis Streams; the WebSocket handler streams events from the bus to clients.

The Go event bus uses non-blocking sends into bounded subscriber buffers. Its documented and implemented behavior is to drop an event for a subscriber when that buffer is full, so sustained load can lose events without producer backpressure.

## 3. Existing honeypot functionality

| Service | Root Python behavior | Go implementation in `honeypot-network/` |
| --- | --- | --- |
| SSH | Sends a banner and records a probe; it does not complete SSH negotiation or provide a simulated shell. | `internal/sshd/` uses `x/crypto/ssh`, a fake filesystem and command handlers, and session recording. Commands are simulated in the honeypot layer. |
| HTTP | Reads one request line, records it, and returns a static admin portal. | `internal/httpd/` includes HTTP handlers, WordPress/phpMyAdmin decoys, scanner paths, and middleware. |
| FTP | Handles basic USER/PASS/LIST lines; replies success to PASS and does not implement data transfer. | `internal/ftpd/` implements FTP interaction including passive transfer/file capture paths. Captured files require security and size-limit verification. |
| SMB | Records bytes and returns a short fixed byte sequence. | `internal/smbd/` is negotiate-oriented; it is not a full SMB file server. |
| MySQL | Sends a short banner, records the next bytes, and closes. | `internal/mysqld/` implements a simplified wire-protocol greeting/auth/query interaction. |
| Redis | Records bytes and always replies with a fixed RESP PONG value. | `internal/redisd/` uses RESP handling for a documented subset of commands. |

The root listeners are intentionally minimal protocol probes, not equivalent implementations to the Go decoys. A process/container being alive would not by itself verify protocol correctness or event persistence.

## 4. Backend implementation

### Root Python server

- Uses Python standard-library `http.server`, `sqlite3`, `threading`, and socket listeners; no dependency manifest is present.
- Endpoints are `GET /api/health`, `/api/events`, `/api/stats`, `/api/attackers`, `/api/stream`, and `POST /api/events`.
- Events receive heuristic risk values. The separate `score()` in `honeypots.py` and `risk_for()` in `server.py` are duplicated rules and can give different scores.
- CORS permits every origin; the API has no authentication or request-size cap. The POST endpoint accepts caller-supplied event fields without schema validation, and returns exception text in its error response.
- Static path resolution includes a parent-directory check. The server binds `0.0.0.0` by default and all decoy listeners bind on all IPv4 interfaces.
- The HTTP stream uses an in-memory queue and SSE. There is a `subscribers` SQLite table created but no code uses it; subscribers live only in memory.
- `EventStore.seed_if_empty()` inserts six illustrative events with RFC1918 source addresses, labels, MITRE IDs, country, reputation, and risk. These values are demonstration data, not observed traffic, yet they are mixed into the same event table and API as live observations.
- The dashboard labels and metrics should be reviewed against live endpoints before relying on them; all root frontend files were inventoried, but detailed component-by-component UI behavior was not runtime-verified.

### Go backend

- Go 1.25 module, Cobra CLI, Chi router, zerolog, pgx, go-redis, Goose, MaxMind GeoIP, rate limiting, and `nhooyr.io/websocket`.
- `internal/cli/serve.go` wires enabled honeypot services, processor, repositories, Redis streamer, session tracker, GeoIP resolver, and API. CLI migration commands exist, but startup deployment behavior must be verified; `serve` calls `EnsurePartitions` but does not visibly apply Goose migrations itself.
- `internal/event/processor.go` sets receive time, optionally resolves GeoIP, invokes ATT&CK detection, persists events/detections/credentials/attacker aggregates/IP IOCs, and publishes events.
- Several processing actions are separate writes rather than one transaction. Logs report failed writes, but the pipeline continues. The event can be published even if persistence failed.
- The schema and model include attacker threat scores, but the audit found no configurable risk scoring engine, severity bands, score-reason persistence, or score history. A field alone is not an implemented scoring feature.
- ATT&CK mappings are deterministic rules. Detection evidence currently records the event type, and the rules return confidence 100; richer rule-specific evidence and observed-versus-inferred labels need review before treating mappings as high-confidence findings.
- The Go event processor defines `DataStore` without an IOC extractor dependency, while its persistence path adds only source IP indicators via `ipIOC()`. Although `internal/intel/ioc.go` contains URL and known user-agent extraction helpers, this processor wiring does not call that extractor. This is a key audit finding to validate during feature work.
- The Go `GET /api/stats/credentials` exposes usernames, passwords, and pairs from the captured credentials table. This is sensitive honeypot data and should be restricted/redacted or disabled in an unauthenticated demo deployment.

## 5. Frontend implementation

The Go frontend is a Vite application using React 19, TypeScript, TanStack Query, Zustand, Recharts, Leaflet, and xterm.js. Routes are dashboard, events, sessions/list and detail, attackers/list and detail, MITRE, and intel. API hooks/types exist for events, sessions, attackers, sensors, stats, IOCs, and MITRE; a WebSocket store handles live events.

The root frontend is a separate static HTML/CSS/JavaScript dashboard that targets the Python API. It is not the Go React frontend. This is the main source of product/documentation ambiguity. The prompt's incident report pages, alert center, investigation/correlation view, severity filters, and repeatable simulation UI are not present in either route list as currently checked in.

## 6. Database structure

### Root SQLite

`events(id, timestamp, source_ip, protocol, action, details, country, reputation, mitre, risk)` and an unused `subscribers(id, queue_key)` table. No foreign keys, indexes, schema migration framework, attacker/session/IOC/incident entities, or score history are defined. SQLite data is written to root `hivex.db` by default; the root Compose file has no persistent volume.

### Go PostgreSQL

Eleven migrations define `sensors`, time-partitioned `sessions`, `attackers`, time-partitioned `events`, time-partitioned `credentials`, `captured_files`, `iocs`, and `mitre_detections`, plus enum types, extensions, and indexes. Redis is used for event streams, separate from PostgreSQL persistence. No incident, correlation-group, risk-rule, risk-history, or alert tables exist in the migrations.

The `events`, `sessions`, and `credentials` parents are PostgreSQL range-partitioned. `internal/store/pgx.go` has `EnsurePartitions`; its date range, retention, permissions, and behavior need runtime verification. Data retention, encryption-at-rest, backup/restore, and credential minimization are not documented as implemented controls.

## 7. Event-processing workflow

### Root app

Socket handler -> `Honeypot.emit()` -> `EventStore.insert()` -> SQLite commit -> push JSON into connected SSE queues -> browser refreshes event/stats/attacker API data. `POST /api/events` can also inject an event directly. The Python app's integer risk score is assigned by text matching, and MITRE defaults/labels are assigned in code; these are heuristic demo labels, not an audited analytic engine.

### Go app

Protocol service -> `event.Bus.Publish()` -> processor subscriber -> timestamp/GeoIP/ATT&CK enrichment -> PostgreSQL event and associated records -> Redis Stream publish; WebSocket subscribers receive bus events. The bus's non-blocking bounded queues create a data-loss mode under load. No durable queue/replay or end-to-end event acknowledgement is evident in the inspected pipeline.

## 8. Docker services and port mappings

### Root `docker-compose.yml`

One `hive-x` Python container publishes `8080`, `2222`, `8081`, `2121`, `4455`, `3307`, and `6380`. The root `Dockerfile` exposes the same ports. No PostgreSQL, Redis, React frontend, Kali container, explicit Docker network, health check, resource limits, or SQLite bind/volume is configured.

### `honeypot-network/compose.yml` (Go production)

Services are `postgres:18-alpine`, `redis:8.0-alpine`, Go `backend`, and nginx-hosted `frontend`. Backend ports are configurable via environment variables and default to host ports `2211->2222` SSH, `8055->8080` HTTP, `21272->2121` FTP, `46353->4450` SMB, `33077->3307` MySQL, and `44801->6380` Redis. Frontend defaults to `7119->80`. The production compose file does not publish PostgreSQL or Redis host ports. Named volumes persist PostgreSQL, Redis, replay files, host keys, and GeoIP data.

### `honeypot-network/dev.compose.yml`

Adds host-exposed infrastructure/API/frontend ports: PostgreSQL `53743->5432`, Redis `16329->6379`, backend API `8184->8000`, and Vite `56722->5173`. Honeypot host ports are SSH 1262, HTTP 8339, FTP 2633, SMB 4459, MySQL 3344, and Redis decoy 6355. Named volumes are used for dev database and Go caches, with source mounts for Go and frontend.

The documented root setup launches a Windows/WSL Python app, while the prompt requires Docker Desktop with Go/Postgres/Redis/React and Kali containers. This mismatch must be resolved before claiming a baseline.

## 9. Current deployment instructions

- Root README: install Python 3.12, run `start_hive.ps1` or `py -3.12 server.py`, open `http://localhost:8080`; optionally use root Docker Compose or WSL setup script.
- Nested Go README: copy `honeypot-network/.env.example` to `.env`, run `docker compose -f dev.compose.yml up -d` from the nested directory; its published local UI/API/decoy ports differ from root documentation. Production uses `compose.yml`.
- The Go README describes a demo URL and exposes SSH instructions for a fake shell. Baseline operation has not yet been verified in this audit.
- `setup_wsl.ps1` enables Windows optional features, updates WSL, selects WSL2, and installs Ubuntu 24.04. That differs from the requested Kali-as-Docker-container constraint, so it should not be the primary lab workflow.

## 10. Security limitations and concerns

1. Both variants bind honeypot ports broadly by default. Root API and CORS are unauthenticated/open; the Go API has CORS configuration but the inspected route list contains no authentication layer.
2. Go credentials are stored and retrievable in clear text by the credentials stats endpoint. Credential capture retention, masking, access control, and data handling need review.
3. Root seed events are synthetic but stored indistinguishably from captured observations. They can mislead evaluation unless clearly flagged or removed from analytic paths.
4. The Python API accepts unbounded request bodies and arbitrary field types; permissive input handling can make malformed requests cause storage errors.
5. The Go event bus intentionally drops events when a subscriber queue is full. Pipeline errors do not stop subsequent stream publication.
6. The Go code includes upload capture and a fake SSH command interpreter. The code should be reviewed to prove that attacker-supplied commands/files never execute on the host and that uploads have strict size, path, and storage controls.
7. Default compose credentials in the Go files use `hive` / `hive`; deployments need local-only secrets and must not be publicly exposed. In production compose, default CORS origins are localhost plus localhost:3000, but listener bind and published ports remain available on host interfaces unless constrained.
8. Root Compose does not persist its SQLite file; root README documents this, but this risks losing demonstration data on container recreation.
9. Captured IPs, credentials, command text, and uploads may contain sensitive information. There is no clear retention/deletion policy across the two variants.
10. This source audit did not perform a dynamic security assessment, network scan, dependency vulnerability scan, or license legal review.

## 11. Performance and reliability concerns

- Root listeners create one daemon thread per accepted connection, with no explicit per-IP or global concurrency cap, and several handlers have inconsistent socket timeouts. Long-lived/blocking clients can consume threads.
- Root SQLite serializes writes under a process lock and commits every event. SSE subscriber queues are bounded and insertion does not handle `queue.Full`, which can terminate delivery to a slow client.
- The Go event bus drops events on full buffers; processor writes are multiple independent operations per event. Worker count and buffers are constants/config defaults requiring load measurement.
- Go containers have no declared CPU/memory limits in the checked-in compose files.
- Database partition maintenance/retention and Redis stream trim behavior are present in implementation/configuration but not validated here.
- GeoIP database provisioning is not visibly included as a downloaded asset in the compose files; the configured volume may be empty. GeoIP startup behavior needs a baseline check.

## 12. Existing tests and dependencies

The Go tree contains unit tests for event bus, session tracker/recorder, SSH fake filesystem and commands, rate limiter, MITRE detector, IOC extraction, and tool fingerprints. There are no root Python tests and no visible frontend test files or test script in the inspected frontend package manifest. CI workflows are not present in the enumerated source list.

Go direct dependencies include Chi, pgx, go-redis, Goose, MaxMind DB, Cobra, zerolog, `x/crypto`, rate/sync/term packages, YAML, websocket, and redcon. Frontend dependencies include React/React Router, TypeScript, Vite, TanStack Query, Zustand, Recharts, Leaflet, and xterm.js. Root Python uses the standard library.

Tests and Docker startup were not run during this source audit; they are Phase 2 verification items.

## 13. Missing HIVE-X features

| Feature requested | Current evidence / gap |
| --- | --- |
| Unified attacker profile | Go attacker records and profile pages exist; root app has only a grouped summary. Does not yet establish requested service/event/session/IOC evidence in one investigation view. |
| Explainable risk score | Root has duplicated keyword heuristics; Go has a `threat_score` field but no score calculation/rules/history/severity/reasons module found. |
| Cross-service correlation | Go MITRE has a same-IP multi-service sliding window for T1046, but no investigation groups/timeline/confidence record; root has no correlation. |
| IOC extraction | Go code has extractors for source IP, URL/domain, and known tool user-agent, but processor wiring appears to persist only source-IP IOCs. Hash extraction and broad indicator evidence need validation/implementation. |
| ATT&CK evidence | Go rule detector exists; evidence is currently the event type string, with confidence fixed at 100. Needs explicit observed/inferred status and stronger supporting evidence. |
| STIX 2.1 | Go exporter and route exist; validation and idempotent/object relationship behavior are not demonstrated. |
| Incident management/reporting | No incident model, API, UI, or report export found. |
| Real-time alerts | Live events exist; separate alert rules, alert entity, delivery, deduplication/cooldown, and alert UI were not found. |
| Controlled simulation/evaluation | Root `attacks.sh` generates limited TCP/HTTP probes; no Docker Kali image/service or measured repeatable evaluation harness/results. |
| Single-Windows-PC Docker architecture | Go and root Compose definitions exist but no Kali container or dedicated restricted test network; WSL helper is Ubuntu and is not compliant with the stated Kali-container setup. |
| Professional HIVE-X docs | Root README documents the lightweight Python implementation; nested README documents the embedded project. Most requested root `docs/` documents are missing. |

## 14. License and attribution

The root `LICENSE` says MIT and names Ashwin Krishna (2026). `honeypot-network/LICENSE` and the nested README identify AGPL-3.0 and the source project as CarterPerez-dev's `honeypot-network`; source files also contain AngelaMos copyright headers and module path `github.com/CarterPerez-dev/hive`. Both license files must be preserved. The repository should explicitly document which components are derived from or copied from the AGPL source and verify the provenance/required notices before redistributing the combined work. The root MIT notice does not replace the nested AGPL obligations for that code. This is an engineering audit observation, not legal advice.

## 15. Known bugs / issues to verify

These are source-level risks or inconsistencies; they require runtime tests before being treated as confirmed runtime failures.

- The root Dockerfile copies only Python/static into a root Python container, while nested Go/React compose files are an independent deployment.
- Two distinct risk formulas exist in the root app; incoming API events get rescored, while seeded events retain hardcoded scores.
- Root sample data looks like captured events and affects counts/risk stats on first run.
- Root SSE subscriber queue overflow is not caught; a slow subscriber can make an event insert fail after its SQLite row was committed.
- Root API's `/api/events?limit=...` converts the query directly to `int` without range handling; malformed input may terminate that request with an unhandled exception.
- The root app's `sockets` all use AF_INET; IPv6 clients may not reach them, though client address normalization handles some IPv6 string prefixes.
- Go startup requires migrations, GeoIP data, DB and Redis readiness; production Compose's startup behavior and `EnsurePartitions` need verification.
- PostgreSQL partitioned table creation and indexes must be tested on the configured PostgreSQL version, including event writes and migration rollback.
- IOC extraction helpers are not obviously invoked by the Go processor, and Go MITRE evidence is minimal.
- Frontend build/API contracts need actual build and live API verification; TypeScript source presence is not proof of runtime functionality.

## 16. Recommended roadmap

Follow the phase ordering from the master prompt while selecting the Go project as the intended platform baseline and keeping the Python demo isolated until a deliberate migration/removal decision is made.

1. **Phase 2: baseline deployment.** Confirm Docker Desktop and local toolchain; validate `.env.example`; run the Go dev deployment; apply Goose migrations if required; verify DB, Redis, backend, frontend, all six decoys, event persistence, and dashboard data. Record actual results and blockers in `docs/BASELINE_TEST_RESULTS.md`.
2. **Phase 3: Kali container.** Add a Kali-based test client to an explicitly named Docker network with access only to intended honeypot ports. Verify network path and isolation, create benign repeatable probes, save test logs and methodology in `docs/KALI_TESTING_SETUP.md`.
3. **Phase 4: backend features.** First fix/cover baseline correctness, then add explainable configurable risk scoring/history, richer attacker profile, explicit event correlation groups/timelines, invoke and test IOC extraction, improve ATT&CK evidence semantics, validate STIX, add incident/report entities and real-time alerts.
4. **Phase 5: frontend.** Resolve the root-vs-Go frontend split, use only live APIs, and add investigation, severity, alert, report, and controlled simulation flows once backend contracts exist.
5. **Phase 6: evaluation.** Run repeatable controlled tests and measure capture/persistence/UI latency and rule outcomes; publish no invented accuracy or latency numbers.
6. **Phase 7: final validation.** Run Go tests/build, frontend checks, compose health checks, integration/e2e scenarios, persistence/export checks, and a safety review; document observed limitations and results.

### Complexity estimate

| Module | Estimated effort | Main challenge |
| --- | --- | --- |
| Docker/Kali baseline | Medium | Compose network design, endpoint mapping, data/migration provisioning, and isolating the test client |
| Attacker profiling | Medium | Stable aggregates and linking sessions/events/IOCs without asserting identity |
| Explainable scoring | Medium | Defensible rule weights, historical score storage, and API/UI explainability |
| Cross-service correlation | High | Time-window grouping, evidence/confidence, state management, and avoiding false identity claims |
| IOC/ATT&CK/STIX | Medium to high | Correct processor wiring, provenance/confidence, standards validation, and repeatable exports |
| Incident/reporting | High | Persistent lifecycle model, evidence snapshots, report generation, and access/data controls |
| Real-time alerts | Medium | Rule evaluation, deduplication/cooldowns, durable state, and dashboard delivery |
| Dashboard integration | High | Existing app split and ensuring all visualizations reflect live backend data |
| Evaluation/validation | Medium to high | Controlled reproducible scenarios and reliable end-to-end measurements |

## 17. Phase 1 disposition

The audit is complete. The repository is not yet a single coherent deployment: the root Python application and nested Go application need a deliberate baseline selection. No application code was changed as part of this audit. The next phase should begin by verifying the Go deployment and its prerequisites on the existing Windows/Docker Desktop machine, then documenting observed baseline results before feature development.

## Post-audit implementation update

After this initial snapshot, work on `feature/hive-x-platform` selected `honeypot-network/` as the platform implementation and added:

- `internal/risk/` scoring with configurable weights, per-event reasons, severity, and persisted risk history.
- Same-source-IP correlation groups over a configurable UTC window, API endpoints, and dashboard timelines.
- Processor wiring for the existing IOC extractor, so supported source IP, URL/domain, and known-tool user-agent extractions are persisted.
- A Kali Docker profile with a dedicated internal network, loopback-only host port defaults, and a controlled smoke script.
- API redaction for password values in credential summaries; the database still contains captured credential text.
- REST and WebSocket event payload redaction for structured password/pass/secret/token/authorization fields.

Go tests, `go vet`, targeted frontend type/lint/SCSS checks, frontend build, and YAML parsing have passed. Docker-based startup, migrations, protocol integration, and Kali smoke execution remain unverified because Docker Desktop is not available in the environment.

## Repository consolidation

The Go/React platform was promoted to the repository root so Go, frontend, migrations, Docker, tests, and learning materials share one project and one set of commands. The duplicate Python/SQLite app, its static dashboard, and its separate Docker/launcher scripts were removed. The original AGPL-3.0 license is now the root `LICENSE`; the previous root MIT notice is retained in `LICENSE-MIT`. Runtime validation status above is unchanged: Docker-based startup and integration still need to be tested on a machine with Docker Desktop.
