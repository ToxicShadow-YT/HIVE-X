# Docker Networking

The Compose project is intended for one Windows PC. Docker Desktop provides the Linux containers and private virtual networks.

```mermaid
flowchart TB
  subgraph default[Compose default network]
    Frontend[React frontend]
    Backend[Go backend]
    PG[(PostgreSQL)]
    Redis[(Redis infrastructure)]
    Backend --> PG
    Backend --> Redis
    Frontend --> Backend
  end
  subgraph lab[Internal honeypot-lab network]
    Kali[Kali test client]
    Backend
    Kali --> Backend
  end
  Host[Windows localhost] --> Frontend
  Host --> Backend
```

Kali is attached only to `honeypot-lab`; it resolves the backend using Compose DNS name `backend` and contacts the container's decoy ports directly. PostgreSQL and infrastructure Redis remain on the default Compose network. `honeypot-lab` is marked `internal: true`, and the Kali service has no host-published ports.

Host-published development ports bind to `127.0.0.1` by default: dashboard 56722, backend API 8184, SSH 1262, HTTP 8339, FTP 2633, SMB 4459, MySQL 3344, Redis decoy 6355, PostgreSQL 53743, and infrastructure Redis 16329. Inside the Docker network, the backend listens on its service ports: 8000 (API), 2222, 8080, 2121, 4450, 3307, and 6380 (decoys).

Changing the bind address to a LAN interface can expose an unauthenticated API and decoy services. Keep the default loopback mapping for a local demo.
