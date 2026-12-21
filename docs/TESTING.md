# Testing

## Go tests

From `honeypot-network/` with Go 1.25 installed:

```powershell
go test ./...
go test -race ./internal/risk ./internal/event ./internal/session
```

## Frontend checks

From `honeypot-network/frontend/`:

```powershell
pnpm install --frozen-lockfile
pnpm build
pnpm lint
pnpm lint:scss
```

`pnpm-workspace.yaml` explicitly permits the esbuild install hook and disables the optional Parcel watcher hook. The build currently warns that its generated JavaScript bundle is larger than 500 kB.

## Docker integration

After Docker Desktop is installed and migrations are applied, run the Kali smoke test documented in [Kali testing setup](KALI_TESTING_SETUP.md). It checks basic decoy connectivity, event persistence, and cross-service grouping. Each protocol should also be exercised independently for protocol-specific behavior; an open port alone is not a functional verification.

## Measured results

Do not report latency, detection accuracy, false-positive rate, or protocol success percentages until they have been measured using repeatable scenarios. The current source environment does not have Docker Desktop, so end-to-end results are not yet available.
