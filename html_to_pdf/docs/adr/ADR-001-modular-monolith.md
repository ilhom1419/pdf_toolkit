# ADR-001 - Modular Monolith Architecture

## Context
At the project startup, we had to choose between microservices and monolith architecture. Microservices offer scalability but require managing distributed transactions, network latency, and complex monitoring. A generic monolith would quickly turn into spaghetti code as the project expands.

## Decision
We decided to adopt a **Modular Monolith** structure. All components execute within a single Go process, but each business domain (e.g. the `htmltopdf` domain) is isolated inside a distinct module.

## Consequences
- Single binary deployments, sharing database pools, which simplifies hosting.
- Clear logical module boundaries. If one module grows excessively, it can be decoupled into a microservice without major structural refactoring.
