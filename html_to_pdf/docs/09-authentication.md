# 09 - API Key Authentication

All rendering endpoints require credentials passed in requests.

---

## 1. Hashing and Key Security (One-Way Hashing)
To prevent plain-text credential leaks, we implement cryptographic masking:
- When a key is created, we generate a random plaintext credential string: `key_live_[random_uuid]`.
- This raw key is returned **exactly once** in the creation response. It cannot be recovered.
- The server computes and stores only the **SHA-256 hash** of the key (`key_hash`) in the database.
- When authorizing client requests, we hash the incoming header value and query the database for a match. If the database is compromised, attacker cannot reconstruct the plaintext keys.

---

## 2. API Key Middleware Pipeline
Each incoming HTTP request runs through the authentication middleware:
1. Verifies the `X-API-Key` header exists. If missing: returns `401 Unauthorized`.
2. Computes the SHA-256 hash of the header token and queries PostgreSQL. If not found: returns `401 Unauthorized`.
3. Checks if the key status is `active`.
4. Checks if the current time is past the key expiration `expires_at`.
5. Updates the `last_used_at` timestamp in the database asynchronously.
6. Attaches the client's tier (e.g. pro, enterprise) to Fiber context locals.
