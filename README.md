# HIVE-X

**HIVE-X: Intelligent Honeypot Network and Threat Intelligence Platform** is an educational cyber deception platform for a single Windows 11 development machine. The main implementation is the Go and React project in [`honeypot-network/`](honeypot-network/README.md), which runs with Docker Desktop. Kali is provided as an optional Docker test client on a restricted lab network.

## Current platform

- Six simulated services: SSH, HTTP, FTP, SMB negotiate, MySQL, and Redis.
- Central event processing with PostgreSQL persistence, Redis Streams, a REST API, and WebSocket updates.
- Existing session and attacker views, deterministic MITRE ATT&CK rules, IOC/STIX features, and session replay.
- New explainable rule-based event risk scores with severity and persisted per-event reasons.
- New same-source-IP correlation groups and event timelines over a configurable UTC time window. A shared source IP is evidence of a technical relationship, not proof of a shared person or operator.
- Optional Kali Linux rolling container with safe, synthetic test traffic for this HIVE-X deployment.

Risk scores are rule-based. HIVE-X does not claim machine learning. The six root-level sample events are from an older Python demo and are not part of the Go platform's event data.

## Run locally on Windows

Install Docker Desktop with the Linux container backend enabled. From PowerShell:

```powershell
Set-Location .\honeypot-network
Copy-Item .env.example .env
docker compose -f dev.compose.yml up -d postgres redis
docker compose -f dev.compose.yml run --rm backend go run ./cmd/hive migrate up
docker compose -f dev.compose.yml up -d --build backend frontend
```

Open the dashboard at [http://localhost:56722](http://localhost:56722). The backend health API is [http://localhost:8184/api/health](http://localhost:8184/api/health). Published ports bind to `127.0.0.1` by default. The Go project can also be developed without Docker if Go 1.25, PostgreSQL, Redis, and the frontend toolchain are installed separately.

## Controlled Kali test

Start the profile-enabled Kali container and run its smoke scenario:

```powershell
docker compose -f dev.compose.yml --profile testing up -d --build
docker compose -f dev.compose.yml exec kali-test bash /opt/hive-tests/smoke.sh
```

The Kali container joins an internal Docker network shared with the backend only. It does not join the PostgreSQL/Redis network and has no published host ports. The smoke script probes HIVE-X services using synthetic credentials, then checks persisted events and a multi-service correlation through the API.

Stop containers without removing stored data:

```powershell
docker compose -f dev.compose.yml --profile testing stop
```

## Documentation

- [Installation and operation](docs/INSTALLATION.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Docker networking](docs/DOCKER_NETWORKING.md)
- [Kali testing setup](docs/KALI_TESTING_SETUP.md)
- [API](docs/API_DOCUMENTATION.md)
- [Database schema](docs/DATABASE_SCHEMA.md)
- [Risk scoring and threat intelligence](docs/THREAT_INTELLIGENCE.md)
- [Testing](docs/TESTING.md)
- [Security and data handling](docs/SECURITY.md)
- [Project report outline and known limits](docs/PROJECT_REPORT.md)
- [Initial repository audit](docs/PROJECT_AUDIT.md)

## Repository layout and source relationship

`honeypot-network/` contains the Go/React implementation and preserves the source repository's AGPL-3.0 license and notices. The root `server.py`, `honeypots.py`, `static/`, and root Docker files are an older lightweight Python demo, documented separately in the nested project history; they are not the Docker baseline described above. See the licenses in the root and nested directories before redistributing a combined version. Do not remove upstream attribution.

All services are simulations for an isolated, owned lab. Do not publish the decoys or the unauthenticated dashboard/API to an untrusted network.
