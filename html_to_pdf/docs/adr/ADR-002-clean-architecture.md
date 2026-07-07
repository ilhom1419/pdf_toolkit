# ADR-002 - Clean Architecture Principles

## Context
We need to decouple core business processes (PDF generation logic, API key quotas) from the HTTP layer (Fiber framework), SQL databases (PostgreSQL), and cloud storage adapters. Decoupling facilitates maintenance, testing, and replacement of infrastructure dependencies.

## Decision
We structured the codebase using **Clean Architecture** patterns. Modules are split into logical layers: Domain, UseCase, Delivery, and Infrastructure. Dependencies point inward; core layers interface with external components solely through abstract ports.

## Consequences
- Core use cases are mockable and easily covered by unit tests.
- Changing database backends or HTTP frameworks (e.g. to Gin or Echo) requires rewriting infrastructure adapters without altering core business rules.
