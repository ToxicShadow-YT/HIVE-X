# Security and Data Handling

HIVE-X is an educational deception lab, not a hardened production service. Keep all components on a private local Docker network.

## Network controls

- Development Compose publishes host ports on `127.0.0.1` by default.
- Kali is isolated on an internal Docker network and can reach only the backend's decoy services.
- Do not set `HIVE_BIND_ADDRESS` to a LAN or public interface for a demo.
- The dashboard/API has no authentication; do not expose it to untrusted clients.

## Captured data

The platform may store source IP addresses, usernames, passwords, commands, HTTP request metadata, uploads, and replay data. REST event responses and WebSocket event payloads redact structured password/pass/secret/token/authorization fields, and the credential summary API redacts password values. PostgreSQL still stores captured credential strings. Use synthetic test credentials only. Store Docker volumes as sensitive data and define retention/deletion before broader use; credential-at-rest hashing/encryption and API access control remain areas for improvement.

## Containment

- Decoys are simulations and must not execute received commands on the host.
- Kali's smoke script targets the Compose backend DNS name and uses synthetic input only.
- Do not run the test script against public or third-party systems.
- Keep database and Redis infrastructure ports local; Kali does not need them.

## Source and licensing

The Go/React application is distributed under AGPL-3.0; preserve the root `LICENSE` and original copyright headers. `LICENSE-MIT` retains the separate MIT notice from the retired Python demo. Review the applicable license terms before redistributing modifications.
