# System design ladder

Every system design problem you're likely to meet in 2026–2027 interviews: back end, front end (iOS) and low-level (object-oriented) design, from fundamentals to staff level. The 250-day plan schedules them; the coach unlocks them as you solve problems.

**How to do one:** write it in `system-design/designs/<ID>.md` from `TEMPLATE.md` in 45 minutes, then get interviewed on it: `go run ./ai design -s <ID>` (strict, pass/fail). Then read a reference breakdown (Hello Interview, System Design Primer) and add a "What I missed" section.

**Interview structure to rehearse every time:** requirements (functional, then non-functional with numbers) → core entities → API → high-level design → deep dives → trade-offs.

**Mid-level vs senior vs staff:** mid-level gives a working design using standard parts. Senior drives the conversation, quantifies, and picks the deep dives that matter, with failure modes. Staff frames the problem first (what are we optimising for, what won't we do), and talks about evolution, migration, cost, operability and the people affected.

## Foundations

| ID | Level | Problem | Must cover | Red flags |
|---|---|---|---|---|
| SD-00 | L0 | **Foundations: networking, APIs, data, caching, numbers to know** — Explain in your own words: DNS, TCP vs UDP, HTTP request lifecycle, REST vs RPC, SQL vs NoSQL, indexes, replication vs sharding, caching layers, queues, CAP, latency numbers. | DNS resolution; TCP handshake and TLS; HTTP methods and status codes; idempotency; B-tree index; leader-follower replication; sharding keys; cache-aside; at-least-once delivery; CAP and PACELC | memorised definitions without examples |

## Low-level (object-oriented) design

| ID | Level | Problem | Must cover | Red flags |
|---|---|---|---|---|
| LLD-01 | L1 | **In-memory key-value store with TTL** — Design an in-memory key-value store with get/set/delete and per-key expiry, then add a memory limit with eviction. | API; lazy vs active expiry; eviction policy (LRU); thread safety | global lock with no discussion; scanning all keys to expire |
| LLD-02 | L1 | **Parking lot** — Design the classes for a multi-level parking lot with different spot sizes, tickets and payment. | entities and responsibilities; spot assignment strategy; ticket and payment flow; extensibility for new vehicle types | god class; type-checking with switch everywhere instead of polymorphism |
| LLD-03 | L1 | **Rate limiter (single process)** — Design a rate limiter library that services can embed: per-key limits, several algorithms. | token bucket vs sliding window log vs fixed window; interface; clock injection for tests; memory per key | fixed window without discussing boundary bursts |
| LLD-04 | L2 | **Elevator system** — Design the controller for a bank of elevators in a 30-floor building. | states and requests; scheduling algorithm (SCAN/LOOK); direction handling; emergency/maintenance states | no state machine; first-come-first-served only |
| LLD-05 | L2 | **Vending machine** — Design a vending machine: product selection, coins/cards, change, inventory. | state pattern (idle, has money, dispensing); change-making; inventory; error cases (out of stock, exact change) | boolean flags instead of explicit states |
| LLD-06 | L2 | **Splitwise (expense sharing)** — Design classes for splitting group expenses equally, by percentage or exact amounts, and settling debts. | expense types; balance ledger; simplify debts (min cash flow); money as integer cents | floating-point money |
| LLD-07 | L2 | **In-memory file system** — Design mkdir, ls, addContent, readContent for a hierarchical in-memory file system. | tree/trie of nodes; path parsing; files vs directories; listing order | string-keyed flat map with no hierarchy reasoning |
| LLD-08 | L3 | **Task scheduler (cron)** — Design a library that runs jobs at times or intervals, with retries. | job model; priority queue by next run time; worker pool; retries with backoff; missed runs | polling every job every second |
| LLD-09 | L3 | **Chess game** — Design classes for a two-player chess game with move validation and game end detection. | board, pieces, moves; polymorphic move generation; check/checkmate detection; undo | one giant if/else for all pieces |
| LLD-10 | L3 | **Movie ticket booking (classes)** — Design classes for theatres, shows, seats and bookings with seat holds. | entities; seat hold with expiry; booking state machine; payment integration point | no handling of concurrent seat selection |

## Back end system design

| ID | Level | Problem | Must cover | Red flags |
|---|---|---|---|---|
| SD-01 | L2 | **URL shortener (Bitly)** — Design a service that shortens URLs and redirects users, with click analytics. | short code generation (counter + base62 vs hash); redirect path with cache; database choice; custom aliases; expiry; 301 vs 302 | random codes with no collision plan; synchronous analytics writes on redirect |
| SD-02 | L2 | **Pastebin** — Design a service to store and share text snippets with expiry. | metadata vs content storage (object store); keys; expiry cleanup; CDN for reads | storing large blobs in the relational DB without discussion |
| SD-03 | L2 | **Game leaderboard** — Design a real-time leaderboard showing top 100 and any player's rank. | sorted set (Redis ZSET) vs DB; top-k query; rank of a user; sharding by score range or game | scanning the whole table to compute rank |
| SD-04 | L2 | **Unique ID generator** — Design a service that generates unique, roughly time-ordered 64-bit IDs across data centres. | snowflake layout (timestamp, machine, sequence); clock skew; no single point of failure | central DB auto-increment for all traffic |
| SD-05 | L3 | **Notification system** — Design a system that sends push, SMS and email notifications with user preferences. | API and fan-out; queues per channel; templates; preferences and quiet hours; retries and idempotency; rate limits per user | synchronous sending in the request path; no dedupe |
| SD-06 | L3 | **News feed** — Design the home feed for a social network. | fan-out on write vs read; celebrity hybrid; feed cache; ranking hook; cursor pagination | pure fan-out on write ignoring celebrities |
| SD-07 | L3 | **Chat (WhatsApp)** — Design one-to-one and group messaging with delivery receipts and offline delivery. | persistent connections (WebSocket) and connection registry; message ordering per conversation; storage; offline inbox; receipts; groups | polling every second; no ordering guarantees discussed |
| SD-08 | L3 | **Typeahead / search autocomplete** — Design suggestions as the user types. | trie or prefix index with top-k per node; data pipeline from query logs; caching; personalization hook | querying the main DB with LIKE per keystroke |
| SD-09 | L3 | **Proximity service (Yelp)** — Design search for nearby businesses with reviews. | geohash/quadtree/S2; read replicas; business updates; caching popular areas | scanning all businesses and computing distance |
| SD-10 | L3 | **Instagram** — Design photo upload, follow, and feed. | upload flow with presigned URLs to object storage; image processing pipeline; CDN; feed generation; metadata DB | uploading images through app servers synchronously |
| SD-11 | L3 | **Hotel booking** — Design search and booking for hotel rooms. | inventory model by date; reservation with hold; overbooking policy; payments; search vs booking consistency | eventual consistency for the booking itself |
| SD-12 | L3 | **Fitness tracking (Strava)** — Design activity upload, GPS tracks, leaderboards on segments. | ingest pipeline; storage of GPS points; segment matching; feeds; privacy zones | storing every GPS point as a relational row without discussion |
| SD-13 | L3 | **Price tracker and alerts** — Design a service that tracks product prices and alerts users when prices drop. | crawl scheduling by priority; change detection; alert fan-out; dedupe | crawling everything every minute |
| SD-14 | L4 | **Distributed rate limiter at the edge** — Design rate limiting for an API platform running in many regions. | algorithm choice; where it runs (edge vs gateway); shared state (Redis) vs local counters with sync; accuracy vs latency; failure mode (fail open vs closed) | one central Redis for all regions with no latency discussion |
| SD-15 | L4 | **Ticketmaster** — Design ticket sales for big events with seat selection. | seat inventory and holds with expiry; virtual waiting room; payment flow; idempotency | locking a whole table; no waiting room for spikes |
| SD-16 | L4 | **Ride sharing (Uber)** — Design rider-driver matching and trip tracking. | location ingestion; geo index of drivers; matching; trip state machine; ETA; surge hook | storing every location update in the main DB |
| SD-17 | L4 | **Dropbox / file sync** — Design file storage and sync across devices. | chunking and dedupe; metadata service; presigned uploads; sync protocol and change log; conflict handling | uploading whole files on each change |
| SD-18 | L4 | **YouTube** — Design video upload, processing and streaming. | upload; transcoding pipeline (DAG of jobs); adaptive bitrate (HLS/DASH); CDN; metadata; view counts | serving video from app servers |
| SD-19 | L4 | **Ad click aggregator** — Design a system that counts ad clicks per ad per minute for billing and dashboards. | event ingestion (Kafka); stream aggregation with windows; dedupe; storage for queries (OLAP); reconciliation batch job | counting in the request path with DB increments |
| SD-20 | L4 | **Top-K trending (heavy hitters)** — Design a service showing the top 100 trending items (songs, hashtags) over the last hour/day. | windowed counts; count-min sketch + heap vs exact; partitioned aggregation and merge | exact counts in one DB |
| SD-21 | L4 | **Distributed cache** — Design a distributed in-memory cache cluster (like Memcached/Redis Cluster). | consistent hashing; replication; eviction; client vs proxy routing; hot keys | modulo hashing with no rebalancing plan |
| SD-22 | L4 | **Distributed job scheduler** — Design a service that runs millions of scheduled and recurring jobs reliably. | job store; time-bucketed polling or priority queues; leases and heartbeats; at-least-once with idempotent jobs; retries | single cron box |
| SD-23 | L4 | **Online judge (LeetCode)** — Design code submission and judging. | sandboxed execution (containers/VMs); queue; results; leaderboard during contests; security | running user code on API servers |
| SD-24 | L4 | **Webhook delivery platform** — Design a service that delivers webhooks to customers reliably. | outbox/event source; per-customer queues; retries with backoff; signing (HMAC); ordering; dead letters | retry in-process forever |
| SD-25 | L4 | **Freight tracking platform** — Scale the shipments service in this repo to a real product. | data model; Postgres with indexes; event bus; webhook delivery; ETA service; idempotency; multi-tenant isolation | skipping idempotency or tenancy |
| SD-26 | L4 | **Live comments** — Design live comments on popular live streams. | pub/sub fan-out; connection servers; sampling at scale; moderation hook | one DB write and read per viewer per second |
| SD-27 | L4 | **Email service** — Design a service that lets apps send transactional email. | API; queue; templates; sending pools and IP reputation; bounces/complaints handling; tracking | ignoring bounces |
| SD-28 | L4 | **Food delivery** — Design ordering, restaurant dispatch and courier tracking. | order state machine; restaurant integration; courier assignment; ETAs; payments | single monolithic DB with no thought to hot paths |
| SD-29 | L5 | **Payment system** — Design a payment service that charges cards through PSPs and keeps a ledger. | idempotency keys; payment state machine; double-entry ledger; PSP integration; reconciliation | floating-point money; no idempotency |
| SD-30 | L5 | **Key-value store (Dynamo)** — Design a highly available distributed key-value store. | partitioning with consistent hashing; replication factor; quorum (N, R, W); vector clocks/LWW; hinted handoff; anti-entropy (Merkle trees) | single leader with no partitioning |
| SD-31 | L5 | **Message queue (Kafka)** — Design a durable, partitioned message log. | partitions; replication with leader/ISR; offsets and consumer groups; retention; ordering per partition | no ordering or durability discussion |
| SD-32 | L5 | **Metrics and monitoring** — Design a system that collects metrics from 100k servers and alerts. | push vs pull; time-series storage (compression, downsampling); query layer; alerting rules and dedupe | storing raw points forever in a relational DB |
| SD-33 | L5 | **Google Docs (collaborative editing)** — Design real-time collaborative document editing. | OT vs CRDT; document server per doc; WebSockets; persistence and snapshots; presence/cursors | last-write-wins on the whole document |
| SD-34 | L5 | **Stock exchange** — Design a matching engine and order entry for an exchange. | order book data structure; matching algorithm (price-time priority); sequencing; market data fan-out; risk checks | putting the matching engine behind a database |
| SD-35 | L5 | **CDN** — Design a content delivery network. | edge caches; request routing (DNS/anycast); cache hierarchy; invalidation; TLS at edge | every miss goes to origin with no shielding |
| SD-36 | L5 | **Web crawler** — Design a crawler for a search engine. | URL frontier with priorities and politeness; fetchers; dedupe (URL and content hashes); robots.txt; storage | single-threaded BFS |
| SD-37 | L6 | **Staff: review a flawed design** — Read system-design/review/flawed-notifications-design.md and run a design review as the senior reviewer: rank the risks, ask the author questions, propose the minimum changes to approve. | synchronous provider calls in request path; retries causing duplicates; in-memory dedupe; primary DB reads; SSRF risk on webhooks; no monitoring; big-bang rollout | nitpicking style while missing the dangerous issues |
| SD-38 | L6 | **Staff: zero-downtime migration RFC** — Plan moving the shipments service from in-memory storage to Postgres with no downtime and no lost events. | phases (dual write, backfill, verify, cut over, clean up); rollback at each phase; data verification; feature flags; metrics; communication plan | big-bang cutover with no rollback |
| SD-39 | L6 | **Staff: multi-region active-active** — Take a single-region service multi-region active-active. | data partitioning by home region; replication; conflict handling; routing; failover drills; cost | replicating everything synchronously everywhere |

## Front end (iOS) system design

| ID | Level | Problem | Must cover | Red flags |
|---|---|---|---|---|
| FSD-01 | L2 | **iOS networking layer** — Design the networking layer of an iOS app: API client, auth, retries, errors. | protocol-based API client; async/await; Codable; error model; auth token refresh without duplicate requests; testability with mocks | singletons everywhere; parsing in views |
| FSD-02 | L2 | **Search with autocomplete (client)** — Design a search screen with suggestions as you type. | debounce; cancel in-flight requests; caching; empty/loading/error states; accessibility | firing a request on every keystroke with no cancellation |
| FSD-03 | L3 | **Image feed with infinite scroll** — Design an Instagram-like feed screen. | pagination with cursors; image loading pipeline (memory + disk cache, downsampling); prefetching; list performance; state management | loading full-size images into memory |
| FSD-04 | L3 | **Photo upload with background transfer** — Design reliable photo uploads that continue when the app is in the background. | background URLSession; resumable/chunked upload; queue persistence; progress UI; retries | uploading in a foreground Task only |
| FSD-05 | L3 | **Feature flags and remote config SDK** — Design a client SDK for feature flags. | local cache and defaults; fetch on launch with timeout; evaluation rules; exposure logging; kill switch | blocking app launch on the network |
| FSD-06 | L3 | **Design system component library** — Design a shared SwiftUI component library for several apps. | tokens (colour, type, spacing); components API; accessibility built in; versioning via SPM; previews and snapshot tests | copy-pasted components per app |
| FSD-07 | L4 | **Offline-first app with sync** — Design an offline-first notes or tasks app that syncs across devices. | local store (SwiftData/SQLite); change tracking; sync protocol; conflict resolution; background sync | last write wins with no discussion |
| FSD-08 | L4 | **Chat client** — Design the iOS client for a chat app. | WebSocket connection management; local message store; outgoing queue with retries; ordering and dedupe by client IDs; push notifications | relying only on push notifications for delivery |
| FSD-09 | L4 | **Live ride tracking screen** — Design the screen that shows a driver approaching on a map. | streaming updates; map annotations animation; battery and network use; state machine of the trip | redrawing the whole map on every update |
| FSD-10 | L4 | **Analytics/logging SDK** — Design an analytics SDK used by many apps. | batching and persistence; flush policy; privacy and consent; sampling; thread safety | sending each event immediately on the main thread |
| FSD-11 | L4 | **Video player app** — Design a streaming video app (Netflix-style) client. | AVPlayer; adaptive bitrate; downloads with AVAssetDownloadTask; resume position sync; DRM hook | downloading MP4 files manually |
