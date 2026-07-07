# ADR-008 - One-Way Hashed API Key Authentication

## Context
Securing API access is necessary to authenticate clients. Storing API keys in plain text in the database is a security vulnerability because database leaks would compromise all client credentials.

## Decision
We implemented a one-way hashing schema. When creating an API key, we generate a random UUID-based token: `key_live_[uuid]`. We return this value to the user exactly once. In the database, we store only its **SHA-256 hash**. Incoming keys are hashed on the fly to verify matches.

## Consequences
- Database compromises do not leak plaintext API credentials.
- Users cannot recover lost keys; they must generate a new key.
- Hashing is fast, adding negligible overhead to request authentication.
