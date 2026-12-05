# API track: understand, design, build and consume every kind of API

APIs come up in every back end interview and in most practical rounds. This track uses the repo's real code: the Go shipments service (`company/shipments`) is the API you build and change, the Swift Dispatch app (`company/DispatchApp`) is a client that calls it, and GitHub's APIs (through `gh api`, which is already set up) are the third-party APIs you consume.

The plan schedules one lesson every third day from day 101. Many lessons point at a ticket that *is* the exercise. When you finish a lesson, get grilled on it: `go run ./ai domain -track api` (deep-dive questions) or `go run ./ai design -track api` (API design rounds).

**Start the API:** `go run ./company/shipments/cmd/shipmentsd`, then try `curl -i localhost:8080/shipments?limit=2`.

| # | Lesson | Learn | Do |
|---|---|---|---|
| 1 | HTTP anatomy | Methods, status code classes, headers, body; what `curl -i -v` shows | Curl every shipments endpoint; read each status code and header out loud |
| 2 | REST resource design | Nouns not verbs, collections vs items, sub-resources, which methods are safe and idempotent | Design REST endpoints for InventoryKit (carts, items, stock) on paper |
| 3 | Errors | Status codes that tell the truth; a consistent error body ([RFC 9457](https://www.rfc-editor.org/rfc/rfc9457) problem details) | SHIP-102, then switch the shipments errors to problem-details JSON |
| 4 | Strict input | `json.Decoder.DisallowUnknownFields`, size limits (`http.MaxBytesReader`), validation messages | Make POST /shipments reject unknown fields and huge bodies |
| 5 | Pagination | Offset vs cursor (keyset); why offset breaks under inserts | SHIP-101, then BE-503 |
| 6 | Filtering, sorting, sparse fields | `?status=IN_TRANSIT&sort=-createdAt&fields=id,status` | Add filtering by status to GET /shipments |
| 7 | Idempotency | Safe retries, Idempotency-Key, PUT vs POST | SHIP-203 |
| 8 | Versioning | URL vs header versioning, additive changes, deprecation headers, sunset dates | Write the plan for a v2 of shipments with no broken clients (API-09) |
| 9 | API keys and bearer tokens | Where keys go (headers, never URLs), hashing stored keys, constant-time compare | BE-504 |
| 10 | OAuth 2.0 and OpenID Connect | Roles, authorization code + PKCE, client credentials, device flow, scopes; how `gh auth login` works | Diagram the flow `gh` uses; explain it in 2 minutes |
| 11 | JWTs | Header.payload.signature, HS256 vs RS256, expiry, why you can't revoke them easily | Decode a JWT by hand (base64), list 3 pitfalls |
| 12 | Rate limits | Token bucket, `429`, `Retry-After`, `RateLimit` headers, per-key quotas | SHIP-301; read `gh api rate_limit` |
| 13 | HTTP caching | `Cache-Control`, `ETag`/`If-None-Match`, `304`, CDN vs browser caching | BE-512 |
| 14 | OpenAPI | Spec-first design, generating docs and clients, contract tests | BE-507 |
| 15 | Consuming APIs in Go | `http.Client` timeouts, context, retries with backoff and jitter, decoding, pagination via `Link` headers | Write a Go tool that lists all your GitHub repos through the REST API (follow `Link` pages) |
| 16 | Consuming APIs in Swift | `URLSession` async/await, `Codable`, error mapping, testing with a fake | Read `HTTPShipmentsAPI.swift`; FE-310 later |
| 17 | GraphQL basics | Schema, queries, mutations, variables, over- and under-fetching | `gh api graphql -f query='{ viewer { login repositories(first:5){ nodes { name } } } }'` |
| 18 | Building GraphQL in Go | Resolvers, N+1 queries and dataloaders, query complexity limits | Add a `/graphql` endpoint for shipments (gqlgen or graphql-go) |
| 19 | gRPC and Protocol Buffers | `.proto` contracts, HTTP/2, streaming, when gRPC beats REST (internal services) | BE-511 |
| 20 | WebSockets | Full-duplex connections, ping/pong, reconnecting, scaling with pub/sub | Push status changes to a browser; Swift client with `URLSessionWebSocketTask` |
| 21 | SSE and long polling | One-way streams over plain HTTP; when to pick SSE vs WebSockets vs polling | Stream shipment events at GET /shipments/events with SSE |
| 22 | Webhooks | Delivery, retries, signatures, replay protection, idempotent receivers | SHIP-402, BE-508 |
| 23 | Async and bulk APIs | `202 Accepted` + status resource, batch endpoints, multipart vs presigned uploads | BE-509; design an async export endpoint |
| 24 | API design review | Consistency, naming, error model, pagination, auth, versioning, docs | `go run ./ai design -track api`, then review the Stripe or GitHub API docs and list 5 things they do well |

**API types cheat sheet**

| Style | Shape | Best for | Watch out for |
|---|---|---|---|
| REST over HTTP/JSON | Resources + methods | Public and most internal APIs | Chatty clients, versioning |
| GraphQL | One endpoint, client-chosen fields | Many clients with different data needs (mobile) | N+1 queries, caching, query cost |
| gRPC | Typed RPC over HTTP/2 + protobuf | Service-to-service, streaming, low latency | Browser support, debugging |
| WebSockets | Bidirectional stream | Chat, collaboration, live dashboards | Stateful connections at scale |
| SSE | Server → client stream over HTTP | Live feeds, notifications, progress | One direction only |
| Webhooks | Server calls you on events | Integrations between companies | Delivery guarantees, security |
| Long polling | Request held until data arrives | Fallback when streams aren't possible | Server resources |
| SOAP / XML-RPC | Envelopes and contracts | Older enterprise systems (you'll meet them in sales engineering) | Verbosity |
