# Dwell

A production-grade, multi-tenant vacation rental & booking backend built in **Go** (Modular Monolith).

## Tech Stack
- **Language & HTTP:** Go (`net/http` stdlib)
- **Database:** PostgreSQL + PostGIS (geospatial search, `DATERANGE` exclusion constraints for double-booking prevention)
- **Cache & Locks:** Redis
- **Object Storage:** S3 / MinIO (local)

## Architecture
Domain-driven Modular Monolith under `internal/modules/`:
- `identity` — Auth, JWT + rotating refresh tokens, user settings
- `organizations` — Multi-tenancy & RBAC (`owner`, `manager`, `support`)
- `listings` — Properties, photos, amenities, dynamic calendar pricing
- `bookings` — Reservations, state machine, DB-level overlap guard
- `payments` — Payment intents, webhooks, double-entry ledger, org payouts
- `search` — PostGIS geo-queries & availability filtering
- `reviews` — Bidirectional reviews
- `messaging` — Guest-to-organization conversations
- `reports` — Trust & safety moderation
- `audit` — Immutable audit logs

See [TABLES.md](./TABLES.md) for the full database schema (20 tables) and [docs/API.md](./docs/API.md) for the API reference.

## Local Setup

1. Copy environment variables:
   ```sh
   cp .env.example .env
   ```
2. Start Postgres (PostGIS), Redis, and MinIO:
   ```sh
   make up
   ```
3. Run the API:
   ```sh
   make run
   ```
4. Health check:
   ```sh
   curl http://localhost:8080/health
   ```
