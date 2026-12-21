# Database Schema

The Go platform uses PostgreSQL migrations in `honeypot-network/migrations/` and Redis Streams for event streaming. Apply migrations with the CLI before starting the backend.

## Main entities

| Table | Stored data |
| --- | --- |
| `sensors` | Sensor identifier, region, service list, status |
| `sessions` | Connection/session metadata and summary |
| `events` | Timestamped service events and JSON service data; range-partitioned by timestamp |
| `attackers` | Aggregated source-IP profile, first/last seen, counts, and maximum event risk score |
| `credentials` | Authentication attempt metadata; source and protocol fields |
| `captured_files` | FTP file metadata, hashes, and optional content |
| `iocs` | Deduplicated indicator value/type and observation metadata |
| `mitre_detections` | Rule detections with technique, tactic, evidence, and time |
| `attacker_risk_history` | Per-event score, severity, source, and explainable reasons |
| `correlation_groups` | Per-source-IP aggregate for a configured UTC time bucket and observed services |

`events`, `sessions`, and `credentials` are partitioned. The backend creates event/session partitions at startup, and migrations create the parent tables and indexes. PostgreSQL integration and migration execution still require Docker/PostgreSQL runtime verification.

Risk history stores the full score result for each persisted event. The `attackers.threat_score` field records the maximum observed event score, not a separate long-term cumulative formula.

Correlation groups do not assert a person or campaign. They are keyed by source IP and bucket start plus bucket length. Event timeline details are retrieved by matching the group source and time range.

## Retention and sensitive fields

There is no automated retention policy yet. The credential summary API redacts password values, but the database still stores captured credential strings. Credentials, raw service data, and uploaded file content can be sensitive; storage encryption, access control, and retention need additional work before any non-local deployment.
