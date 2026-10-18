# Kafka A-Z Learning Project Plan

## Project Name

EventForge

## Project Purpose

EventForge is a single learning repository that contains **multiple small, focused projects**, each built to teach one concrete way of using Apache Kafka. The goal is not to build one toy app. The goal is to build a set of coherent mini-systems that force you to touch every concept a Staff-level engineer needs to reason about and architect event-driven systems.

By the end you should be able to:

- Explain Kafka's storage and delivery model from first principles.
- Choose the right pattern (queue vs stream vs event sourcing) for a given problem.
- Design topic, partition, and key strategies for correctness and scale.
- Reason about delivery guarantees: at-most-once, at-least-once, exactly-once.
- Design event-driven microservices without creating a distributed monolith.
- Operate Kafka: consumer groups, rebalancing, lag, retention, compaction.
- Defend architecture decisions in a design review.

This repository is intentionally organized as **many use cases under one Kafka cluster**, so you learn the broker once and reuse it across every project.

## How To Use This Plan

- Each numbered **Project** is a self-contained use case with its own folder under `projects/`.
- Each Project has learning **Sections** with tasks (`Goal`, `Learn`, `Steps`, `Acceptance`).
- Section "Granular Task Breakdown" at the end gives OpenSpec-style task IDs with checkboxes.
- Recommended workflow: pick one task ID, switch to Ask mode, ask for guidance for only that task, implement it, check it off.
- Do the projects roughly in order. Later projects assume the mental models from earlier ones.

## Learning Philosophy (Staff Mindset)

For every project, force yourself to answer four questions:

1. **What is the source of truth?** The topic, the database, or both?
2. **What happens on failure?** Producer crash, consumer crash, broker crash, poison message, network partition.
3. **What is the ordering guarantee I actually need?** Global, per-key, or none.
4. **What is the delivery guarantee I actually need?** And what is the cost of the stronger one?

If you cannot answer these, you do not understand the design yet.

## Scope

### In Scope

- One local Kafka cluster via Docker Compose (KRaft mode, no ZooKeeper).
- Producers and consumers in Python (`confluent-kafka`, `aiokafka`).
- Consumer groups, partitions, keys, offsets, rebalancing.
- Delivery semantics including idempotent producer and transactions (EOS).
- Schema Registry with Avro and Protobuf, and schema evolution.
- Stream processing with a Python stream library and optionally Kafka Streams in Java.
- Event-driven patterns: event notification, event-carried state transfer, event sourcing, CQRS, saga, outbox.
- Change Data Capture with Debezium and Kafka Connect.
- Dead letter queues, retries, poison message handling, idempotent consumers.
- Observability: consumer lag, throughput, partition skew.
- ksqlDB for SQL-over-streams exploration.

### Out Of Scope For Now

- Multi-datacenter replication (MirrorMaker 2) beyond a conceptual note.
- Kubernetes and Strimzi operator deployment.
- Managed cloud Kafka (MSK, Confluent Cloud) billing and IAM.
- Tiered storage internals.
- Full production security hardening (mTLS, SASL, ACLs) beyond a local demo and notes.

These can be added later once the fundamentals are solid.

## Recommended Tech Stack

