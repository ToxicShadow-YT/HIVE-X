# API Documentation

The Go API is served at port 8000 inside the backend container and at `http://localhost:8184/api` in the dev Compose setup. Most endpoints wrap results in `{ "data": ... }`; list endpoints may also return `total`, `limit`, and `offset`.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/health` | Backend health and sensor/version |
| GET | `/api/stats/overview` | Total events, active sessions, event counts by service |
| GET | `/api/stats/countries` | Country counts |
| GET | `/api/stats/credentials` | Username counts and password attempt counts; password values are redacted |
| GET | `/api/events?limit=50&offset=0` | Recent events; optional `ip` filter |
| GET | `/api/sessions` | Session list; optional service and pagination |
| GET | `/api/sessions/{id}` | Session details |
| GET | `/api/sessions/{id}/replay` | Asciicast replay |
| GET | `/api/attackers` | Attacker/source summaries |
| GET | `/api/attackers/{id}` | Attacker profile |
| GET | `/api/attackers/{id}/risk-history?limit=50` | Per-event score history and reasons |
| GET | `/api/correlations?limit=50&offset=0` | Multi-service groups by source IP and time bucket |
| GET | `/api/correlations/{id}` | Correlation evidence and ordered event timeline |
| GET | `/api/mitre/techniques` | Embedded technique catalog |
| GET | `/api/mitre/heatmap` | Detected technique counts |
| GET | `/api/iocs` | IOC list |
| GET | `/api/iocs/export/stix` | STIX bundle export |
| GET | `/api/iocs/export/blocklist?format=plain` | Supported blocklist export |
| GET | `/api/sensors` | Sensor status |
| WS | `/ws/events` | Live event stream |

Event JSON now includes `risk_score` (0–100), `severity` (`low`, `medium`, `high`, `critical`), and `risk_reasons`. The score is based on the rules described in [Threat intelligence](THREAT_INTELLIGENCE.md). Sensitive structured fields in event service data are redacted in REST and WebSocket responses.

Correlation group detail reports its basis, configured window length, touched services, evidence statements, and matching events. It groups only equal source IPs; no cross-IP identity inference is made.

The API does not currently provide authentication. Keep it bound to localhost and do not expose it to an untrusted network.
