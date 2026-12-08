from . import q, role

role("backend")

# ---------------------------------------------------------------- HTTP and networking
q("BE-NET-01", "networking", "What happens, step by step, when a client calls GET https://api.example.com/orders/42?",
  "End-to-end understanding of a request. A favourite opener at infrastructure companies.", "explain",
  "DNS lookup (cache, resolver) to an IP|TCP handshake then TLS handshake (certificate check, key exchange)|HTTP request with method, path and headers|load balancer or CDN routes to an app server|handler, auth, database or cache lookup|response with status code, headers (caching) and body",
  "skips TLS or DNS entirely", "Where would you add a cache?|What changes with HTTP/2 or HTTP/3?")
q("BE-NET-02", "networking", "Explain TCP versus UDP. When would you choose UDP?",
  "Transport fundamentals.", "explain",
  "TCP: connection, ordered, reliable, congestion control|UDP: connectionless, no retransmission, lower overhead|UDP for real-time media, DNS, games, QUIC|the application handles loss or ordering when it matters",
  "", "How does QUIC build reliability on UDP?", 1)
q("BE-NET-03", "networking", "How does TLS work, at a level you'd explain to a teammate?",
  "Security and networking depth.", "explain",
  "handshake: client hello, server certificate, key exchange (ECDHE)|certificate chain verified against trusted root authorities|symmetric session keys encrypt the data afterwards|forward secrecy, and TLS 1.3 needs one round trip",
  "says TLS encrypts with the public key for all traffic", "What is certificate pinning?", 2)
q("BE-NET-04", "networking", "What does a load balancer do, and what's the difference between layer 4 and layer 7?",
  "Infrastructure basics.", "explain",
  "spreads traffic across healthy servers, with health checks|L4 routes by IP and port, fast, no view of content|L7 routes by HTTP path, headers or cookies; can terminate TLS|algorithms: round robin, least connections, consistent hashing",
  "", "How do you handle sticky sessions?", 2)
q("BE-NET-05", "networking", "How does DNS work, and why do DNS changes take time to spread?",
  "Fundamentals relevant to edge and CDN companies.", "explain",
  "resolver queries root, then TLD, then authoritative servers|records: A, AAAA, CNAME, MX, TXT|caching at every level controlled by TTL|changes wait for TTLs to expire",
  "", "How does a CDN use DNS?", 1)
q("BE-NET-06", "networking", "What is a CDN and how does it make a site faster and safer?",
  "Edge computing basics.", "explain",
  "servers close to users cache content|cuts latency and offloads the origin|cache keys, TTLs and purging|absorbs DDoS traffic and adds a web application firewall",
  "", "What can't you cache?", 1)

# ---------------------------------------------------------------- API design
q("BE-API-01", "apis", "Design the REST API for an orders service. Show endpoints, status codes and errors.",
  "API design craft.", "framework",
  "resource-oriented URLs (POST /orders, GET /orders/{id}, GET /orders?status=)|correct methods and status codes (201 with Location, 400, 404, 409, 422)|consistent error body with a code and message|pagination for lists (cursor-based) and filtering|idempotency key on POST, versioning, auth",
  "verbs in URLs everywhere|200 for errors", "How do clients retry safely?")
q("BE-API-02", "apis", "What is idempotency and how do you make a payment endpoint idempotent?",
  "Correctness under retries.", "explain",
  "same request applied many times has the same effect as once|GET, PUT, DELETE are idempotent by definition; POST isn't|client sends an Idempotency-Key; server stores key and result, returns the stored result on repeat|store the key atomically with the operation, and expire it",
  "", "What if two requests with the same key arrive at once?", 2)
q("BE-API-03", "apis", "REST, GraphQL or gRPC: how do you choose?",
  "Trade-off judgment.", "explain",
  "REST: simple, cacheable, universal; good for public APIs|GraphQL: clients choose fields, one round trip for complex screens; harder caching and rate limiting|gRPC: binary protobuf, streaming, strongly typed; great service to service|decision tied to clients, performance and team",
  "one is always best", "", 2)
