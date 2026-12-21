# Baseline and Build Verification

**Status:** local source checks pass; Docker-based runtime baseline remains unverified because Docker Desktop/CLI is unavailable on this Windows machine.

## Environment

| Check | Result |
| --- | --- |
| Python | `py -3.12 --version` returned Python 3.12.10 |
| Node | `node --version` returned v24.22.3 |
| pnpm | `pnpm --version` returned 11.25.0 |
| Go | No system Go installation was found. A temporary Go 1.25.0 archive was downloaded and its SHA-256 matched the official release checksum; the extracted toolchain was used for local Go checks. |
| Docker Desktop / Docker CLI | Not installed or available; Compose commands could not run. |

## Checks completed

| Check | Result |
| --- | --- |
| Existing and new Go packages | `go test ./...` passed from `honeypot-network/` after feature changes |
| Risk scoring rules | Unit tests cover thresholds, configurable weights, same-source windows, and out-of-order worker completion |
| Frontend TypeScript and Vite bundle | `pnpm build` passed from `honeypot-network/frontend/` |
| Frontend bundle warning | Generated JS is about 1.32 MB uncompressed; Vite reported its >500 kB chunk warning |
| Compose YAML/runtime | Not validated; Docker CLI/Desktop unavailable |
| PostgreSQL migrations and persistence | Not run |
| Redis, backend health, six protocol listeners | Not run |
| Kali network isolation and test script | Not run |
| Dashboard against live API | Not run |

The frontend install policy now allows esbuild's build hook and disables the optional Parcel watcher hook in `frontend/pnpm-workspace.yaml`; `pnpm install --frozen-lockfile` completed successfully.

## Runtime blocker

The new risk/correlation code and Kali Compose profile need execution against PostgreSQL, Redis, and Docker networking before the baseline can be declared stable. Install and start Docker Desktop, then follow `docs/INSTALLATION.md` and record actual migration, health, event persistence, and Kali smoke-test results. The previous root Python demo was left stopped because its decoy listeners bind to all IPv4 interfaces.

No end-to-end capture, latency, accuracy, or false-positive result is claimed by this report.
