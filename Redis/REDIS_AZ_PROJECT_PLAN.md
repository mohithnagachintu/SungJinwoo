# Redis A-Z Learning Project Plan

## Project Name

StateForge

## Project Purpose

StateForge is a single learning repository that contains **multiple small, focused projects**, each built to teach one concrete way of using Redis. The goal is not to build one toy cache. The goal is to build a set of coherent mini-systems that force you to touch every concept a Staff-level engineer needs to reason about and architect systems that rely on Redis — as a cache, a data structure server, a coordination primitive, a queue, and sometimes a primary store.

Every project is deliberately mapped to a chapter or pattern from **Alex Xu — _System Design Interview: An Insider's Guide_ (Volume 1 and Volume 2)**, so that when you sit in a design review or an interview, you can say "I have actually built the Redis part of this system," not just "I read about it."

By the end you should be able to:

- Explain Redis's single-threaded execution model, memory model, and persistence (RDB/AOF) from first principles.
- Pick the right Redis data structure (string, hash, list, set, sorted set, bitmap, HyperLogLog, stream, geo) for a given problem.
- Choose the right caching strategy (cache-aside, read-through, write-through, write-behind) and defend the invalidation and consistency tradeoffs.
- Design rate limiters, leaderboards, sessions, locks, queues, counters, and proximity search on Redis.
- Reason about atomicity with `MULTI/EXEC`, `WATCH`, and Lua scripting.
- Reason about availability and scale: replication, Sentinel, Redis Cluster, consistent hashing, hot keys, and eviction.
- Defend Redis architecture decisions in a design review with the same rigor as a database choice.

This repository is intentionally organized as **many use cases against one Redis deployment**, so you learn the server once and reuse it across every project.

## How To Use This Plan

- Each numbered **Project** is a self-contained use case with its own folder under `projects/`.
- Each Project has learning **Sections** with tasks (`Goal`, `Learn`, `Steps`, `Acceptance`).
- Each Project is tagged with its **Alex Xu reference** (Vol 1 or Vol 2, chapter) so you can read the chapter, then build the Redis piece.
- The "Granular OpenSpec-Style Task Breakdown" at the end gives task IDs with checkboxes.
- Recommended workflow: pick one task ID, switch to Ask mode, ask for guidance for only that task, implement it, check it off.
- Do the projects roughly in order. Later projects assume the mental models from earlier ones.

## Learning Philosophy (Staff Mindset)

For every project, force yourself to answer five questions:

1. **What is the source of truth?** Redis, the database, or both? What happens when Redis loses data?
2. **What is the consistency model I actually need?** Strong, read-your-writes, or eventual? What does Redis actually give me?
3. **What happens on failure?** Redis restart, failover, network partition, key eviction, memory pressure, a hot key.
4. **Is this operation atomic?** If two clients race, what breaks? Do I need `WATCH`, `MULTI/EXEC`, or Lua?
5. **What is the blast radius?** If this Redis instance dies or fills up, what part of the product goes down, and is that acceptable?

If you cannot answer these, you do not understand the design yet.

A recurring Staff-level theme: **Redis is fast because it is in-memory and single-threaded per shard. Almost every good Redis design decision, and every bad one, traces back to those two facts.**

## Scope

### In Scope

- One local Redis via Docker Compose (single node first, then replication, Sentinel, and Cluster).
- Clients in Python (`redis-py`, which speaks to Redis and Redis Cluster).
- All core data types: strings, hashes, lists, sets, sorted sets, bitmaps, HyperLogLog, streams, geospatial.
- Caching patterns and cache-consistency/invalidation tradeoffs.
- Rate limiting (token bucket, leaky bucket, fixed/sliding window) with Lua for atomicity.
- Leaderboards and ranking with sorted sets.
- Sessions and distributed session stores.
- Distributed locks (`SET NX PX`, Redlock) and the correctness debate.
- Pub/Sub, keyspace notifications, and fan-out.
- Redis Streams as a durable queue with consumer groups (and how it compares to Kafka).
- Geospatial / proximity search.
- Counting and cardinality at scale (INCR, HyperLogLog, bitmaps, Bloom filter via RedisBloom).
- Autocomplete / typeahead.
- Atomicity: `MULTI/EXEC`, `WATCH` (optimistic locking), Lua scripting; digital-wallet-style money movement.
- Persistence: RDB, AOF, and durability tradeoffs.
- High availability and scale: replication, Sentinel, Redis Cluster, consistent hashing, resharding.
- Eviction policies, memory management, and operational observability.
- Optional modules for a few projects: RediSearch, RedisBloom, RedisTimeSeries.

### Out Of Scope For Now

- Managed Redis (ElastiCache, MemoryStore, Redis Enterprise) billing and IAM.
- Kubernetes operator deployment (Redis Operator / Helm) beyond a conceptual note.
- Active-active geo-replication (CRDTs / Redis Enterprise) beyond a conceptual note.
- Deep C-level internals of the Redis source.
- Full production security hardening (TLS, ACLs at scale, VPC design) beyond a local demo and notes.

These can be added later once the fundamentals are solid.

## Recommended Tech Stack