q("BE-API-04", "apis", "How would you paginate a list of millions of records?",
  "Practical API performance.", "explain",
  "offset pagination is simple but slow and unstable as data changes|cursor or keyset pagination: WHERE id > last_id ORDER BY id LIMIT n|return an opaque next cursor|index supports the sort order",
  "", "How do you support sorting by date?", 2)
q("BE-API-05", "apis", "How do you version an API without breaking existing clients?",
  "API evolution.", "explain",
  "additive changes are safe; removing or renaming breaks clients|version in the URL or a header|deprecation period with warnings and usage tracking|contract tests",
  "", "", 2)
q("BE-API-06", "apis", "How would you implement rate limiting for an API?",
  "Common design and coding question.", "explain",
  "algorithms: token bucket, sliding window, fixed window|key by API key, user or IP|shared counter store (Redis) for many servers, atomic increments|return 429 with Retry-After and rate-limit headers",
  "", "How do you rate limit across regions?", 2)
q("BE-API-07", "apis", "Explain authentication versus authorisation, and how sessions, JWTs and OAuth fit.",
  "Auth fundamentals.", "explain",
  "authentication: who you are; authorisation: what you may do|sessions: server-side state, cookie holds an ID; easy to revoke|JWT: signed token, stateless, hard to revoke, keep short-lived|OAuth 2.0: delegated access with scopes; OIDC adds identity",
  "stores passwords or secrets in a JWT", "How do you revoke a JWT?", 1)

# ---------------------------------------------------------------- databases
q("BE-DB-01", "databases", "How does a database index work, and when can it hurt you?",
  "The most common database question.", "explain",
  "usually a B-tree: sorted structure giving O(log n) lookups and range scans|composite index column order matters (leftmost prefix)|costs: slower writes, more storage|low-selectivity columns rarely help; check with EXPLAIN",
  "", "What's a covering index?", 1)
q("BE-DB-02", "databases", "Explain transactions, ACID and isolation levels.",
  "Correctness under concurrency.", "explain",
  "ACID: atomic, consistent, isolated, durable|levels: read uncommitted, read committed, repeatable read, serializable|anomalies: dirty read, non-repeatable read, phantom, lost update|Postgres default is read committed; use SELECT ... FOR UPDATE or serializable when needed",
  "", "How would you prevent double-booking a seat?", 2)
q("BE-DB-03", "databases", "SQL or NoSQL for a new service: how do you decide?",
  "Data modelling judgment.", "explain",
  "start from access patterns and consistency needs|relational: joins, transactions, flexible queries|key-value or document: simple access at huge scale, flexible schema|default to Postgres unless there's a specific reason",
  "picks NoSQL because it 'scales'", "", 2)
q("BE-DB-04", "databases", "What is the N+1 query problem and how do you fix it?",
  "Common performance bug.", "explain",
  "one query for a list then one query per item|fix with a join, an IN query or batch loading|find it with query logs or tracing",
  "", "", 1)
q("BE-DB-05", "databases", "How do you scale a database that's becoming the bottleneck?",
  "Scaling path.", "framework",
  "measure first: slow queries, indexes, connection pool|caching and read replicas for reads|vertical scaling|partitioning or sharding by a key, with its costs (cross-shard queries, rebalancing)",
  "jumps straight to sharding", "How do you pick a shard key?", 3)
q("BE-DB-06", "databases", "How do you run a database migration on a big table without downtime?",
  "Operational maturity.", "framework",
  "expand and contract: add new column, dual-write, backfill in batches, switch reads, remove old|avoid long locks|backwards-compatible with old code during deploy|rollback plan",
  "", "", 2)

