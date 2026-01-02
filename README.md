# Basket Service — DDD + Clean Architecture + Ports/Adapters

A sample Go project demonstrating **Domain-Driven Design** with **Clean Architecture** (Hexagonal/Ports & Adapters) patterns.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      adapters/out/                          │
│         (postgres, grpc, kafka — implementations)           │
│  ┌───────────────────────────────────────────────────────┐  │
│  │                    core/ports/                        │  │
│  │              (interfaces / contracts)                 │  │
│  │  ┌─────────────────────────────────────────────────┐  │  │
│  │  │              core/application/                  │  │  │
│  │  │          (use cases / orchestration)            │  │  │
│  │  │  ┌───────────────────────────────────────────┐  │  │  │
│  │  │  │              core/domain/                 │  │  │  │
│  │  │  │      (business logic — the heart)         │  │  │  │
│  │  │  └───────────────────────────────────────────┘  │  │  │
│  │  └─────────────────────────────────────────────────┘  │  │
│  └───────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

**Dependency Rule:** Dependencies point inward. Outer layers depend on inner layers, never the reverse.

## Project Structure

```
internal/
├── adapters/
│   ├── in/                     # Driving adapters (HTTP, Kafka consumers)
│   │   ├── http/
│   │   └── kafka/
│   └── out/                    # Driven adapters (implementations)
│       ├── grpc/discount/      # Discount service client
│       ├── kafka/              # Event producer
│       └── postgres/           # Repository implementations
│           ├── models/         # Persistence models
│           └── repos/          # Repository implementations
│
├── core/
│   ├── application/            # Use cases / Application services
│   │   └── usecases/basket/
│   ├── domain/                 # Domain model (business logic)
│   │   └── model/
│   │       ├── basket/         # Basket aggregate
│   │       └── kernel/         # Shared kernel (cross-context value objects)
│   └── ports/                  # Interfaces (contracts)
│       ├── basket/             # BasketRepository, GoodRepository, BasketProducer
│       └── discount/           # DiscountClient
│
└── pkg/
    ├── ddd/                    # DDD building blocks (Entity, Aggregate, DomainEvent)
    └── errs/                   # Domain errors
```

## Key Concepts

### Domain Layer (`core/domain/`)

Contains all business logic. No dependencies on infrastructure.

- **Aggregates**: `Basket`, `Good` — protect invariants, raise domain events
- **Entities**: `Item` — have identity, can change over time
- **Value Objects**: `Status`, `Discount` — compared by value, immutable
- **Domain Events**: `BasketConfirmedEvent` — signal that something happened

### Application Layer (`core/application/`)

Orchestrates use cases. Depends on domain and ports.

- `BasketService` — coordinates operations between domain and infrastructure
- Thin layer: delegates business logic to aggregates

### Ports (`core/ports/`)

Interfaces that define what the application needs from the outside world.

- `BasketRepository` — persistence abstraction
- `GoodRepository` — fetch goods
- `DiscountClient` — external discount service
- `BasketProducer` — publish domain events

### Adapters (`adapters/`)

Implementations of ports. Can be replaced without changing business logic.

- `postgres/repos/` — in-memory mock (would be real PostgreSQL in production)
- `grpc/discount/` — mock gRPC client
- `kafka/` — mock Kafka producer

## Example Flow

```
HTTP Request: POST /basket/{id}/checkout
    ↓
[Handler] → basketService.Checkout(ctx, basketID)
    ↓
[Application] → basketRepo.Get() → returns Basket aggregate
    ↓
[Application] → discountClient.GetDiscount() → returns Discount
    ↓
[Domain] → basket.Checkout(discount)
           ├── validates business rules
           ├── applies discount
           ├── changes status
           └── raises BasketConfirmedEvent
    ↓
[Application] → basketRepo.Update() → saves basket
    ↓
[Application] → producer.Publish(events) → publishes domain events
    ↓
Response: 200 OK
```

## Design Principles

1. **Domain is the core** — all business rules live in domain aggregates
2. **Dependency inversion** — domain doesn't know about infrastructure
3. **Ports are interfaces** — defined in core, implemented by adapters
4. **Aggregates protect invariants** — can't create invalid state
5. **Domain events for side effects** — decoupled communication
6. **Testability** — domain can be tested without infrastructure
