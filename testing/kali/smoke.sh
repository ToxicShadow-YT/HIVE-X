#!/usr/bin/env bash
set -euo pipefail

TARGET="${HIVE_TARGET:-backend}"
API="http://${TARGET}:8000"

echo "[1/5] Check backend health"
curl --fail --silent --show-error --max-time 3 "${API}/api/health" >/dev/null

echo "[2/5] Probe only the six local HIVE-X decoy ports"
nmap -n -Pn -sT --reason -p 2222,8080,2121,4450,3307,6380 "$TARGET"

echo "[3/5] Send a synthetic HTTP request"
curl --silent --show-error --max-time 3 "http://${TARGET}:8080/wp-login.php" >/dev/null

echo "[4/5] Send synthetic FTP and Redis protocol lines"
printf 'USER hivex-test\r\nPASS synthetic-only\r\nQUIT\r\n' | nc -w 2 "$TARGET" 2121 >/dev/null
printf '*1\r\n$4\r\nPING\r\n' | nc -w 2 "$TARGET" 6380 >/dev/null

echo "[5/5] Verify that recent persisted events include multiple services"
python3 - "$API" <<'PY'
import json
import sys
import time
import urllib.request

api = sys.argv[1]
expected = {"http", "ftp", "redis"}
deadline = time.monotonic() + 15
while time.monotonic() < deadline:
    with urllib.request.urlopen(f"{api}/api/events?limit=500", timeout=5) as response:
        events = json.load(response).get("data", [])
    services = {event.get("service_type") for event in events}
    with urllib.request.urlopen(f"{api}/api/correlations?limit=100", timeout=5) as response:
        groups = json.load(response).get("data", [])
    if expected.issubset(services) and any(len(set(group.get("services", []))) >= 2 for group in groups):
        print(f"Verified {len(events)} recent events across {len(services)} services and a multi-service group")
        break
    time.sleep(0.5)
else:
    missing = sorted(expected - services)
    if missing:
        raise SystemExit(f"Missing persisted service events: {', '.join(missing)}")
    raise SystemExit("No same-source multi-service correlation was returned")
PY