# ---------------------------------------------------------------- caching and messaging
q("BE-CACHE-01", "caching", "Explain cache-aside, write-through and write-back caching, and how you handle invalidation.",
  "Caching strategies.", "explain",
  "cache-aside: app reads cache, on miss reads DB and fills cache|write-through: write cache and DB together|write-back: write cache, flush later; risk of loss|invalidation: TTLs, delete on write, versioned keys|stampede protection",
  "", "What's a cache stampede and how do you prevent it?", 2)
q("BE-MQ-01", "messaging", "When would you put a message queue between two services?",
  "Async design.", "explain",
  "decouple producer and consumer, absorb spikes, retry failed work|delivery is usually at-least-once, so consumers must be idempotent|dead-letter queue for poison messages|Kafka (log, replay, ordering per partition) versus SQS or RabbitMQ (work queue)",
  "", "How do you keep ordering?", 2)
q("BE-MQ-02", "messaging", "What's the outbox pattern and what problem does it solve?",
  "Reliable events with a database.", "explain",
  "problem: writing to the DB and publishing an event can't be atomic|write the event to an outbox table in the same transaction|a relay publishes outbox rows and marks them sent|consumers dedupe because delivery is at-least-once",
  "", "", 3)

# ---------------------------------------------------------------- Go
q("BE-GO-01", "go", "Explain goroutines and channels. How are they different from threads?",
  "Go concurrency basics.", "explain",
  "goroutines are lightweight, scheduled by the Go runtime onto OS threads (M:N)|start small stacks that grow|channels pass values and synchronise; unbuffered blocks until both sides are ready|share memory by communicating, but use a mutex when it's simpler",
  "", "When do you use a mutex instead of a channel?", 1)
q("BE-GO-02", "go", "What does context.Context do, and how should you use it?",
  "Idiomatic Go services.", "explain",
  "carries cancellation, deadlines and request-scoped values across API boundaries|pass it as the first argument, don't store it in structs|check ctx.Done() in long work; downstream calls take ctx|values only for request-scoped data, not optional parameters",
  "", "", 2)
q("BE-GO-03", "go", "How do you find and prevent data races in Go?",
  "Concurrency correctness.", "explain",
  "a race: two goroutines access the same memory, at least one writes, no synchronisation|go test -race detects them at run time|fix with mutexes, channels or atomics, or by not sharing|maps aren't safe for concurrent writes",
  "", "", 2)
q("BE-GO-04", "go", "Explain how slices work internally, and a bug that comes from it.",
  "Go internals.", "explain",
  "a slice is a pointer, length and capacity over an array|append may reuse the array or allocate a new one|bug: two slices sharing a backing array overwrite each other|fix with copy or a full slice expression",
  "", "", 2)
q("BE-GO-05", "go", "How do interfaces work in Go, and what makes Go interfaces different?",
  "Go design.", "explain",
  "implemented implicitly: any type with the methods satisfies it|accept interfaces, return structs|small interfaces (io.Reader)|nil interface versus interface holding a nil pointer gotcha",
  "", "", 1)
q("BE-GO-06", "go", "How do you handle errors in Go?",
  "Idiomatic error handling.", "explain",
  "errors are values returned and checked|wrap with context: fmt.Errorf with %w|errors.Is and errors.As to inspect|panic only for programmer bugs",
  "", "", 1)
q("BE-GO-07", "go", "How would you shut down an HTTP server gracefully in Go?",
  "Production readiness.", "explain",
  "listen for SIGTERM with signal.NotifyContext|server.Shutdown(ctx) stops new connections and waits for in-flight requests|a timeout on that wait|close other resources (DB pools, workers) afterwards",
  "", "", 2)

# ---------------------------------------------------------------- distributed systems and reliability
q("BE-DIST-01", "distributed", "Explain the CAP theorem in practical terms.",
  "Distributed systems vocabulary used correctly.", "explain",
  "during a network partition you choose consistency or availability|without a partition, the trade-off is latency versus consistency (PACELC)|examples: banking balance favours consistency; social feed favours availability|real systems tune per operation",
  "says you pick any two of three", "", 2)
