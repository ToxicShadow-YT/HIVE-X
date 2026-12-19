#!/usr/bin/env bash
set -euo pipefail

TARGET="${1:-}"
if [[ -z "$TARGET" ]]; then
  echo "Usage: ./attacks.sh <WINDOWS_HOST_IP>"
  exit 1
fi

echo "[+] HIVE-X controlled WSL attack simulation"
echo "[+] Target: $TARGET"

for i in 1 2 3 4 5; do
  curl -s --max-time 2 "http://$TARGET:8081/admin/config.php" >/dev/null || true
  timeout 2 bash -c "exec 3<>/dev/tcp/$TARGET/2222" >/dev/null 2>&1 || true
done

timeout 2 bash -c "exec 3<>/dev/tcp/$TARGET/2121; echo 'USER admin' >&3" >/dev/null 2>&1 || true
timeout 2 bash -c "exec 3<>/dev/tcp/$TARGET/6380; printf '*1\r\n\$4\r\nPING\r\n' >&3" >/dev/null 2>&1 || true
timeout 2 bash -c "exec 3<>/dev/tcp/$TARGET/4455; printf '\x0a\x00\x00' >&3" >/dev/null 2>&1 || true
timeout 2 bash -c "exec 3<>/dev/tcp/$TARGET/3307; printf '\x0aHIVE-X\x00root' >&3" >/dev/null 2>&1 || true

echo "[+] Simulation complete. Open http://localhost:8080"
