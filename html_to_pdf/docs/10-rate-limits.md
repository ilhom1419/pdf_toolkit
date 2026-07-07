# 10 - Rate Limiting & Abuse Protection

We protect resources from spammers and DoS attacks using Redis-based dynamic rate limits and temporary flood bans.

---

## 1. Dynamic Rate Limiting (Tier-Based)
Request capacity is dynamically allocated based on the API Key's tier:
- **Free**: 30 requests/minute, max 2 concurrent renders, max queue size of 5.
- **Pro**: 300 requests/minute, max 10 concurrent renders, max queue size of 50.
- **Enterprise**: 5000 requests/minute, max 50 concurrent renders, max queue size of 500.

Client rate metrics are recorded in Redis sliding windows using atomic transactions.

---

## 2. Temporary Flood Ban
If a client repeatedly makes requests after exceeding their limits:
- The system increments the `violation:<key_hash>` counter in Redis.
- Based on the infraction count, we block the API key for increasing durations:
  - 1-2 limit breaches: **1 minute** block.
  - 3-4 limit breaches: **5 minute** block.
  - 5 or more limit breaches: **1 hour** block.
- During a ban, requests reject immediately with `429 Too Many Requests` at the Redis level, saving database and rendering engine cycles.
