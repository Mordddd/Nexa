# NEXORA CLOUD
Your infrastructure. Your intelligence. One platform.

Cloud + AI marketplace MVP inspired by Sumopod's business model (functional reference only, no Sumopod branding/assets copied). Go backend, React+Vite frontend, PostgreSQL, Redis.

## Quick start (local dev, no Docker/Postgres needed)
```bash
cd backend && go run ./cmd/api        # :8080, SQLite fallback, mock payment + mock AI + simulated containers
cd frontend && npm install && npm run dev   # :5173, VITE_API_URL=http://localhost:8080/api/v1
```
Admin seed: admin@nexora.local / Admin123! (change in production).

## Deploy (real Postgres/Redis)
```bash
docker compose up --build
# api :8080, web :4173, postgres :5432, redis :6379
```

## Verified journey (9 Dec 2026, main-agent re-run, SQLite fallback)
- `go vet ./...` pass, `go test ./...` pass (6/6 auth tests)
- `npm run build` pass, 0 TS errors, preview `/` 200
- Register > login > wallet 0 > top-up Rp50.000 mock > duplicate confirm ignored > balance exactly Rp50.000
- Deploy nginx template > Running (simulated) > logs + usage returned
- AI chat nexora-chat: 7 in / 53 out tokens, cost Rp16, reserved Rp46, refunded Rp30, balance Rp49.984
- Admin analytics works, normal user GET /admin/analytics = 403

## Docs
- IMPLEMENTATION_PLAN.md, ARCHITECTURE.md, PROGRESS.md, BLOCKERS.md
- backend/openapi.yaml (OpenAPI 3.1), backend/README.md, frontend/README.md
- .env.example (never commit real credentials)

## Limitations (see BLOCKERS.md)
Sumopod live sandbox not exercised (no key yet), AI is mock unless OPENAI_API_KEY set, containers are simulated in this VM (DockerRuntime exists, needs a Docker host), Postgres path not live-tested here.
