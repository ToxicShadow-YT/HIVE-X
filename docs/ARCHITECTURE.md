# HIVE-X Architecture

## Runtime layout

The Go backend, React dashboard, Docker configuration, and learning materials are maintained together at the repository root. On the single Windows host, Docker Desktop runs the backend, PostgreSQL, Redis, and dashboard. The optional Kali test client joins only the backend's decoy network.

```mermaid
flowchart LR
  Kali[Kali test container] -->|decoy TCP ports| Backend[Go backend and six honeypots]
  Browser[Windows browser] -->|HTTP / WebSocket| Frontend[React dashboard]
  Frontend -->|REST / WebSocket| Backend
  Backend --> Bus[Bounded in-process event bus]
  Bus --> Processor[Workers: risk, GeoIP, ATT&CK]
  Processor --> Postgres[(PostgreSQL)]
  Processor --> Redis[(Redis Streams)]
  Backend --> Correlation[(Correlation groups)]
  Backend --> History[(Risk history)]
  Postgres --- Backend
  Redis --- Backend
```

The normal Compose network carries backend, PostgreSQL, Redis, and frontend traffic. An additional internal `honeypot-lab` network connects the backend and Kali only. PostgreSQL and Redis are not attached to that testing network.

## Event flow

1. A protocol handler creates a structured event with source address, service, timestamp, and service-specific metadata.
2. The event bus distributes it to bounded subscribers. Its current behavior is non-blocking and can drop events when a subscriber buffer is full.
3. The processor scores observable behavior using configurable rules, attempts GeoIP enrichment, and applies existing deterministic MITRE rules.
4. The backend persists the event, session/attacker aggregates, detections, risk history, IOC records, and source/time correlation aggregate to PostgreSQL.
5. Events are published to Redis Streams and WebSocket clients.
6. The React dashboard reads event, attacker, risk history, and correlation APIs.

Persistence operations are currently separate writes; a failure in one associated record is logged and does not roll back the event row. This remains a reliability limitation.

## Modules

| Module | Responsibility |
| --- | --- |
| `internal/sshd`, `httpd`, `ftpd`, `smbd`, `mysqld`, `redisd` | Simulated protocol services; commands are handled in decoy code and must not be executed on the Windows host |
| `internal/event` | Event bus and enrichment/persistence pipeline |
| `internal/risk` | Explainable per-event risk scoring and short-window source-IP indicators |
| `internal/mitre` | Existing rule-based ATT&CK detections |
| `internal/intel` | Existing IOC helpers, tool fingerprints, STIX, and blocklist exports |
| `internal/store` | PostgreSQL repositories and Redis Stream publisher |
| `internal/api` | REST endpoints and WebSocket stream |
| `frontend/src` | React pages, API hooks/types, and live dashboard |

## Correlation semantics

Groups use the same observed source IP and a fixed UTC time bucket whose duration is configurable in minutes. The API includes evidence for that grouping rule. It does not infer that different IPs belong to one actor, and it does not claim personal identity.
