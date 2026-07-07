# ADR-009 - Dynamic Rate Limiting & Flood Ban

## Context
Clients belong to different payment tiers (Free, Pro, Enterprise) and need appropriate usage limits. Spammers and faulty client loops could flood the service, denying service to other paying users.

## Decision
We implemented a Redis-backed **Dynamic Rate Limiter** and a progressive **Flood Ban** mechanism.
- Checks request quotas against sliding window limits.
- Violations trigger an immediate `429 Too Many Requests` status.
- Repeated violations trigger a ban, scaling the block duration (1 min -> 5 min -> 1 hour).

## Consequences
- Protects downstream systems (like Playwright contexts and database pools) from flood spikes.
- Requires maintaining a highly available Redis cluster in production.
