# HIVE-X

HIVE-X is a Windows-hosted honeypot lab with a web dashboard for viewing captured interactions. The dashboard and six protocol decoys run on Windows; WSL can be used as a separate, controlled test machine.

## Features

- Live event feed, attacker summaries, protocol activity, and risk scores
- SQLite event storage in `hivex.db`
- Decoy listeners for SSH, HTTP, FTP, SMB, MySQL, and Redis
- Simple JSON API and server-sent events for dashboard updates
- Sample events are added to a new or empty database so the dashboard is populated on first launch

## Run on Windows

Install Python 3.12, open PowerShell in the project directory, and start HIVE-X:

```powershell
.\start_hive.ps1
```

Alternatively, run the server directly:

```powershell
py -3.12 server.py
```

If the Python launcher is unavailable, run `python server.py` with Python 3.12 on `PATH`.

Open [http://localhost:8080](http://localhost:8080). The health endpoint is [http://localhost:8080/api/health](http://localhost:8080/api/health).

To select a different dashboard port or database file:

```powershell
py -3.12 server.py --port 8080 --db .\hivex.db
```

The server accepts `--host` as well; it defaults to `0.0.0.0` so a lab machine such as WSL can reach the decoys. See the safety notes before changing the bind address or firewall.

## WSL lab

`setup_wsl.ps1` enables the Windows Subsystem for Linux and Virtual Machine Platform features, updates WSL, and requests installation of Ubuntu 24.04. Run it from an elevated PowerShell session if WSL is not already configured, then restart Windows if prompted.

Keep the WSL-to-Windows setup on a private, isolated lab network. The repository includes `attacks.sh` as a controlled interaction simulator; use it only against this HIVE-X instance that you own, never against public or third-party systems.

## Decoy ports

| Service | Port | Purpose |
| --- | ---: | --- |
| Dashboard and API | 8080 | Web UI, JSON API, event stream |
| SSH | 2222 | Records connections and handshake probes |
| HTTP | 8081 | Fake portal that records requests |
| FTP | 2121 | Records FTP commands |
| SMB | 4455 | Records protocol probes |
| MySQL | 3307 | Records handshake attempts |
| Redis | 6380 | Records commands |

The decoys are simulations, not production services. Their responses are intentionally simplified and should not be treated as secure or functional substitutes for the real protocols.

## Docker

With Docker Compose installed, build and start the container:

```powershell
docker compose up --build
```

Stop it with `Ctrl+C`; run `docker compose down` to remove the stopped container. The Compose file publishes the dashboard and decoy ports listed above.

The Compose file does not configure a database volume, so event data in the container is not preserved when that container is removed.

## API

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Health status |
| `GET` | `/api/events?limit=100` | Recent events |
| `GET` | `/api/stats` | Event and protocol counts |
| `GET` | `/api/attackers` | Aggregated source summaries |
| `GET` | `/api/stream` | Server-sent event stream |
| `POST` | `/api/events` | Add an event |

## Safety and data

- Keep HIVE-X on an isolated host-only or private lab network. Do not expose its ports to the internet or networks you do not control.
- The listeners bind to all interfaces, and the dashboard/API has no authentication. Restrict access with your host firewall and do not forward these ports from a router.
- Captured event details and source addresses are stored locally in `hivex.db`. Treat this database as potentially sensitive; back it up or remove it according to your lab's retention requirements.
- Use only synthetic credentials and test traffic. The decoys are not designed to safely receive real secrets or handle hostile production traffic.

## Project layout

- `server.py` — dashboard HTTP server, API, and SQLite event store
- `honeypots.py` — protocol decoy listeners
- `static/` — dashboard frontend
- `start_hive.ps1` — Windows launcher
- `setup_wsl.ps1` — optional WSL setup helper
- `attacks.sh` — controlled lab interaction simulator for WSL
- `docker-compose.yml` and `Dockerfile` — container configuration
