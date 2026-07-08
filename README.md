# CDC Indexer Demo

A change data capture pipeline that automatically syncs a PostgreSQL table into Elasticsearch for full-text fuzzy search.

## Purpose

This project demonstrates how CDC decouples a write-optimized data store (PostgreSQL) from a read-optimized search index (Elasticsearch) without either system knowing about the other.

The key ideas:

- **Decoupling** — The application writes to Postgres and nothing else. It doesn't need to know that a search index exists, how to update it, or whether it's available. Debezium watches the write-ahead log and publishes changes to Kafka independently.
- **Eventual consistency** — The search index is not updated in the same transaction as the write. It converges to the correct state asynchronously, typically within seconds. This tradeoff buys you independent scaling and fault isolation between the write path and the read path.
- **Durability without coordination** — Kafka acts as a buffer between producers (Debezium) and consumers (the indexer). If the indexer is down, messages queue. If Elasticsearch is down, the indexer retries. No data is lost and no component needs to be aware of another's availability.
- **Replay and recovery** — Because Debezium snapshots the full table state on first connect, you can rebuild the search index from scratch at any time by resetting the consumer group offset or re-creating the connector.

The demo scenarios below exercise each of these properties to show that the pipeline handles partial failures gracefully.

## Architecture

```
PostgreSQL → Debezium → Kafka → Indexer (Go) → Elasticsearch
```

- **PostgreSQL** — source of truth with a `products` table
- **Debezium** (Kafka Connect) — captures row-level changes via logical replication
- **Kafka** — durable message queue between Debezium and the indexer
- **Indexer** — Go service (Sarama consumer) that processes CDC events and writes to Elasticsearch
- **Elasticsearch** — search index with fuzzy matching

## Quick Start

```bash
docker compose up -d
```

This brings up the full stack and handles all setup — schemas, indexes, and the Debezium connector.

Once running, use the `./run` wrapper to interact:

```bash
./run products create "Sony WH-1000XM5" "Wireless noise-cancelling headphones" 42
./run search "headfones"    # fuzzy match finds it despite the typo
./run products list
./run products delete <id>
```

## Available Scripts

| Command | Description |
|---------|-------------|
| `./run products create <name> <desc> <stock>` | Insert a product |
| `./run products update <id> <name> <desc> <stock>` | Update a product |
| `./run products delete <id>` | Delete a product |
| `./run products list` | List all products in PostgreSQL |
| `./run search <query>` | Fuzzy search in Elasticsearch |
| `./run create-index` | Create the ES index (idempotent) |
| `./run create-connector` | Register the Debezium connector (idempotent) |

## Demo Scenarios

These demos illustrate the durability guarantees of the CDC pipeline. Each shows that data is never lost regardless of when components start or stop.

### Reset Between Demos

```bash
docker compose down -v
```

### Demo 1: Pre-existing rows are captured when the connector starts

Shows that Debezium snapshots all existing data on first connect — rows don't need to be written after the pipeline is running.

```bash
# Start only postgres and kafka
docker compose up -d postgres kafka

# Insert data before the connector exists
./run products create "MacBook Pro" "16-inch laptop with M4 chip" 10
./run products create "iPad Air" "11-inch tablet" 25

# Now bring up everything — init creates the connector, Debezium snapshots existing rows
docker compose up -d

# Wait a few seconds for the snapshot to flow through, then search (typo intentional)
./run search "macbok"
```

### Demo 2: Messages queue in Kafka while the indexer is down

Shows that Kafka retains unconsumed messages. When the indexer restarts, it picks up where it left off.

```bash
# Full stack running
docker compose up -d

# Stop the indexer
docker compose stop indexer

# Insert data — Debezium still produces to Kafka, messages queue up
./run products create "Galaxy S24" "Samsung flagship phone" 50
./run products create "Pixel 9" "Google AI phone" 35

# Restart the indexer — it consumes the backlog
docker compose start indexer

# Wait a moment, then verify both products landed (typos intentional)
./run search "samsing"
./run search "pixle"
```

### Demo 3: Indexer retries when Elasticsearch is unavailable

Shows that the indexer never drops a message. If ES is down, it retries every 5 seconds until it succeeds.

```bash
# Full stack running
docker compose up -d

# Stop elasticsearch
docker compose stop elasticsearch

# Insert data — indexer consumes from Kafka but fails to index, retries in a loop
./run products create "Pixel Watch 3" "Google smartwatch with Fitbit" 30

# Check indexer logs to see retry attempts
docker compose logs -f indexer

# Bring ES back — the retry succeeds
docker compose start elasticsearch

# Verify the product made it (typo intentional)
./run search "smarwatch"
```

## Project Structure

```
.
├── docker-compose.yml          # All services
├── run                         # CLI wrapper for scripts (runs inside Docker)
├── indexer/
│   ├── main.go                 # Kafka consumer group setup
│   ├── process.go              # CDC message parsing and ES indexing
│   └── Dockerfile
├── postgres/
│   └── docker-entrypoint-initdb.d/
│       └── create-table.sh     # Products table DDL
├── scripts/
│   ├── products.sh             # CRUD operations on PostgreSQL
│   ├── search.sh               # Fuzzy search against Elasticsearch
│   ├── create-index.sh         # ES index creation (idempotent)
│   └── create-connector.sh     # Debezium connector registration (idempotent)
└── tools/
    └── Dockerfile              # Alpine + curl + psql + bash + jq
```
