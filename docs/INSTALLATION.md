# Installation and Operation

## Requirements

- Windows 11 and Docker Desktop using Linux containers.
- PowerShell and Git.
- Docker Desktop must be running before Compose commands.
- Optional local tools for source development: Go 1.25 and Node.js/pnpm compatible with the nested lockfile.

## Start the Go platform

From the repository root:

```powershell
Set-Location .\honeypot-network
Copy-Item .env.example .env
docker compose -f dev.compose.yml up -d postgres redis
docker compose -f dev.compose.yml run --rm backend go run ./cmd/hive migrate up
docker compose -f dev.compose.yml up -d --build backend frontend
```

The local dashboard is at `http://localhost:56722`; backend API is at `http://localhost:8184/api`. Default host bindings are loopback only. To change them deliberately, set `HIVE_BIND_ADDRESS` in `.env` and review Windows Firewall scope first.

For controlled Kali testing, use `docker compose -f dev.compose.yml --profile testing up -d --build` and follow [Kali testing setup](KALI_TESTING_SETUP.md).

## Stop and preserve data

```powershell
docker compose -f dev.compose.yml --profile testing stop
```

Named PostgreSQL, Redis, replay, and host key volumes remain in place. Do not use `docker compose down -v` for routine cleanup.

## Configure risk and correlation

The default risk rules are applied by `internal/risk.DefaultRules()`. To override the scoring weights, copy `config.example.yaml` to `config.yaml` in `honeypot-network/` and change the numbers as needed:

```yaml
risk:
  authentication_failure: 20
  repeated_authentication: 20
  scan: 15
  exploit_attempt: 35
  suspicious_command: 25
  rapid_activity: 10
  multi_service: 15
correlation_window_minutes: 10
```

The dev backend mounts the project directory and uses `config.yaml` by default. `HIVE_CORRELATION_WINDOW_MINUTES` can override the window through Compose if set in `.env`. Risk YAML weights are static across restarts and are not automatically reloaded.

## Database migrations

Run `hive migrate up` before starting the backend for a fresh database. To inspect migration state, run `docker compose -f dev.compose.yml run --rm backend go run ./cmd/hive migrate status`. Applying new migrations preserves existing volume data.
