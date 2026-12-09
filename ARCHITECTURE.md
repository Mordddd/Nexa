# NEXORA CLOUD - Architecture

Modular monolith. Frontend React 19 + Vite + TS + Tailwind (workspace/nexora-cloud/frontend) talks only to Go backend (workspace/nexora-cloud/backend) at /api/v1. Backend is Gin + GORM, JWT access 15m + refresh rotation, bcrypt 12, integer-IDR ledger, atomic wallet credit, idempotency keys, webhook dedup.

Modules: auth, users, wallet, payments, containers, marketplace, ai, billing, notifications, admin, analytics. No business logic in handlers.

Payments: PaymentProvider interface. SumopodSandboxProvider (verified endpoint above) and MockPaymentProvider (default when no key). Webhook verifies Svix or X-Webhook-Token, credits exactly once.

Containers: Runtime interface. DockerRuntime (Docker Engine API, no shell, no privileged, no host mounts, CPU/mem/PID limits) and SimulatedRuntime (labelled SIMULATED). Templates: nginx, node, python, postgres, redis, static.

AI: AIProvider interface. OpenAI-compatible adapter and MockAIProvider. Chat reserves estimated cost, reconciles actual, refunds unused reserve. Nexora API keys stored as hash only.

Data: PostgreSQL primary, migrations in backend/migrations/0001_init.sql, UUID external IDs. Redis for rate-limit/cache/job state, in-memory fallback in dev. SQLite fallback is local-dev only.

Design: dark-first #080B14/#101522/#161D2D, accent #8B7CFF, Inter + JetBrains Mono, unslop skill applied (quiet chrome, 4px spacing, Lucide only, no gradients/glows/emoji).
