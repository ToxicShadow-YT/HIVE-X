# Kali Docker Testing Setup

## Purpose

Kali is a controlled client container on the same Windows/Docker Desktop machine. It sends synthetic traffic only to the local HIVE-X backend. It is not a separate physical device or VM.

## Start the environment

From the repository root, after applying database migrations:

```powershell
docker compose -f dev.compose.yml --profile testing up -d --build
docker compose -f dev.compose.yml exec kali-test bash /opt/hive-tests/smoke.sh
```

The script checks backend health, probes the six decoy ports, sends one fake HTTP request, submits synthetic FTP credentials (`hivex-test` / `synthetic-only`), sends Redis PING, and verifies that events and a multi-service group are returned by the API.

## Isolation

`kali-test` joins only the internal `honeypot-lab` network. The backend joins that network and the application network; PostgreSQL, Redis infrastructure, and frontend do not join the lab network. Kali has no published host ports, runs as an unprivileged UID, drops capabilities, uses a read-only root filesystem, and has memory/CPU/PID limits.

## Repeatability and logs

Capture terminal output for a test run:

```powershell
docker compose -f dev.compose.yml exec kali-test bash /opt/hive-tests/smoke.sh *>&1 | Tee-Object -FilePath .\kali-smoke.log
```

The script is a controlled functional smoke test, not a performance benchmark or attack simulation against third-party infrastructure. It does not prove every protocol feature is complete.

## Current verification status

The Compose integration and script are checked into source, but they have not been run because Docker Desktop is unavailable in the current environment. Record actual results here after running them; do not report expected output as a successful test.
