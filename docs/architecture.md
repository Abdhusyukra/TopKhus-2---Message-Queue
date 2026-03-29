# System Architecture: High-Performance Mobile Counter System

## Overview
This document describes the architecture of the **High-Performance Mobile Counter System**, a message-driven system for handling high-frequency mobile top-up transactions. The design ensures API responsiveness through asynchronous background processing.

**Author**: Mutiara Febrianti Rukmana (NIM: 2311081026)  
**Date**: March 30, 2026

## Tech Stack
- **Language**: Go (Golang) for performance and concurrency.
- **Message Broker**: RabbitMQ for reliable, scalable messaging.
- **Architecture Pattern**: Clean Architecture (Entities, Use Cases, Adapters, Frameworks).
- **Additional**: Redis for caching/repositories (as seen in project), gRPC/HTTP for APIs if extended.

## Core Pattern: Publisher-Subscriber with Message Broker
- **Publisher (API Module)**: HTTP/REST API receives top-up requests, validates, and publishes events to RabbitMQ.
- **Subscriber (Worker/Consumer Module)**: Multiple workers consume from queues for decoupled processing:
  - Transaction finalization.
  - Notification sending (SMS/WA simulation).
  - Audit logging/report generation.
- Benefits: Scalability (horizontal worker scaling), fault-tolerance (RabbitMQ durability), loose coupling.

## Project Structure (Clean Architecture)
Adapted from reference [matkul-topik-khusus-2](https://github.com/meilashinta/matkul-topik-khusus-2) for Go + RabbitMQ:

```
notification_consumer/          # Current dir (Consumer example; Publisher similar in cmd/api)
├── cmd/
│   └── worker/                 # Consumer entrypoint (main.go)
│       └── main.go
├── internal/                   # Clean Arch layers
│   ├── domain/                 # Entities (e.g., vehicle.go -> TopUp)
│   ├── usecase/                # Business logic (e.g., parking_usecase.go -> TopUpUsecase)
│   ├── repository/             # Data access (e.g., redis/vehicle_repository.go)
│   └── delivery/               # Adapters (RabbitMQ consumer, HTTP handlers)
├── pkg/                        # Shared (RabbitMQ client, configs)
├── go.mod & go.sum
├── docs/
└── README.md
```

- **Publisher Repo Structure** (sister project): `cmd/api/main.go` for API server publishing to RabbitMQ.

## RabbitMQ Configuration
- **Exchange**: Direct Exchange named `counter_exchange`.
- **Routing Keys**:
  | Key              | Purpose                  | Queue Binding          | Consumer |
  |------------------|--------------------------|------------------------|----------|
  | `counter.topup`  | Top-up validation/finalization | `topup_queue` (durable) | Worker-Transaction |
  | `counter.notify` | SMS/WA notifications     | `notify_queue` (durable) | Worker-Notification |
  | `counter.report` | Audit logging/reports    | `report_queue` (durable) | Worker-Audit |

- **Setup Flow**:
  1. Publisher declares exchange and publishes with routing key.
  2. Consumers bind queues to exchange with specific keys.
  3. ACK/NACK for reliability.
- **Scaling**: Prefetch counts, multiple consumers per queue.

## Data Flow Diagram (Text-based)
```
[Mobile App] --> [Publisher API (HTTP)] --> RabbitMQ (Direct Exchange)
                                                           |
                +--------------------+--------------------+
                |                    |                    |
         topup_queue         notify_queue         report_queue
                |                    |                    |
          [Worker-Trans]       [Worker-Notif]       [Worker-Audit]
                |                    |                    |
            [Redis/DB]         [SMS/WA API]         [Logs/Reports]
```

## Deployment Considerations
- Docker Compose: RabbitMQ + Redis + API + Workers.
- Monitoring: Prometheus + Grafana for queue metrics.
- Error Handling: Dead Letter Exchanges for failed messages.

This architecture supports high throughput (1000+ TPS) with Go's goroutines and RabbitMQ clustering.

