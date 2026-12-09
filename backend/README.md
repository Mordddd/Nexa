# NEXORA CLOUD — Backend

Go modular monolith (Gin + GORM) for the Nexora Cloud MVP: auth, wallet/ledger,
Sumopod Managed Payment Sandbox adapter, container deployment, AI marketplace,
admin and analytics.

## Quick start (local dev, no Postgres/Redis/Docker needed)

```bash
cd backend
go run ./cmd/api
# or: go build -o /tmp/nexora-api ./cmd/api && /tmp/nexora-api
```

Server listens on `:8080` (or `$PORT`). Health: `GET /healthz`.

Default dev behaviour, all documented and explicit:

- **Database:** SQLite fallback (`nexora-dev.db`) when `DATABASE_URL` is empty
  or `DATABASE_DRIVER=sqlite`. **SQLite is local-dev only; production is
  PostgreSQL** — set `DATABASE_URL=postgres://...` and
  `DATABASE_DRIVER=postgres`. The SQLite driver is `glebarez/sqlite`
  (modernc.org/sqlite, pure Go, no CGO), so `go run` works on Windows
  without a C compiler. The old `gorm.io/driver/sqlite` (mattn/go-sqlite3)
  failed on Windows with "Binary was compiled with 'CGO_ENABLED=0',
  go-sqlite3 requires cgo to work" and was removed 9 Dec 2026.
- **Redis:** in-memory fallback when `REDIS_URL` is empty (rate limiting,
  cache only — never financial records). Set `REDIS_URL` for real Redis.
- **Payments:** `MockPaymentProvider` is the default when `SUMOPOD_API_KEY`
  is empty. Mock top-ups are confirmed via the dev-only
  `POST /api/v1/payments/mock/confirm`. The mock never pretends to be real.
  With a Sumopod sandbox key, `SumopodSandboxProvider` calls the verified
  endpoint `POST https://api-pay-sandbox.sumopod.com/api/v1/payments`
  with `X-Api-Key`, body
  `{order_id, amount, currency:"IDR", payment_method_type_code:"QRIS"}`.
  QRIS fee is 0.7% + Rp300 (recorded, not deducted from the user's wallet
  credit — the user is credited the full top-up amount).
- **Containers:** `SimulatedRuntime` (labelled `SIMULATED` in responses) when
  no Docker daemon is reachable; `DockerRuntime` (Docker Engine API over
  HTTP, no shell exec, no privileged containers, no host mounts, CPU/mem/PID
  limits) when `DOCKER_HOST` points at a reachable daemon.
- **AI:** `MockAIProvider` by default (deterministic, labelled `MOCK`, billed
  at seeded mock rates). Set `OPENAI_API_KEY` (and optionally
  `OPENAI_BASE_URL`) for the OpenAI-compatible provider. Provider keys stay
  server-side only.
- **Email:** console mailer in dev. Verification/reset tokens are printed to
  the server log; the API never claims an email was delivered.

## Seed admin

`ADMIN_EMAIL` / `ADMIN_PASSWORD` (defaults `admin@nexora.local` /
`Admin123!`). **Change in production.** Seeded AI models (9, across Chat,
Coding, Image, Embeddings, STT, TTS, Agents) and marketplace products (5)
are created idempotently on startup. Dashboard numbers are always computed
from DB queries — there are no hardcoded fake metrics.

## Full journey (curl, dev)

```bash
BASE=http://localhost:8080/api/v1
# register
curl -s -X POST $BASE/auth/register -H 'Content-Type: application/json' \
  -d '{"name":"Kei","email":"kei@example.com","password":"Password123","password_confirmation":"Password123"}'
# login -> save access_token as $TOK
curl -s -X POST $BASE/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"kei@example.com","password":"Password123"}'
# wallet
curl -s $BASE/wallet -H "Authorization: Bearer $TOK"
# top-up Rp50.000 (mock) -> save transaction.id
curl -s -X POST $BASE/wallet/topups -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"amount_idr":50000}'
# confirm mock payment (dev only)
curl -s -X POST $BASE/payments/mock/confirm -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"transaction_id":"<id>"}'
# deploy a container from a template
curl -s -X POST $BASE/containers -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"name":"web-1","template":"nginx"}'
# AI chat (mock model id from GET /ai/models)
curl -s -X POST $BASE/ai/chat -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' \
  -d '{"model_id":"nexora-chat","messages":[{"role":"user","content":"Hello Nexora"}]}'
# transactions / usage
curl -s "$BASE/wallet/transactions" -H "Authorization: Bearer $TOK"
curl -s "$BASE/ai/usage" -H "Authorization: Bearer $TOK"
```

## Money rules

- Integer IDR minor units only, never floats.
- Immutable ledger (`transactions`): every balance change has a ledger row;
  balances are never overwritten without one.
- Atomic credit: wallet update + transaction status change in one DB
  transaction; duplicate webhooks / mock confirms are deduped by
  `payment_webhook_events.event_id` and `transactions.idempotency_key`,
  so a payment is credited exactly once.
- AI billing: estimated cost is reserved (balance held, PENDING ledger row),
  the provider is called, actual tokens/cost are recorded in `ai_usage`,
  the reserve is reconciled and unused funds refunded.

## Auth rules

- JWT access token 15 min, refresh token rotation (SHA256 hash stored in DB,
  old token revoked on refresh), bcrypt cost 12, HttpOnly refresh cookie +
  `refresh_token` in JSON for API clients, login rate-limited (10/min/IP).

## Tests

```bash
go vet ./...
go test ./...
```

Tests use an in-memory SQLite DB and cover registration/login/refresh,
wallet atomic credit + duplicate-credit prevention, duplicate webhook
prevention, container ownership, and AI billing.

## Configuration

See `.env.example`. Never commit real credentials.

## Docker (deploy host)

```bash
docker compose up --build   # see workspace root docker-compose (main agent)
# or build the image directly:
docker build -t nexora-api .
docker run -e DATABASE_URL=postgres://... -e JWT_SECRET=... -p 8080:8080 nexora-api
```

## Blockers (honest)

- No Sumopod credentials have been provided yet, so the Sumopod adapter is
  implemented against the verified docs but has not been exercised against
  the live sandbox. Mock provider covers the full journey locally.
- No real AI provider key is configured, so AI chat uses the mock provider
  unless `OPENAI_API_KEY` is set.
- No Docker daemon in this VM, so containers run on the simulated runtime
  here; DockerRuntime is implemented and selected automatically when a
  daemon is reachable.