- **Broker**: Apache Kafka in KRaft mode, or Redpanda as a drop-in fast alternative for local dev.
- **Language**: Python 3.14 (align with the FastAPI project's `.python-version`), `uv` for env management.
- **Client libraries**:
  - `confluent-kafka` (librdkafka based, supports transactions and EOS) — primary.
  - `aiokafka` (async) — for async producer/consumer projects.
- **Schema Registry**: Confluent Schema Registry.
- **Serialization**: JSON first, then Avro, then Protobuf.
- **Stream processing**: `quix-streams` or `bytewax` or `faust-streaming` in Python; optionally Kafka Streams (Java) for one project.
- **Connectors**: Kafka Connect + Debezium (Postgres source) + a sink connector.
- **SQL over streams**: ksqlDB.
- **Tooling**: `kcat` (kafkacat) for raw topic inspection, Kafka UI (provectuslabs/kafka-ui) or Redpanda Console for a browser view.
- **Testing**: `pytest`, `testcontainers-python` for spinning ephemeral Kafka in tests.

## Repository Layout

```text
Kafka/
  KAFKA_AZ_PROJECT_PLAN.md      <- this file
  README.md
  docker-compose.yml            <- local cluster (KRaft), Schema Registry, Connect, UI, ksqlDB
  .env.example
  .gitignore

  shared/
    config.py                   <- broker + schema registry settings from env
    admin.py                    <- topic creation, describe, delete helpers
    serializers/                <- json / avro / protobuf helpers
    schemas/                    <- .avsc and .proto files
    utils/                      <- logging, retry, graceful shutdown

  projects/
    01_fundamentals_lab/
    02_order_queue/
    03_event_driven_microservices/
    04_event_sourcing_cqrs/
    05_streaming_analytics/
    06_exactly_once/
    07_outbox_cdc/
    08_dlq_and_retries/
    09_stream_joins_enrichment/
    10_saga_orchestration/
    11_schema_registry_evolution/
    12_kafka_connect_pipeline/
    13_ksqldb_lab/
    14_operations_and_scaling/

  tests/
    conftest.py
    integration/
```

Each project folder follows the same internal shape:

```text
projects/NN_name/
  README.md          <- what, why, diagram, how to run
  producer.py        <- or producers/
  consumer.py        <- or consumers/
  processor.py       <- stream processing where relevant
  topics.py          <- topics this project owns
  models.py          <- event schemas / dataclasses
  run.md             <- step-by-step run instructions
  NOTES.md           <- your own learning notes (fill this in)
```

## Core Concepts You Must Internalize

Before writing code, build the mental model. These recur in every project.

```text
Producer --> [ Topic ] --> Consumer Group
                |
                +-- Partition 0  (ordered log, append only)
                +-- Partition 1
                +-- Partition 2

Key -> hash(key) % partitions -> partition   (same key = same partition = ordering)

Consumer Group:
  - each partition is consumed by exactly one consumer in the group
  - #consumers > #partitions => idle consumers
  - offset = position in the log, committed per group per partition
```

Concept checklist (you should be able to teach each of these):

- Topic, partition, offset, segment, log retention vs log compaction.
- Producer acks (0, 1, all), `min.insync.replicas`, replication factor.
- Idempotent producer (`enable.idempotence`) and what problem it solves.
- Consumer groups, group coordinator, rebalancing (eager vs cooperative-sticky).
- Offset commit strategies: auto vs manual, at-least-once vs at-most-once.
- Delivery semantics and how transactions give exactly-once *within Kafka*.
- Partition key design and ordering guarantees (only per-partition, never global).
- Backpressure, consumer lag, and how to measure it.
- Retention, compaction, tombstones, and when to use compacted topics.
- Schema evolution: backward, forward, full compatibility.

## Topic Naming And Partitioning Conventions

Use a consistent convention across all projects:

```text
<domain>.<entity>.<event-type>          e.g. orders.order.created
<domain>.<entity>.state                 compacted state topic
<domain>.<entity>.command               command topic (imperative)
<domain>.<entity>.dlq                    dead letter queue
```

Rules:

- Events are past tense facts: `order.created`, `payment.captured`.
- Commands are imperative: `capture.payment`.
- Choose partition count for target throughput and max parallelism, not "1".
- Choose the key so that all events that must stay ordered share a key (e.g. `order_id`).
- Never rely on global ordering. If you think you need it, you probably need a single partition or a different design — discuss the tradeoff explicitly.

---

# The Projects

Each project below is a real use case. Build them in order.

## Project 01: Kafka Fundamentals Lab

**Use case:** Learn the broker mechanics with the smallest possible programs.

### Section 1.1: Cluster Up And First Topic

- Goal: Get a working local Kafka and create your first topic.
- Learn: KRaft mode, brokers, topics, partitions, replication factor.
- Steps:
  - Bring up `docker-compose.yml`.
  - Create topic `demo.hello.events` with 3 partitions.
  - Inspect it with `kcat` and the Kafka UI.
- Acceptance:
  - You can list topics and describe partition/leader assignment.
  - You can explain why replication factor is 1 locally and should be 3 in prod.

### Section 1.2: Produce And Consume

- Goal: Send and read messages.
- Learn: Producer, consumer, offsets, reading from beginning.
- Steps:
  - Write `producer.py` that sends 10 keyed messages.
  - Write `consumer.py` that reads and prints partition + offset + key.
- Acceptance:
  - You can show that the same key always lands on the same partition.
  - You can restart the consumer and explain why it resumes from the committed offset.

### Section 1.3: Consumer Groups And Rebalancing

- Goal: See parallelism and rebalancing.
- Learn: Consumer groups, partition assignment, cooperative-sticky rebalancing.
- Steps:
  - Run 1, then 2, then 4 consumers in the same group against a 3-partition topic.
  - Observe assignment and the idle consumer when count > partitions.
- Acceptance:
  - You can describe what happens to in-flight work during a rebalance.
  - You can explain eager vs cooperative rebalancing tradeoffs.

### Section 1.4: Delivery Semantics By Experiment

- Goal: Feel at-least-once vs at-most-once.
- Learn: Manual vs auto offset commit, commit-before vs commit-after processing.
- Steps:
  - Commit before processing and crash mid-process -> observe message loss (at-most-once).
  - Commit after processing and crash -> observe duplicate (at-least-once).
- Acceptance:
  - You can state exactly which commit strategy gives which guarantee and why.

## Project 02: Order Queue (Message Queue / Work Queue Pattern)

**Use case:** Decouple a web API from slow work (order fulfillment) using Kafka as a durable work queue.

### Section 2.1: Producer From An API Boundary

- Goal: Accept an order over HTTP (or CLI) and publish `orders.order.created`.
- Learn: Kafka as a buffer that decouples producers from consumer speed.
- Steps:
  - Produce order events keyed by `order_id`.
  - Use `acks=all` and idempotent producer.
- Acceptance:
  - The API returns quickly while work happens asynchronously.
  - Producer never silently drops on broker hiccup.

### Section 2.2: Worker Pool With Consumer Group

- Goal: Scale workers horizontally.
- Learn: Competing consumers, per-key ordering, offset commit after success.
- Steps:
  - Workers process orders, simulate latency, commit manually after success.
  - Scale workers up and down and watch throughput and lag.
- Acceptance:
  - Adding workers increases throughput up to partition count.
  - Per-order ordering is preserved.

### Section 2.3: Backpressure And Lag

- Goal: Understand and measure lag.
- Learn: Consumer lag as the core operational SLI for queues.
- Steps:
  - Slow the worker, watch lag grow, then speed up and watch it drain.
- Acceptance:
  - You can compute lag = log end offset - committed offset per partition.
  - You can reason about when to add partitions vs consumers.

## Project 03: Event-Driven Microservices

**Use case:** Three services (Orders, Payments, Notifications) collaborate purely via events.

### Section 3.1: Event Notification Pattern

- Goal: Orders emits `order.created`; Payments and Notifications react.
- Learn: Event notification (thin events), loose coupling, fan-out via multiple consumer groups.
- Steps:
  - Each service is its own consumer group on the same topic.
- Acceptance:
  - Adding a new consumer service requires zero change to the producer.

### Section 3.2: Event-Carried State Transfer

- Goal: Put enough state in the event so consumers do not call back.
- Learn: Tradeoff between thin events (need callbacks) and fat events (duplicated state, coupling to schema).
- Steps:
  - Enrich `order.created` with the fields Payments needs.
- Acceptance:
  - You can articulate when fat events reduce coupling and when they increase it.

### Section 3.3: Avoiding The Distributed Monolith

- Goal: Recognize anti-patterns.
- Learn: Chatty synchronous callbacks disguised as events, shared mutable topics, ordering assumptions across services.
- Acceptance:
  - You can list three ways event-driven systems become a distributed monolith and how to avoid each.

## Project 04: Event Sourcing And CQRS

**Use case:** A bank-account-like domain where the topic *is* the source of truth.

### Section 4.1: Append-Only Event Log

- Goal: Model `account.deposited`, `account.withdrawn` as the write model.
- Learn: Event sourcing — state is a fold over events.
- Steps:
  - Rebuild current balance by replaying events from offset 0.
- Acceptance:
  - You can rebuild state from scratch and explain snapshots as an optimization.

### Section 4.2: Read Model (CQRS)

- Goal: Project events into a queryable read model (e.g. Postgres or a compacted topic).
- Learn: Command/query separation, eventual consistency of the read side.
- Acceptance:
  - You can explain why the read model can lag the write model and why that is acceptable.

### Section 4.3: Compacted State Topic

- Goal: Maintain latest-state-per-key with log compaction.
- Learn: Compaction, tombstones, when compacted topics replace a database.
- Acceptance:
  - You can explain compaction vs retention and when each is correct.

## Project 05: Real-Time Streaming Analytics

**Use case:** Clickstream analytics with windowed aggregations.

### Section 5.1: Ingest A Clickstream

- Goal: Generate and ingest `web.click.events`.
- Learn: High-throughput producing, event time vs processing time.
- Acceptance:
  - You understand the difference between event time and processing time and why it matters.

### Section 5.2: Tumbling And Sliding Windows

- Goal: Count clicks per page per minute.
- Learn: Windowing, watermarks, late/out-of-order events.
- Steps:
  - Use a stream library to compute per-minute counts.
- Acceptance:
  - You can explain how late events are handled and the accuracy/latency tradeoff.

### Section 5.3: Stateful Aggregation

- Goal: Maintain running top-N pages.
- Learn: State stores, changelog topics, fault tolerance of stream state.
- Acceptance:
  - You can explain how stream state survives a processor restart.

## Project 06: Exactly-Once Semantics (EOS)

**Use case:** A read-process-write pipeline that must not double-count money.

### Section 6.1: The Duplicate Problem

- Goal: Reproduce duplicates with naive at-least-once.
- Learn: Why at-least-once is the default and where it hurts.
- Acceptance:
  - You can demonstrate a duplicate and explain its root cause.

### Section 6.2: Idempotent Producer

- Goal: Turn on `enable.idempotence`.
- Learn: Producer sequence numbers, dedup within a partition.
- Acceptance:
  - You can explain what idempotent producer does and does NOT guarantee.

### Section 6.3: Transactions (Read-Process-Write)

- Goal: Consume-transform-produce atomically with `transactional.id`.
- Learn: Kafka transactions, `read_committed` isolation, offset commits inside a transaction.
- Acceptance:
  - You can explain how consuming offsets + producing output become one atomic unit.
  - You can state the scope and limits of EOS (it is within Kafka, not across external systems).

## Project 07: Outbox Pattern And CDC (Debezium)

**Use case:** Reliably publish events that are consistent with a database write.

### Section 7.1: The Dual-Write Problem

- Goal: Show why "write DB then publish to Kafka" is unsafe.
- Learn: Dual-write inconsistency on crash between the two writes.
- Acceptance:
  - You can explain the failure window precisely.

### Section 7.2: Transactional Outbox

- Goal: Write domain change + outbox row in one DB transaction.
- Learn: Outbox pattern, relay process.
- Acceptance:
  - You can explain why this guarantees the event is published iff the DB commit happened.

### Section 7.3: CDC With Debezium

- Goal: Stream the outbox (or table changes) to Kafka via Kafka Connect + Debezium.
- Learn: Change Data Capture, connectors, snapshot vs streaming phase.
- Acceptance:
  - You can explain CDC vs application-level publishing and the tradeoffs.

## Project 08: Dead Letter Queues, Retries, Idempotent Consumers

**Use case:** Handle poison messages without blocking the partition.

### Section 8.1: Poison Message

- Goal: Send a message that always fails processing.
- Learn: Head-of-line blocking on a partition.
- Acceptance:
  - You can explain why one bad message can stall a partition.

### Section 8.2: Retry And DLQ

- Goal: Bounded retries, then route to `*.dlq`.
- Learn: Retry topics, DLQ, error metadata (why it failed).
- Acceptance:
  - You can design a retry/backoff strategy and a DLQ replay tool.

### Section 8.3: Idempotent Consumer

- Goal: Make processing safe under at-least-once redelivery.
- Learn: Dedup keys, idempotency store, natural idempotency.
- Acceptance:
  - You can make a non-idempotent operation safe to reprocess.

## Project 09: Stream Joins And Enrichment

**Use case:** Enrich an event stream with reference data.

### Section 9.1: Stream-Table Join

- Goal: Join `orders.order.created` with a `customers` table (compacted topic).
- Learn: KTable/KStream mental model, materialized reference state.
- Acceptance:
  - You can explain stream-table vs stream-stream joins.

### Section 9.2: Windowed Stream-Stream Join

- Goal: Join clicks with impressions within a time window.
- Learn: Join windows, state retention.
- Acceptance:
  - You can reason about why stream-stream joins need a time window and bounded state.

## Project 10: Saga (Distributed Transactions)

**Use case:** Order -> Payment -> Inventory with compensation on failure.

### Section 10.1: Choreography Saga

- Goal: Services react to each other's events; failures trigger compensating events.
- Learn: Choreography, compensating actions, no distributed 2PC.
- Acceptance:
  - You can trace a failure path and its compensations end to end.

### Section 10.2: Orchestration Saga

- Goal: A central orchestrator issues commands and tracks state.
- Learn: Orchestration vs choreography tradeoffs (visibility vs coupling).
- Acceptance:
  - You can argue when to pick each style.

## Project 11: Schema Registry And Evolution

**Use case:** Evolve event schemas without breaking consumers.

### Section 11.1: Avro With Schema Registry

- Goal: Produce/consume Avro with a registry.
- Learn: Subject, schema id, wire format, registry role.
- Acceptance:
  - You can explain how the schema id travels with the message.

### Section 11.2: Compatibility Modes

- Goal: Add a field, remove a field, rename — observe what breaks.
- Learn: Backward, forward, full compatibility; default values.
- Acceptance:
  - You can pick a compatibility mode for a given rollout order (producers first vs consumers first).

### Section 11.3: Protobuf Variant

- Goal: Repeat with Protobuf.
- Learn: Differences between Avro and Protobuf evolution rules.
- Acceptance:
  - You can compare Avro vs Protobuf vs JSON Schema for events.

## Project 12: Kafka Connect Pipeline

**Use case:** Move data in and out of Kafka without writing consumers.

### Section 12.1: Source Connector

- Goal: Ingest from Postgres into Kafka (Debezium or JDBC source).
- Learn: Connect workers, tasks, converters, offsets.
- Acceptance:
  - You can explain the Connect worker/task/connector hierarchy.

### Section 12.2: Sink Connector

- Goal: Write a topic to a sink (e.g. file, Postgres, or Elasticsearch).
- Learn: SMTs (Single Message Transforms), delivery guarantees of sinks.
- Acceptance:
  - You can explain when Connect beats hand-rolled consumers.

## Project 13: ksqlDB Lab

**Use case:** Express stream processing as SQL.

### Section 13.1: Streams And Tables In SQL

- Goal: Create a stream over a topic and a table via aggregation.
- Learn: `CREATE STREAM`, `CREATE TABLE`, push vs pull queries.
- Acceptance:
  - You can translate a Project 05 aggregation into ksqlDB.

### Section 13.2: When SQL Is Enough

- Goal: Decide SQL vs code.
- Learn: Operational and expressiveness tradeoffs.
- Acceptance:
  - You can list cases where ksqlDB is the right tool and where it is not.

## Project 14: Operations And Scaling

**Use case:** Run Kafka like an operator, not just a developer.

### Section 14.1: Partitions, Throughput, And Skew

- Goal: Measure throughput and detect partition skew (hot keys).
- Learn: Partition sizing, hot partition mitigation.
- Acceptance:
  - You can diagnose a hot partition and propose fixes (better key, more partitions, sub-partitioning).

### Section 14.2: Retention, Compaction, Storage

- Goal: Configure retention and compaction and observe effects.
- Learn: `retention.ms`, `cleanup.policy`, segment sizing.
- Acceptance:
  - You can pick retention/compaction for a given topic's role.

### Section 14.3: Consumer Lag And Alerting

- Goal: Build a lag dashboard/metric.
- Learn: Lag as the primary health signal, alert thresholds.
- Acceptance:
  - You can define an alerting strategy for a consumer service.

### Section 14.4: Failure Drills

- Goal: Kill a broker, kill a consumer, corrupt a message.
- Learn: How the system degrades and recovers.
- Acceptance:
  - You can predict system behavior before running each drill.

---

## Security Checklist (Apply Throughout)

Even in a local learning setup, practice production hygiene:

- **Secrets**: No hardcoded credentials. All broker/registry/Connect credentials come from environment variables. Commit only `.env.example` with placeholders. (This plan and the compose file follow this rule.)
- **Transport**: Local dev uses PLAINTEXT for simplicity; write a NOTES entry describing how SASL/SSL + mTLS + ACLs would be added for production.
- **Authorization**: Note how Kafka ACLs restrict which principals can produce/consume which topics.
- **Input validation**: Treat event payloads as untrusted; validate against schemas before processing.
- **PII**: Do not put secrets/PII in event payloads or logs; note field-level encryption and topic-level access control as the production approach.
- **Least privilege**: Connectors and services should have scoped credentials, not a superuser.
- **Idempotency/replay safety**: Consumers must be safe to reprocess (see Project 08).
- **DLQ hygiene**: DLQ messages may contain sensitive data; apply the same access controls as source topics.

## Definition Of Done

The Kafka learning track is complete when:

- The local cluster, Schema Registry, Connect, ksqlDB, and UI all run via Docker Compose.
- Projects 01-14 each run and have a filled-in `NOTES.md`.
- You can explain, without notes: partitions/keys/ordering, consumer groups/rebalancing, all three delivery semantics, idempotent producer, transactions/EOS, event sourcing vs CQRS, outbox vs CDC, DLQ/retry/idempotent consumer, schema evolution, saga choreography vs orchestration.
- You can whiteboard an event-driven design and defend topic, partition, key, retention, and delivery-guarantee choices.
- You have written at least one "how I would harden this for production" note (security + operations).

## Suggested Implementation Order

1. Cluster up (Docker Compose) + UI + kcat.
2. Shared config, admin, logging helpers.
3. Project 01 Fundamentals Lab (do all four sections slowly).
4. Project 02 Order Queue.
5. Project 03 Event-Driven Microservices.
6. Project 08 DLQ/Retries/Idempotent Consumer (needed by everything after).
7. Project 06 Exactly-Once.
8. Project 04 Event Sourcing + CQRS.
9. Project 11 Schema Registry + Evolution.
10. Project 05 Streaming Analytics.
11. Project 09 Stream Joins + Enrichment.
12. Project 07 Outbox + CDC.
13. Project 12 Kafka Connect.
14. Project 13 ksqlDB.
15. Project 10 Saga.
16. Project 14 Operations + Scaling (revisit throughout).

---

## Granular OpenSpec-Style Task Breakdown

Use this as the execution checklist. Task format:

- `Goal`: what the task produces
- `Learn`: the concept it teaches
- `Verify`: how to know it is complete

### 0. Environment Setup

- [ ] `ENV-001`: Bring up the Kafka cluster via Docker Compose.
  - Goal: A running single-broker KRaft cluster.
  - Learn: KRaft mode and broker startup.
  - Verify: `kcat -L` lists the broker and no topics.
- [ ] `ENV-002`: Open the Kafka UI in the browser.
  - Goal: Visual view of brokers/topics/consumer groups.
  - Learn: What the UI exposes.
  - Verify: You can see the cluster with zero topics.
- [ ] `ENV-003`: Create `shared/config.py` reading broker + registry URLs from env.
  - Goal: Central connection config.
  - Learn: Twelve-factor config, no hardcoded endpoints/secrets.
  - Verify: Importing config returns values from `.env`.
- [ ] `ENV-004`: Create `shared/admin.py` with create/describe/delete-topic helpers.
  - Goal: Programmatic topic management.
  - Learn: `AdminClient` API.
  - Verify: You can create and describe `demo.hello.events` from Python.
- [ ] `ENV-005`: Add `shared/utils` logging + graceful shutdown (SIGTERM/SIGINT).
  - Goal: Clean consumer shutdown that commits offsets.
  - Learn: Why abrupt shutdown causes duplicates/loss.
  - Verify: Ctrl-C stops a consumer without an ugly traceback.

### 1. Fundamentals Lab (Project 01)

- [ ] `FUND-001`: Create `demo.hello.events` with 3 partitions.
  - Goal: First topic. Learn: Partitions and replication factor. Verify: Describe shows 3 partitions.
- [ ] `FUND-002`: Write a keyed producer.
  - Goal: Send 10 keyed messages. Learn: Keying and partition assignment. Verify: Same key always maps to same partition.
- [ ] `FUND-003`: Write a consumer printing partition/offset/key.
  - Goal: Read messages. Learn: Offsets. Verify: Output shows increasing offsets per partition.
- [ ] `FUND-004`: Run multiple consumers in one group.
  - Goal: See assignment/rebalancing. Learn: Consumer groups. Verify: 4 consumers on 3 partitions leaves one idle.
- [ ] `FUND-005`: Demonstrate at-most-once (commit before process + crash).
  - Goal: Reproduce loss. Learn: Commit ordering. Verify: A message is skipped after crash.
- [ ] `FUND-006`: Demonstrate at-least-once (commit after process + crash).
  - Goal: Reproduce duplicate. Learn: Commit ordering. Verify: A message is processed twice after crash.

### 2. Order Queue (Project 02)

- [ ] `QUEUE-001`: Define `orders.order.created` (3+ partitions, keyed by `order_id`).
- [ ] `QUEUE-002`: Producer with `acks=all` + idempotence.
- [ ] `QUEUE-003`: Worker consumer with manual commit after success.
- [ ] `QUEUE-004`: Scale workers and record throughput vs worker count.
- [ ] `QUEUE-005`: Build a per-partition lag measurement script.

### 3. Event-Driven Microservices (Project 03)

- [ ] `EDM-001`: Orders service produces `order.created`.
- [ ] `EDM-002`: Payments service (own consumer group) reacts.
- [ ] `EDM-003`: Notifications service (own consumer group) reacts.
- [ ] `EDM-004`: Convert a thin event to event-carried state transfer.
- [ ] `EDM-005`: Write a NOTES entry on distributed-monolith anti-patterns.

### 4. Event Sourcing + CQRS (Project 04)

- [ ] `ES-001`: Model deposit/withdraw events.
- [ ] `ES-002`: Rebuild balance by replay from offset 0.
- [ ] `ES-003`: Build a read model projection.
- [ ] `ES-004`: Create a compacted state topic and observe compaction.

### 5. Streaming Analytics (Project 05)

- [ ] `STREAM-001`: Generate a clickstream producer.
- [ ] `STREAM-002`: Compute per-minute tumbling counts.
- [ ] `STREAM-003`: Handle a late event and observe window behavior.
- [ ] `STREAM-004`: Maintain top-N pages with stateful aggregation.

### 6. Exactly-Once (Project 06)

- [ ] `EOS-001`: Reproduce duplicates in a read-process-write loop.
- [ ] `EOS-002`: Enable idempotent producer and observe partition-level dedup.
- [ ] `EOS-003`: Implement a transactional consume-transform-produce with `transactional.id`.
- [ ] `EOS-004`: Set consumer isolation to `read_committed` and verify aborted txns are invisible.

### 7. Outbox + CDC (Project 07)

- [ ] `CDC-001`: Reproduce the dual-write failure window (demo).
- [ ] `CDC-002`: Implement a transactional outbox table + relay.
- [ ] `CDC-003`: Configure Debezium via Kafka Connect to stream changes.
- [ ] `CDC-004`: Write a NOTES entry comparing outbox-relay vs pure CDC.

### 8. DLQ + Retries + Idempotent Consumer (Project 08)

- [ ] `DLQ-001`: Create a poison message and observe head-of-line blocking.
- [ ] `DLQ-002`: Implement bounded retries with backoff.
- [ ] `DLQ-003`: Route failures to `*.dlq` with error metadata.
- [ ] `DLQ-004`: Build a DLQ inspector/replayer.
- [ ] `DLQ-005`: Make a consumer idempotent with a dedup store.

### 9. Stream Joins (Project 09)

- [ ] `JOIN-001`: Build a compacted `customers` topic.
- [ ] `JOIN-002`: Implement a stream-table join to enrich orders.
- [ ] `JOIN-003`: Implement a windowed stream-stream join.

### 10. Saga (Project 10)

- [ ] `SAGA-001`: Implement a choreography saga with compensations.
- [ ] `SAGA-002`: Implement an orchestration saga with a state machine.
- [ ] `SAGA-003`: Write a NOTES entry comparing the two.

### 11. Schema Registry (Project 11)

- [ ] `SCHEMA-001`: Produce/consume Avro via the registry.
- [ ] `SCHEMA-002`: Test backward/forward/full compatibility by evolving a schema.
- [ ] `SCHEMA-003`: Repeat with Protobuf and compare.

### 12. Kafka Connect (Project 12)

- [ ] `CONNECT-001`: Configure a source connector.
- [ ] `CONNECT-002`: Configure a sink connector with an SMT.
- [ ] `CONNECT-003`: Write a NOTES entry on Connect vs custom consumers.

### 13. ksqlDB (Project 13)

- [ ] `KSQL-001`: Create a stream and a table.
- [ ] `KSQL-002`: Run push vs pull queries.
- [ ] `KSQL-003`: Reimplement a Project 05 aggregation in SQL.

### 14. Operations (Project 14)

- [ ] `OPS-001`: Measure throughput and detect a hot partition.
- [ ] `OPS-002`: Tune retention and compaction on a topic.
- [ ] `OPS-003`: Build a consumer lag metric + alert threshold.
- [ ] `OPS-004`: Run failure drills (kill broker, kill consumer, corrupt message) with predictions first.

---

## Interview / Design-Review Prompts (Self-Test)

Answer these out loud when the track is done:

- When would you choose Kafka over RabbitMQ/SQS, and when would you not?
- How do you guarantee ordering for a single entity but still scale horizontally?
- Explain exactly-once end-to-end and why it is a myth across external systems.
- How do you evolve an event schema consumed by 20 teams without a flag day?
- How do you handle a poison message at 3am without paging everyone?
- Design an event-driven order system on a whiteboard; justify every topic, key, and partition count.
- How do you migrate from a dual-write to an outbox/CDC design with zero data loss?

## Reference Reading

- Apache Kafka documentation (design, producer/consumer configs, transactions).
- Confluent developer courses (Kafka fundamentals, Streams, ksqlDB, Connect).
- "Designing Data-Intensive Applications" (Kleppmann) — chapters on logs, stream processing, and consistency.
- "Kafka: The Definitive Guide" (Narkhede, Shapira, Palino).
- Debezium documentation for CDC.
- Martin Fowler's articles: Event Sourcing, CQRS, and "What do you mean by Event-Driven?".
