# NEXORA CLOUD - Implementation Plan (MVP, 1-2 days)

## Decision log (verified 9 Dec 2026)
- Stack: Go backend (Gin, GORM, golang-migrate style SQL files), React+Vite+TS+Tailwind frontend, PostgreSQL, Redis.
- Rust: OPTIONAL, NOT in MVP critical path. Only a small metrics-collector stub if time permits. Do NOT rewrite Go backend in Rust.
- Design: dark-first #080B14 / #101522 / #161D2D, primary #8B7CFF, secondary #55D6FF, Inter/Geist + JetBrains Mono. Unslop skill (workspace/custom-skills/unslop) MUST be applied to frontend: no purple gradient backgrounds, no glows, no emoji icons, quiet chrome, one accent, 4px spacing, Lucide icons only.
- Money: integer minor units (IDR cents = rupiah integer, no floats). Immutable ledger, atomic credit, idempotency_key on transactions, webhook dedup via payment_webhook_events.event_id.
- Auth: JWT access (15m) + refresh token rotation (hashed in DB, HttpOnly cookie + Authorization header fallback), bcrypt (Argon2id ideal, bcrypt acceptable for MVP with cost 12, documented), rate limit login.
- Sumopod Managed Payment Sandbox - VERIFIED from docs.sumopod.com (not invented):
  POST https://api-pay-sandbox.sumopod.com/api/v1/payments
  Headers: Content-Type: application/json, X-Api-Key: <project API key from Sumopod Dashboard > Managed Payment > Quick Start>
  Body: {"order_id":"INV-...","amount":50000,"currency":"IDR","payment_method_type_code":"QRIS"}
  Returns: payment_link_url, payment_code (per docs). QRIS only, fee 0.7% + Rp300. Sandbox = test data only, no KYC.
  Provider adapter interface required: CreatePayment / GetPaymentStatus / VerifyWebhook / CancelPayment.
  MockPaymentProvider is the default when SUMOPOD_API_KEY is empty. Mock NEVER pretends to be real in prod; it has an explicit /payments/mock/confirm dev-only endpoint.
  No Sumopod credentials have been provided by Kei yet - BLOCKER documented in BLOCKERS.md, adapter + mock are complete regardless.
- Containers: Docker Engine API abstraction. In this VM Docker is NOT installed; local dev uses Docker via docker-compose on the deploy host, and a SimulatedRuntime (explicitly labelled SIMULATED, with real Docker driver behind same interface) for demo when no Docker socket is present. HTTP handlers NEVER run shell commands. No privileged containers, no host mounts, CPU/mem/PID limits, ownership check on every op.
- AI: OpenAI-compatible provider adapter first. Default provider = MockAIProvider (deterministic, billed at mock rates, labelled MOCK). Real provider via OPENAI_BASE_URL / OPENAI_API_KEY env, never exposed to frontend. Billing: reserve estimated cost, execute, reconcile actual, refund unused reserve - all in one DB transaction + ledger entries.
- DB: PostgreSQL primary, migrations in backend/migrations/*.sql, UUIDs for external IDs. Redis for rate limit, payment temp state, container status cache, job queue (fallback to in-memory when REDIS_URL empty, documented).

## API contract (prefix /api/v1, JSON {data,error} envelope, request-id header)
Auth: POST /auth/register, /auth/login, /auth/refresh, /auth/logout, /auth/forgot-password, /auth/reset-password, /auth/verify-email (verify = token printed to console mailer in dev, never fake-delivered claim)
Wallet: GET /wallet, GET /wallet/transactions?page=&limit=, POST /wallet/topups {amount_idr}
Payments: POST /payments/create {transaction_id}, GET /payments/:id, POST /payments/webhooks/:provider (Sumopod + mock), POST /payments/mock/confirm (dev only)
Containers: GET /containers, POST /containers, GET /containers/:id, POST /containers/:id/start|stop|restart, DELETE /containers/:id, GET /containers/:id/logs, GET /containers/:id/usage
AI: GET /ai/models, POST /ai/chat {model_id, messages[]}, GET /ai/conversations, GET /ai/usage, POST /ai/api-keys, DELETE /ai/api-keys/:id, GET /ai/api-keys
Marketplace: GET /marketplace/products, GET /marketplace/products/:id, POST /marketplace/purchase {product_id}, GET /marketplace/subscriptions
Admin (role ADMIN only): GET /admin/users, GET /admin/transactions, GET /admin/containers, GET /admin/analytics, POST /admin/marketplace/products, PATCH /admin/marketplace/products/:id
Health: GET /healthz

## Tables (see ARCHITECTURE.md / migrations)
users, refresh_tokens, wallets, transactions, payment_sessions, payment_webhook_events, containers, container_logs, container_usage, ai_providers, ai_models, ai_api_keys, ai_usage, marketplace_products, subscriptions, notifications, audit_logs

## Phases
1 Foundation: repo, backend+frontend init, migrations, auth, dashboard shell
2 Core business: wallet/ledger, mock+Sumopod adapter, sandbox topup
3 Product: containers (Docker abstraction + templates nginx/node/python/postgres/redis/static), AI abstraction + Playground + billing
4 Polish: admin, notifications, analytics, responsive, unslop pass, animations (transform/opacity only)
5 Verification: migrations run, tests, full journey register>login>wallet>topup>deploy>AI>transactions, docs

## File boundaries (do NOT cross)
- backend agent: workspace/nexora-cloud/backend/** only
- frontend agent: workspace/nexora-cloud/frontend/** only
- root docs/compose: main agent only