- **Server**: Redis 7.x (Community). Use `redis/redis-stack` when a project needs modules (RediSearch, RedisBloom, RedisTimeSeries, RedisJSON).
- **Language**: Python 3.14 (align with the FastAPI project's `.python-version`), `uv` for env management.
- **Client**: `redis-py` (supports pipelines, pub/sub, streams, Lua, and Cluster).
- **Optional load/API layer**: reuse FastAPI (from the sibling FastAPI project) when a use case needs an HTTP boundary (rate limiter, sessions, leaderboard API).
- **Data generation / load**: `redis-benchmark`, `memtier_benchmark`, and small Python generators.
- **Inspection**: `redis-cli`, `MONITOR` (dev only), `redis-cli --stat`, `redis-cli --latency`, `redis-cli --bigkeys`, `redis-cli --hotkeys`.
- **UI**: RedisInsight (browser GUI) for keyspace/latency/slowlog inspection.
- **HA/scale**: `redis-sentinel` and `redis-cli --cluster` for Cluster creation.
- **Testing**: `pytest`, `testcontainers-python` for spinning ephemeral Redis in tests, `fakeredis` where a real server is unnecessary.

## Repository Layout

```text
Redis/
  REDIS_AZ_PROJECT_PLAN.md      <- this file
  README.md
  docker-compose.yml            <- single node + RedisInsight
  docker-compose.cluster.yml    <- 6-node cluster (3 primaries, 3 replicas)
  docker-compose.sentinel.yml   <- primary + replicas + sentinels
  .env.example
  .gitignore

  shared/
    config.py                   <- redis connection settings from env
    client.py                   <- client factory (standalone / sentinel / cluster)
    lua/                        <- reusable Lua scripts (rate limit, wallet, locks)
    utils/                      <- logging, timing, key builders, graceful shutdown

  projects/
    01_fundamentals_lab/
    02_caching_patterns/
    03_rate_limiter/
    04_session_store/
    05_leaderboard/
    06_distributed_locks/
    07_pubsub_fanout/
    08_streams_queue/
    09_geo_proximity/
    10_counting_cardinality/
    11_autocomplete/
    12_atomic_wallet/
    13_persistence_lab/
    14_ha_and_scaling/
    15_operations_and_eviction/

  tests/
    conftest.py
    integration/
```

Each project folder follows the same internal shape:

```text
projects/NN_name/
  README.md          <- what, why, Alex Xu reference, diagram, how to run
  main.py            <- entrypoint / demo driver
  redis_ops.py       <- the Redis logic this project teaches
  models.py          <- domain models / dataclasses
  lua/               <- project-specific Lua scripts where relevant
  run.md             <- step-by-step run instructions
  NOTES.md           <- your own learning notes (fill this in)
```

## Core Concepts You Must Internalize

Before writing project code, build the mental model. These recur in every project.

```text
Client ---> Redis (single-threaded command execution per shard) ---> in-memory data
                |                                   |
                |                                   +-- RDB snapshot (point-in-time)
                |                                   +-- AOF log (append every write)
                |
                +-- commands are atomic individually
                +-- MULTI/EXEC = queued commands, no interleaving
                +-- Lua script = one atomic unit, runs to completion
                +-- WATCH = optimistic lock (abort EXEC if key changed)
```

Concept checklist (you should be able to teach each of these):

- Single-threaded command execution: why one slow command (`KEYS *`, big `LRANGE`) blocks everyone.
- Data types and their Big-O: string, hash, list, set, sorted set (skiplist), bitmap, HyperLogLog, stream, geo.
- Expiration: TTL, passive vs active expiration, why "expired" is not the same as "evicted."
- Eviction policies: `noeviction`, `allkeys-lru`, `allkeys-lfu`, `volatile-*`, and when each is correct.
- Persistence: RDB (snapshot, fork, copy-on-write) vs AOF (`appendfsync always/everysec/no`) and hybrid.
- Atomicity tools: individual commands, `MULTI/EXEC`, `WATCH` (optimistic), Lua scripts.
- Pipelining vs transactions vs Lua (batching for latency vs atomicity for correctness).
- Pub/Sub (fire-and-forget, no persistence) vs Streams (durable log, consumer groups).
- Replication (async, replica lag), failover (Sentinel), and sharding (Cluster, 16384 hash slots).
- Consistency reality: Redis replication is asynchronous, so a failover can lose recent writes.
- Hot keys and big keys: why they wreck a single-threaded, sharded system, and how to detect/fix them.
- Cache pitfalls: stampede/thundering herd, penetration, avalanche, and their mitigations.

## Key Naming And Modeling Conventions

Use a consistent convention across all projects:

```text
<app>:<entity>:<id>                 e.g. shop:user:42
<app>:<entity>:<id>:<field>         e.g. shop:user:42:cart
<app>:<feature>:<window>            e.g. rl:api:user:42:1m   (rate limit bucket)
<app>:<feature>:leaderboard         e.g. game:global:leaderboard  (sorted set)
```

Rules:

- Namespace every key. A flat keyspace is a production incident waiting to happen.
- Use `:` as the separator (RedisInsight and tooling group on it).
- Keep keys short but readable; keys live in memory too.
- Always set a TTL on cache and ephemeral keys unless you have a deliberate reason not to.
- Prefer one data structure per logical concern; do not overload a key's meaning.
- For Cluster, use hash tags `{...}` when related keys must live on the same shard (e.g. `wallet:{user42}:balance`).

---

# The Projects

Each project below is a real use case tied to Alex Xu's books. Build them in order.

## Project 01: Redis Fundamentals Lab

**Use case:** Learn the server mechanics and every data type with the smallest possible programs.
**Alex Xu reference:** Vol 1 Ch 1 ("Scale from zero to millions of users" — where the cache tier is introduced) as background.

### Section 1.1: Server Up And First Commands

- Goal: Get a working local Redis and run your first commands.
- Learn: `redis-cli`, `SET/GET`, `TTL`, `EXPIRE`, the single-threaded model.
- Steps:
  - Bring up `docker-compose.yml` (Redis + RedisInsight).
  - `SET` a key with `EX`, watch it expire, inspect it in RedisInsight.
- Acceptance:
  - You can explain the difference between passive and active key expiration.
  - You can explain why a single blocking command hurts all clients.

### Section 1.2: The Data Types Tour

- Goal: Touch every core data type and its main commands.
- Learn: string, hash, list, set, sorted set, bitmap, HyperLogLog, stream, geo — and their Big-O.
- Steps:
  - For each type, run its main commands and record the time complexity from the docs.
  - Build a one-page cheat sheet in `NOTES.md`.
- Acceptance:
  - Given a problem ("rank users", "unique visitors", "recent activity feed"), you can name the right type instantly.

### Section 1.3: Pipelining vs Transactions vs Lua

- Goal: Feel the difference between batching for speed and grouping for atomicity.
- Learn: Pipelining (fewer round trips), `MULTI/EXEC`, `WATCH`, Lua (`EVAL`).
- Steps:
  - Send 10k `INCR`s one-by-one, then pipelined; measure latency.
  - Do a read-modify-write with a race, then fix it with `WATCH` and again with Lua.
- Acceptance:
  - You can state exactly which tool solves latency and which solves correctness, and why they are different problems.

### Section 1.4: Memory And Introspection

- Goal: See how Redis uses memory and how to inspect it.
- Learn: `MEMORY USAGE`, `OBJECT ENCODING`, `INFO memory`, `--bigkeys`.
- Steps:
  - Store the same data as a hash vs many strings; compare memory.
- Acceptance:
  - You can explain small-object encodings (ziplist/listpack) and why a hash can be cheaper than N keys.

## Project 02: Caching Patterns

**Use case:** Put Redis in front of a slow backing store and get the consistency right.
**Alex Xu reference:** Vol 1 Ch 1 (cache tier), Ch 8 (URL shortener — read-heavy caching), Ch 11 (news feed — caching the feed).

### Section 2.1: Cache-Aside (Lazy Loading)

- Goal: Implement the most common pattern: read cache, miss -> load DB -> populate cache.
- Learn: Cache-aside, TTL, cache hit ratio as the core SLI.
- Steps:
  - Back it with a simple SQLite/Postgres table; measure hit ratio and latency.
- Acceptance:
  - You can explain who owns invalidation in cache-aside and where stale reads come from.

### Section 2.2: Read-Through, Write-Through, Write-Behind

- Goal: Implement and contrast the write strategies.
- Learn: Write-through (consistency, higher write latency) vs write-behind (speed, risk of loss).
- Acceptance:
  - You can state the durability risk of write-behind and when it is acceptable.

### Section 2.3: Invalidation And The Three Cache Failures

- Goal: Reproduce and mitigate the classic cache disasters.
- Learn: Cache **stampede/thundering herd**, cache **penetration**, cache **avalanche**.
- Steps:
  - Cause a stampede by expiring a hot key under load; fix with a mutex/lock or "early recompute."
  - Cause penetration with missing keys; fix with negative caching / Bloom filter (see Project 10).
  - Cause avalanche with synchronized TTLs; fix with TTL jitter.
- Acceptance:
  - You can name each failure, reproduce it, and describe its mitigation.

### Section 2.4: Consistency Tradeoffs

- Goal: Reason about cache vs DB consistency.
- Learn: Why "invalidate then write" vs "write then invalidate" ordering matters.
- Acceptance:
  - You can walk through a race that leaves the cache permanently stale and how to avoid it.

## Project 03: Rate Limiter

**Use case:** Protect an API from abuse and overload.
**Alex Xu reference:** Vol 1 Ch 4 ("Design a rate limiter") — implements the exact algorithms the chapter describes on Redis.

### Section 3.1: Fixed Window Counter

- Goal: Count requests per window with `INCR` + `EXPIRE`.
- Learn: Fixed window, and its burst-at-the-boundary flaw.
- Acceptance:
  - You can demonstrate the boundary burst that lets 2x the limit through.

### Section 3.2: Sliding Window Log And Sliding Window Counter

- Goal: Implement both sliding-window variants.
- Learn: Sorted-set log (accurate, more memory) vs counter (approximate, cheap).
- Steps:
  - Sliding log with `ZADD`/`ZREMRANGEBYSCORE`; counter with weighted previous window.
- Acceptance:
  - You can compare accuracy vs memory for the two approaches.

### Section 3.3: Token Bucket And Leaky Bucket (Atomic With Lua)

- Goal: Implement token bucket and leaky bucket atomically.
- Learn: Why the check-and-decrement must be atomic; Lua as the fix.
- Steps:
  - Write a Lua script that refills tokens by elapsed time and decrements in one atomic step.
- Acceptance:
  - You can explain the race that a non-atomic implementation has and prove the Lua version removes it.

### Section 3.4: Distributed Rate Limiting Concerns

- Goal: Reason about rate limiting across many app servers.
- Learn: Centralized Redis counter, race conditions, and clock/latency issues.
- Acceptance:
  - You can explain why Redis is a natural fit for distributed rate limiting and where it becomes a bottleneck (hot key).

## Project 04: Session Store

**Use case:** Store web/app sessions in Redis for stateless, horizontally scaled app servers.
**Alex Xu reference:** Vol 1 Ch 1 ("Stateless web tier" — move session state out of the app server into a shared store).

### Section 4.1: Basic Session Store

- Goal: Store session data as a hash with a sliding TTL.
- Learn: Why moving session state to Redis makes the web tier stateless and horizontally scalable.
- Acceptance:
  - You can explain how any app server can now serve any user's request.

### Section 4.2: Sliding Expiration And Logout

- Goal: Refresh TTL on activity; support explicit logout and "log out everywhere."
- Learn: `EXPIRE` on access, indexing a user's sessions with a set.
- Acceptance:
  - You can invalidate one session and all sessions for a user.

### Section 4.3: Failure Semantics

- Goal: Decide what happens when the session store is unavailable.
- Learn: Blast radius — if Redis is down, is everyone logged out?
- Acceptance:
  - You can articulate the availability requirement for a session store and the mitigation (replication/HA, see Project 14).

## Project 05: Leaderboard / Ranking

**Use case:** A real-time gaming leaderboard with millions of players.
**Alex Xu reference:** Vol 2 Ch 10 ("Real-time gaming leaderboard") — the canonical sorted-set use case.

### Section 5.1: Sorted Set Leaderboard

- Goal: Maintain scores and ranks with a sorted set.
- Learn: `ZADD`, `ZINCRBY`, `ZREVRANK`, `ZREVRANGE WITHSCORES`, O(log N) updates.
- Acceptance:
  - You can return top-N and a given player's rank efficiently.

### Section 5.2: Relative Ranking ("Players Around Me")

- Goal: Show the N players above and below a user.
- Learn: `ZREVRANK` + `ZREVRANGE` windowing.
- Acceptance:
  - You can render a "you are here" slice of the leaderboard.

### Section 5.3: Time-Bounded Leaderboards And Scale

- Goal: Support daily/weekly/monthly boards and huge player counts.
- Learn: Per-period keys with TTL; sharding a giant leaderboard; the tie-breaking problem.
- Acceptance:
  - You can design a leaderboard that resets weekly and discuss how Alex Xu's chapter shards it and why direct Redis scaling has limits.

## Project 06: Distributed Locks

**Use case:** Prevent two workers from doing the same non-idempotent job at once.
**Alex Xu reference:** Vol 2 Ch 7 (Hotel reservation — avoiding double booking) and general distributed-coordination discussion.

### Section 6.1: The Naive Lock And Its Bugs

- Goal: Implement `SET key val NX PX ttl` and find its failure modes.
- Learn: Why `SETNX` without TTL deadlocks; why deleting a lock you no longer own is a bug.
- Steps:
  - Use a unique token per holder; release with a Lua compare-and-delete.
- Acceptance:
  - You can explain the "released someone else's lock" race and fix it with a fencing token or Lua CAS.

### Section 6.2: Lease Expiry And Fencing Tokens

- Goal: Handle the case where a lock holder pauses (GC/STW) past its TTL.
- Learn: Fencing tokens, why TTL-based locks are not perfectly safe.
- Acceptance:
  - You can explain the Kleppmann critique of Redis locks and when it matters.

### Section 6.3: Redlock And The Debate

- Goal: Understand the multi-node Redlock algorithm and the controversy around it.
- Learn: Redlock steps, the assumptions it makes, and Martin Kleppmann vs Salvatore Sanfilippo positions.
- Acceptance:
  - You can argue both sides and state when a single-node lock is "good enough" vs when you need a real consensus system (ZooKeeper/etcd).

## Project 07: Pub/Sub And Fan-Out

**Use case:** Real-time notifications and presence.
**Alex Xu reference:** Vol 1 Ch 10 (Notification system), Ch 12 (Chat system — online presence/last seen), Ch 11 (News feed fan-out).

### Section 7.1: Pub/Sub Basics

- Goal: Publish messages and fan out to subscribers.
- Learn: `PUBLISH`/`SUBSCRIBE`, pattern subscriptions, and the fire-and-forget (no persistence) model.
- Acceptance:
  - You can explain why a subscriber that is offline misses messages, and why that disqualifies pub/sub for durable work.

### Section 7.2: Presence And Keyspace Notifications

- Goal: Track who is online and expire presence automatically.
- Learn: Presence keys with TTL, keyspace notifications on expiry.
- Acceptance:
  - You can build a "last seen / online now" feature and explain its accuracy limits.

### Section 7.3: Fan-Out On Write For A Feed

- Goal: Push a new post into followers' cached timelines.
- Learn: Fan-out-on-write vs fan-out-on-read, the celebrity/hot-user problem.
- Acceptance:
  - You can explain why Alex Xu's news feed uses a hybrid fan-out and where Redis fits.

## Project 08: Redis Streams As A Queue

**Use case:** A durable work/event queue with consumer groups — and an explicit comparison to Kafka.
**Alex Xu reference:** Vol 2 Ch 4 ("Distributed message queue") — contrast Redis Streams with a Kafka-style log.

### Section 8.1: Streams Basics

- Goal: Append and read an ordered, durable log.
- Learn: `XADD`, `XRANGE`, `XREAD`, entry IDs, why this differs from pub/sub and lists.
- Acceptance:
  - You can explain how Streams persist messages that pub/sub would drop.

### Section 8.2: Consumer Groups, Ack, And Pending

- Goal: Distribute work across a consumer group with at-least-once delivery.
- Learn: `XGROUP`, `XREADGROUP`, `XACK`, the Pending Entries List (PEL), `XCLAIM`/`XAUTOCLAIM`.
- Steps:
  - Kill a consumer mid-processing; reclaim its pending messages from another consumer.
- Acceptance:
  - You can describe how Streams achieve at-least-once and how to make consumers idempotent.

### Section 8.3: Streams vs Kafka (Decision)

- Goal: Decide when Redis Streams is enough and when you need Kafka.
- Learn: Retention/trimming (`MAXLEN`), throughput, replay, ecosystem, memory-bound vs disk-bound.
- Acceptance:
  - You can write a decision note: pick Redis Streams vs Kafka for three concrete scenarios and justify each. (Cross-reference the sibling `Kafka/` project.)

## Project 09: Geospatial / Proximity Service

**Use case:** "Find things near me" and "nearby friends."
**Alex Xu reference:** Vol 2 Ch 1 (Proximity service), Ch 2 (Nearby friends).

### Section 9.1: Geo Add And Radius Search

- Goal: Store locations and query by radius/box.
- Learn: `GEOADD`, `GEOSEARCH`, geohash under the hood (sorted set based).
- Acceptance:
  - You can find all businesses within N km and explain how geohash maps 2D to a 1D sortable value.

### Section 9.2: Proximity Service Design

- Goal: Map Alex Xu's proximity service onto Redis.
- Learn: Precision/recall of geohash cells, handling the boundary problem, index freshness.
- Acceptance:
  - You can explain the tradeoffs vs a quadtree/geohash-in-DB approach from the chapter.

### Section 9.3: Nearby Friends (Live Location)

- Goal: Continuously update user locations and query nearby friends.
- Learn: High write rate to geo keys, TTL on stale locations, combining geo + pub/sub for updates.
- Acceptance:
  - You can describe why live location is write-heavy and how Redis handles the churn.

## Project 10: Counting And Cardinality At Scale

**Use case:** Count events, unique visitors, and membership without storing every element.
**Alex Xu reference:** Vol 2 Ch 6 (Ad click event aggregation), Vol 1 Ch 9 (Web crawler — "have I seen this URL?").

### Section 10.1: Atomic Counters

- Goal: Count clicks/views atomically at high rate.
- Learn: `INCR`/`INCRBY`, `HINCRBY`, per-time-bucket counters.
- Acceptance:
  - You can build an ad-click counter bucketed per minute and explain hot-key risk.

### Section 10.2: Unique Counts With HyperLogLog

- Goal: Count unique visitors with tiny, fixed memory.
- Learn: `PFADD`/`PFCOUNT`/`PFMERGE`, ~0.81% error, why exact sets are too expensive.
- Acceptance:
  - You can explain the accuracy/memory tradeoff and when approximate counting is acceptable.

### Section 10.3: Bitmaps For Daily Active Users

- Goal: Track per-user boolean activity with bitmaps.
- Learn: `SETBIT`/`BITCOUNT`/`BITOP`, one bit per user per day.
- Acceptance:
  - You can compute DAU and 7-day retention with bit operations.

### Section 10.4: Existence With Bloom Filter

- Goal: Answer "have I probably seen this?" cheaply.
- Learn: RedisBloom `BF.ADD`/`BF.EXISTS`, false positives, no false negatives.
- Steps:
  - Use it as the "seen URL" set for a crawler and as negative-cache protection for Project 02.
- Acceptance:
  - You can explain why a Bloom filter fixes cache penetration and its false-positive tradeoff.

## Project 11: Autocomplete / Typeahead

**Use case:** Search suggestions as the user types.
**Alex Xu reference:** Vol 1 Ch 13 ("Design a search autocomplete system").

### Section 11.1: Prefix Suggestions With Sorted Sets

- Goal: Return top suggestions for a prefix.
- Learn: `ZADD` with lexicographic scoring, `ZRANGEBYLEX`, or a per-prefix sorted set by popularity.
- Acceptance:
  - You can return the top-k completions for a prefix and rank by frequency.

### Section 11.2: RediSearch Variant

- Goal: Do the same with the RediSearch module.
- Learn: `FT.CREATE`, `FT.SEARCH`, suggestion dictionaries (`FT.SUGADD`/`FT.SUGGET`).
- Acceptance:
  - You can compare hand-rolled sorted-set autocomplete vs RediSearch (effort vs features).

### Section 11.3: Data Freshness And Scale

- Goal: Keep suggestions fresh and bounded.
- Learn: Rebuilding suggestion indexes, trimming, the trie-vs-Redis tradeoff from the chapter.
- Acceptance:
  - You can explain how Alex Xu's trie approach differs from a Redis approach and when each wins.

## Project 12: Atomic Wallet (Money Movement)

**Use case:** A digital wallet where balances must never be wrong, even under concurrency.
**Alex Xu reference:** Vol 2 Ch 12 (Digital wallet), Ch 11 (Payment system).

### Section 12.1: The Race Condition

- Goal: Reproduce a lost-update bug with naive read-modify-write on a balance.
- Learn: Why "GET balance, subtract, SET balance" is unsafe under concurrency.
- Acceptance:
  - You can demonstrate a double-spend caused by interleaving.

### Section 12.2: Atomicity With WATCH And With Lua

- Goal: Make debit/credit atomic two different ways.
- Learn: Optimistic locking with `WATCH/MULTI/EXEC` vs a single Lua script (check-and-debit).
- Acceptance:
  - You can compare optimistic retry vs Lua serialization for correctness and throughput.

### Section 12.3: Durability And Source Of Truth

- Goal: Decide whether Redis can be the source of truth for money.
- Learn: AOF `appendfsync always`, the reconciliation pattern (Redis for speed, DB for truth), idempotent transfers.
- Acceptance:
  - You can argue whether/when Redis may hold money and how you would reconcile with a durable ledger (ties to Alex Xu's payment-system reconciliation).

## Project 13: Persistence Lab

**Use case:** Understand what survives a crash, and at what cost.
**Alex Xu reference:** Vol 1 Ch 6 ("Design a key-value store" — durability, persistence, replication concepts).

### Section 13.1: RDB Snapshots

- Goal: Configure and trigger RDB snapshots.
- Learn: `SAVE`/`BGSAVE`, fork + copy-on-write, snapshot windows and data-loss exposure.
- Acceptance:
  - You can compute how much data you can lose with a given snapshot interval.

### Section 13.2: AOF

- Goal: Enable AOF and compare fsync policies.
- Learn: `appendfsync always/everysec/no`, AOF rewrite/compaction.
- Acceptance:
  - You can state the durability vs throughput tradeoff of each fsync policy.

### Section 13.3: Restart And Recovery Drill

- Goal: Kill Redis with in-flight writes and observe recovery under RDB vs AOF vs hybrid.
- Learn: Load order, hybrid persistence, recovery time.
- Acceptance:
  - You can predict, before running, what data survives each configuration.

## Project 14: High Availability And Scaling

**Use case:** Survive a node failure and scale beyond one machine.
**Alex Xu reference:** Vol 1 Ch 5 (Consistent hashing), Ch 6 (Design a key-value store — replication, quorum, partitioning).

### Section 14.1: Replication And Read Scaling

- Goal: Add replicas and route reads to them.
- Learn: Async replication, replica lag, read-your-writes anomalies.
- Acceptance:
  - You can demonstrate a stale read from a lagging replica and explain when that is acceptable.

### Section 14.2: Automatic Failover With Sentinel

- Goal: Run Sentinel and trigger a failover.
- Learn: Sentinel quorum, primary election, client rediscovery, and **write loss on failover** (async replication).
- Steps:
  - Kill the primary; observe promotion and reconnection; write during the window and check for loss.
- Acceptance:
  - You can explain why a failover can silently lose recently-acked writes.

### Section 14.3: Sharding With Redis Cluster And Consistent Hashing

- Goal: Run a Cluster and understand slot-based sharding.
- Learn: 16384 hash slots, `MOVED`/`ASK` redirects, hash tags, resharding, and how this relates to Alex Xu's consistent hashing chapter.
- Steps:
  - Bring up `docker-compose.cluster.yml`; add a node and reshard live.
- Acceptance:
  - You can explain why cross-slot multi-key operations are restricted and how hash tags fix related keys.
  - You can compare Cluster's fixed-slot approach with classic consistent hashing (Vol 1 Ch 5) and state the tradeoffs.

## Project 15: Operations, Eviction, And Failure Drills

**Use case:** Run Redis like an operator, not just a developer.
**Alex Xu reference:** Vol 2 Ch 5 (Metrics monitoring and alerting) applied to Redis itself.

### Section 15.1: Eviction Policies Under Memory Pressure

- Goal: Fill Redis past `maxmemory` and watch eviction.
- Learn: `maxmemory`, `allkeys-lru` vs `allkeys-lfu` vs `volatile-*` vs `noeviction`.
- Acceptance:
  - You can pick the correct eviction policy for a pure cache vs a mixed cache+state instance.

### Section 15.2: Hot Keys And Big Keys

- Goal: Detect and mitigate hot/big keys.
- Learn: `--hotkeys`, `--bigkeys`, why a hot key defeats sharding, mitigation (client cache, key splitting, replicas).
- Acceptance:
  - You can diagnose a hot partition/key and propose concrete fixes.

### Section 15.3: Latency, Slowlog, And Blocking Commands

- Goal: Find what makes Redis slow.
- Learn: `SLOWLOG`, `--latency`, the danger of `KEYS`, big `LRANGE`, large Lua scripts.
- Acceptance:
  - You can name five commands that can block the server and their safe alternatives (e.g. `SCAN` over `KEYS`).

### Section 15.4: Monitoring And Alerting

- Goal: Define the Redis health signals worth alerting on.
- Learn: `INFO` metrics, hit ratio, evicted keys, memory fragmentation, replication lag, connected clients.
- Acceptance:
  - You can define an alerting strategy for a production Redis (ties to Alex Xu Vol 2 Ch 5).

---

## Security Checklist (Apply Throughout)

Even in a local learning setup, practice production hygiene:

- **Secrets**: No hardcoded credentials. Redis password/host/port come from environment variables. Commit only `.env.example` with placeholders. (This plan and the compose files follow this rule.)
- **AUTH & ACLs**: Enable `requirepass` locally and note how Redis 6+ ACLs restrict commands and key patterns per user (least privilege). Never expose Redis to the internet without AUTH + network controls.
- **Dangerous commands**: Note how to rename/disable `FLUSHALL`, `KEYS`, `CONFIG`, and `DEBUG` in production.
- **Transport**: Local dev uses plaintext; write a NOTES entry on enabling TLS for production.
- **Input validation**: Treat all values as untrusted; validate before use, and never build Lua/commands by string-concatenating user input.
- **PII**: Do not store secrets/PII in cache values or logs; note field-level handling and TTLs for sensitive data.
- **Blast radius**: For each project, write down what breaks if this Redis is compromised or flushed.
- **Injection**: Avoid `EVAL` with dynamically-built scripts from user input; ship fixed scripts and pass user data only as `KEYS`/`ARGV`.

## Definition Of Done

The Redis learning track is complete when:

- Single-node, Sentinel, and Cluster setups all run via their Docker Compose files.
- Projects 01-15 each run and have a filled-in `NOTES.md`.
- You can explain, without notes: the single-threaded model, all core data types and their Big-O, caching patterns and the three cache failures, all four rate-limiting algorithms, sorted-set leaderboards, distributed-lock correctness (and the Redlock debate), pub/sub vs Streams, geo/proximity, HyperLogLog/bitmaps/Bloom tradeoffs, atomicity via WATCH/Lua, RDB vs AOF, replication/Sentinel/Cluster, eviction policies, and hot-key mitigation.
- For each Alex Xu chapter referenced, you can point to the Redis component you built and defend the data-structure and consistency choices.
- You have written at least one "how I would harden and scale this for production" note (security + HA + operations).

## Suggested Implementation Order

1. Single node up (Docker Compose) + RedisInsight + `redis-cli`.
2. Shared config, client factory, logging helpers.
3. Project 01 Fundamentals Lab (do all four sections slowly).
4. Project 02 Caching Patterns.
5. Project 03 Rate Limiter.
6. Project 05 Leaderboard (fast confidence win with sorted sets).
7. Project 04 Session Store.
8. Project 06 Distributed Locks (needed to reason about correctness everywhere).
9. Project 12 Atomic Wallet (atomicity deep dive).
10. Project 10 Counting And Cardinality.
11. Project 07 Pub/Sub And Fan-Out.
12. Project 08 Streams As A Queue (compare to the sibling Kafka project).
13. Project 09 Geo / Proximity.
14. Project 11 Autocomplete.
15. Project 13 Persistence Lab.
16. Project 14 HA And Scaling.
17. Project 15 Operations And Eviction (revisit throughout).

---

## Granular OpenSpec-Style Task Breakdown

Use this as the execution checklist. Task format:

- `Goal`: what the task produces
- `Learn`: the concept it teaches
- `Verify`: how to know it is complete

### 0. Environment Setup

- [ ] `ENV-001`: Bring up single-node Redis + RedisInsight via Docker Compose.
  - Goal: A running local Redis with a GUI. Learn: Redis startup, RedisInsight. Verify: `redis-cli PING` returns `PONG` and RedisInsight shows the DB.
- [ ] `ENV-002`: Create `shared/config.py` reading host/port/password from env.
  - Goal: Central connection config. Learn: Twelve-factor config, no hardcoded secrets. Verify: Importing config returns values from `.env`.
- [ ] `ENV-003`: Create `shared/client.py` factory (standalone/sentinel/cluster).
  - Goal: One place to get a client. Learn: `redis-py` connection modes. Verify: A standalone client round-trips `SET`/`GET`.
- [ ] `ENV-004`: Add `shared/utils` logging, timing, and key-builder helpers.
  - Goal: Consistent keys and timings. Learn: Key namespacing discipline. Verify: Key builder produces `app:entity:id` format.
- [ ] `ENV-005`: Add `.env.example` and `.gitignore`.
  - Goal: Safe config sharing. Learn: Secret hygiene. Verify: Example has placeholders only.

### 1. Fundamentals Lab (Project 01)

- [ ] `FUND-001`: SET a key with TTL and watch it expire.
  - Goal: First command. Learn: Expiration. Verify: Key disappears after TTL.
- [ ] `FUND-002`: Build a one-page data-type + Big-O cheat sheet in NOTES.
  - Goal: Reference sheet. Learn: All data types. Verify: Every type has a command and complexity listed.
- [ ] `FUND-003`: Benchmark 10k INCR one-by-one vs pipelined.
  - Goal: Latency comparison. Learn: Pipelining. Verify: Pipelined is dramatically faster.
- [ ] `FUND-004`: Reproduce a read-modify-write race, fix with WATCH, then with Lua.
  - Goal: Atomicity. Learn: MULTI/WATCH/Lua. Verify: Final value is correct under concurrency.
- [ ] `FUND-005`: Compare memory of a hash vs N strings for the same data.
  - Goal: Memory intuition. Learn: Encodings. Verify: `MEMORY USAGE` / `OBJECT ENCODING` shows the difference.

### 2. Caching Patterns (Project 02)

- [ ] `CACHE-001`: Implement cache-aside over a backing store; measure hit ratio.
- [ ] `CACHE-002`: Implement write-through and write-behind; compare write latency and loss risk.
- [ ] `CACHE-003`: Reproduce a cache stampede and fix it (lock / early recompute).
- [ ] `CACHE-004`: Reproduce cache penetration; fix with negative caching (and Bloom later).
- [ ] `CACHE-005`: Reproduce cache avalanche; fix with TTL jitter.
- [ ] `CACHE-006`: Write a NOTES entry on invalidation ordering (write-then-invalidate races).

### 3. Rate Limiter (Project 03)

- [ ] `RL-001`: Fixed-window counter with INCR+EXPIRE; demonstrate boundary burst.
- [ ] `RL-002`: Sliding-window log with a sorted set.
- [ ] `RL-003`: Sliding-window counter (approximate).
- [ ] `RL-004`: Token bucket as an atomic Lua script.
- [ ] `RL-005`: Leaky bucket variant.
- [ ] `RL-006`: NOTES entry comparing accuracy/memory/atomicity of all four.

### 4. Session Store (Project 04)

- [ ] `SESS-001`: Store a session as a hash with TTL.
- [ ] `SESS-002`: Sliding expiration on access.
- [ ] `SESS-003`: Index sessions per user; support logout and log-out-everywhere.
- [ ] `SESS-004`: NOTES entry on availability/blast radius if Redis is down.

### 5. Leaderboard (Project 05)

- [ ] `LB-001`: Sorted-set leaderboard with ZADD/ZINCRBY.
- [ ] `LB-002`: Top-N and a player's rank with ZREVRANGE/ZREVRANK.
- [ ] `LB-003`: "Players around me" window.
- [ ] `LB-004`: Daily/weekly boards with per-period keys + TTL.
- [ ] `LB-005`: NOTES entry on sharding a huge leaderboard (Alex Xu Vol 2 Ch 10).

### 6. Distributed Locks (Project 06)

- [ ] `LOCK-001`: Implement `SET NX PX` lock with a unique token.
- [ ] `LOCK-002`: Safe release via Lua compare-and-delete.
- [ ] `LOCK-003`: Demonstrate the "released someone else's lock" bug and the fix.
- [ ] `LOCK-004`: Implement/analyze Redlock across multiple nodes.
- [ ] `LOCK-005`: NOTES entry on the Kleppmann vs antirez debate and fencing tokens.

### 7. Pub/Sub And Fan-Out (Project 07)

- [ ] `PS-001`: PUBLISH/SUBSCRIBE demo; show an offline subscriber misses messages.
- [ ] `PS-002`: Presence with TTL keys + keyspace notifications.
- [ ] `PS-003`: Fan-out-on-write into follower timelines.
- [ ] `PS-004`: NOTES entry on fan-out-on-write vs on-read and the celebrity problem.

### 8. Streams As A Queue (Project 08)

- [ ] `STR-001`: XADD/XRANGE/XREAD basics.
- [ ] `STR-002`: Consumer group with XREADGROUP/XACK.
- [ ] `STR-003`: Kill a consumer and reclaim pending with XAUTOCLAIM.
- [ ] `STR-004`: Trim with MAXLEN and reason about retention.
- [ ] `STR-005`: NOTES decision doc: Redis Streams vs Kafka for 3 scenarios.

### 9. Geo / Proximity (Project 09)

- [ ] `GEO-001`: GEOADD locations and GEOSEARCH by radius.
- [ ] `GEO-002`: Map Alex Xu's proximity service onto Redis geo.
- [ ] `GEO-003`: Nearby-friends live location with TTL + updates.
- [ ] `GEO-004`: NOTES entry on geohash precision/boundary tradeoffs.

### 10. Counting And Cardinality (Project 10)

- [ ] `CNT-001`: Per-minute click counters with INCR.
- [ ] `CNT-002`: Unique visitors with HyperLogLog (PFADD/PFCOUNT).
- [ ] `CNT-003`: DAU/retention with bitmaps (SETBIT/BITCOUNT/BITOP).
- [ ] `CNT-004`: Bloom filter (RedisBloom) for "seen" checks and cache-penetration defense.
- [ ] `CNT-005`: NOTES entry on exact vs approximate counting tradeoffs.

### 11. Autocomplete (Project 11)

- [ ] `AC-001`: Prefix suggestions with sorted sets (ZRANGEBYLEX or per-prefix).
- [ ] `AC-002`: RediSearch variant with FT.SUGADD/FT.SUGGET.
- [ ] `AC-003`: NOTES entry comparing trie (Alex Xu Vol 1 Ch 13) vs Redis approaches.

### 12. Atomic Wallet (Project 12)

- [ ] `WAL-001`: Reproduce a lost-update/double-spend with naive balance updates.
- [ ] `WAL-002`: Fix with WATCH/MULTI/EXEC optimistic locking.
- [ ] `WAL-003`: Fix with an atomic Lua check-and-debit.
- [ ] `WAL-004`: Idempotent transfers with a dedup key.
- [ ] `WAL-005`: NOTES entry on Redis-as-source-of-truth vs DB reconciliation (Alex Xu Vol 2 Ch 11/12).

### 13. Persistence Lab (Project 13)

- [ ] `PER-001`: Configure and trigger RDB (BGSAVE); compute data-loss window.
- [ ] `PER-002`: Enable AOF; compare appendfsync always/everysec/no.
- [ ] `PER-003`: Crash-and-recover drill under RDB vs AOF vs hybrid (predict first).
- [ ] `PER-004`: NOTES entry on durability vs throughput tradeoffs.

### 14. HA And Scaling (Project 14)

- [ ] `HA-001`: Add replicas; route reads and observe replica lag / stale reads.
- [ ] `HA-002`: Run Sentinel; trigger failover; test for write loss in the window.
- [ ] `HA-003`: Bring up Redis Cluster; observe MOVED/ASK and hash tags.
- [ ] `HA-004`: Add a node and reshard live.
- [ ] `HA-005`: NOTES entry comparing Cluster slots vs consistent hashing (Alex Xu Vol 1 Ch 5/6).

### 15. Operations And Eviction (Project 15)

- [ ] `OPS-001`: Fill past maxmemory; compare LRU vs LFU vs volatile vs noeviction.
- [ ] `OPS-002`: Detect a hot key and a big key; propose mitigations.
- [ ] `OPS-003`: Use SLOWLOG and --latency; replace KEYS with SCAN.
- [ ] `OPS-004`: Define a monitoring/alerting strategy from INFO metrics (Alex Xu Vol 2 Ch 5).

---

## Interview / Design-Review Prompts (Self-Test)

Answer these out loud when the track is done:

- When would you use Redis as a cache, when as a primary store, and when not at all?
- Explain the three cache failures (stampede, penetration, avalanche) and how you mitigate each.
- Design a rate limiter that works across 100 app servers; where is the bottleneck and how do you handle it?
- Why can a Redis failover lose data, and how do you design around that for a session store vs a wallet?
- Are Redis distributed locks safe? Explain the Redlock debate and when you would reach for etcd/ZooKeeper instead.
- Redis Streams vs Kafka: pick for three scenarios and justify.
- How do you count 1 billion unique visitors in a few KB, and what accuracy do you give up?
- Design a real-time leaderboard for 50M players; how do you shard it and handle ties?
- Your Redis latency spiked at 3am; walk through your diagnosis (hot key, big key, blocking command, fork/AOF, eviction, memory fragmentation).
- Whiteboard the Redis component of one Alex Xu system and defend every data-structure and consistency choice.

## Reference Reading

- **Alex Xu — _System Design Interview: An Insider's Guide, Volume 1_**: Ch 1 (scale/cache tier), Ch 4 (rate limiter), Ch 5 (consistent hashing), Ch 6 (key-value store), Ch 8 (URL shortener), Ch 9 (web crawler), Ch 10 (notifications), Ch 11 (news feed), Ch 12 (chat), Ch 13 (autocomplete).
- **Alex Xu — _System Design Interview, Volume 2_**: Ch 1 (proximity service), Ch 2 (nearby friends), Ch 4 (distributed message queue), Ch 5 (metrics/monitoring), Ch 6 (ad click aggregation), Ch 7 (hotel reservation), Ch 10 (real-time gaming leaderboard), Ch 11 (payment system), Ch 12 (digital wallet).
- Redis official documentation (data types, persistence, replication, cluster, ACLs, Lua scripting).
- "Redis in Action" (Josiah Carlson) — practical patterns.
- "Designing Data-Intensive Applications" (Kleppmann) — caching, replication, consistency, and the distributed-locks discussion.
- Martin Kleppmann, "How to do distributed locking" and Salvatore Sanfilippo's Redlock response — read both.
- Redis University (free courses: RU101 Introduction, RU202 Streams, RU203 Querying/RediSearch).

## How To Use This File

Use this file as the main project roadmap.

Recommended workflow:

1. Read the mapped Alex Xu chapter for the project.
2. Pick one task ID.
3. Switch to Ask mode if you want explanation first.
4. Ask for implementation guidance for that task.
5. Implement the task.
6. Add tests.
7. Update README or `NOTES.md`.
8. Move to the next task.

Do not rush through the tasks. The point of this project is to understand each Redis use case deeply enough that you can explain the design, the tradeoffs, and the internals in a Staff-level design review.
