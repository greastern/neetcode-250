# Shipments service: next tickets (spec only — you write the tests)

These come after the tested tickets in TICKETS.md. They're written the way senior engineers get work: acceptance criteria, no tests. **Turn every bullet into a failing test first**, then build. Ask Claude or `go run ./ai` to review your PR as a staff engineer would.

**BE-501 · Structured logging with slog and request IDs.** Every request logs method, path, status, duration and a request ID (taken from `X-Request-ID`, or generated). The request ID is in the response headers and available to handlers through `context`. JSON logs in production, text logs locally.

**BE-502 · Metrics endpoint.** `GET /metrics` exposes request count, error count and latency histogram per route (RED metrics). Route labels use the pattern (`/shipments/{id}`), never raw IDs (cardinality).

**BE-503 · Cursor pagination.** `GET /shipments?after=<cursor>&limit=` with an opaque cursor; stable under concurrent inserts (test: insert while paging, no duplicates and no skips). Keep `page` working for old clients and mark it deprecated in a response header.

**BE-504 · API keys and tenant isolation.** Each request needs `Authorization: Bearer <key>`; keys map to a tenant; tenants only see their own shipments (test: tenant A gets 404 for tenant B's shipment, not 403 — explain why in the PR). Store key hashes, not keys; compare in constant time.

**BE-505 · Postgres store behind an interface.** Extract a `Repository` interface; keep the memory implementation for tests; add a Postgres one with migrations and Docker Compose. The same test suite runs against both (integration tests behind a build tag).

**BE-506 · Timeouts and graceful shutdown.** `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` set with reasons; SIGTERM drains in-flight requests for up to 10 s; the webhook dispatcher (SHIP-402) stops cleanly.

**BE-507 · OpenAPI spec plus a contract test.** Write `openapi.yaml` for every endpoint; a test loads it and checks real responses match the schemas.

**BE-508 · Sign webhooks.** HMAC-SHA256 signature header over timestamp + body; document verification for customers; reject replays older than 5 minutes on the receiving side (write the verifier too).

**BE-509 · Streaming CSV import.** `POST /shipments/import` streams a CSV of any size with `encoding/csv`; validates each row; returns per-row errors; body limit 50 MB; decide all-or-nothing vs partial success and defend it.

**BE-510 · Dockerfile and a deploy pipeline.** Multi-stage build to a distroless image under 30 MB; GitHub Actions builds and pushes on tags; health check endpoint `/healthz`.

**BE-511 · gRPC endpoint.** `GetShipment` and `ListShipments` over gRPC alongside HTTP, sharing the same repository.

**BE-512 · ETag caching.** `GET /shipments/{id}` returns an ETag; `If-None-Match` returns 304; status changes change the ETag.

**BE-513 · Load test and fix the first bottleneck.** Load-test with k6 or vegeta at increasing rates; record p50/p99 and errors; profile with pprof; fix the first real bottleneck; include before/after numbers.

**BE-514 · Feature flags.** Flags from a JSON file reloaded without restart; per-tenant overrides; a flag gates the idempotency behaviour from SHIP-203.

**BE-515 · Background ETA recomputation.** A job recomputes ETAs (SHIP-401 routing) when legs change; runs at most once at a time across replicas (explain how you'd enforce that with Postgres advisory locks).

**BE-516 · Audit log.** Every state change records who, what, when, before/after; append-only; queryable per shipment; never blocks the main request path.