q("BE-DIST-02", "distributed", "How do you make calls to an unreliable downstream service safe?",
  "Resilience patterns.", "framework",
  "timeouts on every call|retries with exponential backoff and jitter, only for idempotent calls|circuit breaker to stop hammering a failing service|fallbacks or degraded mode, and bulkheads",
  "retries without backoff", "", 2)
q("BE-DIST-03", "distributed", "What does 'exactly-once delivery' really mean in a distributed system?",
  "Depth and precision.", "explain",
  "true exactly-once delivery isn't possible over an unreliable network|systems give at-least-once delivery plus idempotent processing = effectively once|dedupe with message IDs and transactional writes",
  "", "", 3)
q("BE-REL-01", "reliability", "Your service's latency doubled after a deploy. Walk me through how you investigate.",
  "Debugging production.", "framework",
  "check dashboards: which endpoints, percentiles, error rates, since when|correlate with the deploy and roll back if impact is serious|traces to find the slow span; DB slow query log; resource saturation|form and test hypotheses, then fix and add a guard (test, alert)",
  "guesses without data|doesn't consider rollback", "", 2)
q("BE-REL-02", "reliability", "What do you monitor for a web service, and what do you alert on?",
  "Observability.", "framework",
  "golden signals: latency, traffic, errors, saturation|logs, metrics and traces, with request IDs|alert on user-facing symptoms and SLO burn, not every cause|dashboards per service",
  "alerts on everything", "What's an SLO?", 2)
q("BE-REL-03", "reliability", "Tell me about an incident you handled. What happened, and what changed afterwards?",
  "On-call maturity.", "story",
  "timeline: detection, mitigation, resolution|your actions and communication during it|root cause|blameless follow-ups that prevent recurrence",
  "", "", 2)

# ---------------------------------------------------------------- security
q("BE-SEC-01", "security", "How do you prevent SQL injection and other injection attacks?",
  "Security basics.", "explain",
  "parameterised queries, never string-building SQL|validate and encode input by context|least-privilege database users|same idea for command and template injection",
  "", "", 1)
q("BE-SEC-02", "security", "How should you store user passwords?",
  "Security basics.", "explain",
  "never plain text or a fast hash|slow salted hashes: bcrypt, scrypt or Argon2|unique salt per password; tune the work factor|rate limit logins and support MFA",
  "MD5 or SHA-256 alone", "", 1)
q("BE-SEC-03", "security", "How do you manage secrets like API keys in a service?",
  "Operational security.", "explain",
  "never in code or git|environment or a secrets manager (Vault, cloud KMS)|rotation and least privilege|scan repositories for leaked keys",
  "", "", 1)

# ---------------------------------------------------------------- practice and process
q("BE-PRAC-01", "practice", "How do you test a back end service?",
  "Engineering discipline.", "framework",
  "unit tests for logic (table-driven in Go)|integration tests against a real database (containers)|contract or API tests|testing concurrency with -race|what you don't test and why",
  "", "", 1)
q("BE-PRAC-02", "practice", "What do you look for when reviewing someone's pull request?",
  "Code review maturity.", "framework",
  "correctness and edge cases first|tests that cover the change|readability, naming, simplicity|security, performance and concurrency risks|kind, specific comments",
  "nitpicks style only", "", 1)
q("BE-PRAC-03", "practice", "Walk me through how code gets from your laptop to production in a good setup.",
  "CI/CD understanding.", "framework",
  "branch and pull request with review|CI runs build, tests, lint and security scans|artifact or container built once and promoted|staged rollout (canary) with monitoring|fast rollback",
  "", "", 1)
q("BE-PRAC-04", "practice", "What is Docker, and why do teams use containers? Where does Kubernetes come in?",
  "Infrastructure basics.", "explain",
  "a container packages the app with its dependencies, sharing the host kernel|same image runs everywhere; faster than VMs|Kubernetes schedules containers across machines: scaling, restarts, rollouts, service discovery|you may not need Kubernetes for small systems",
  "", "", 1)
