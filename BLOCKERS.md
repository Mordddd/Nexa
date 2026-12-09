# NEXORA CLOUD - Blockers (honest, 9 Dec 2026)

1. Sumopod sandbox credentials NOT provided. Adapter implemented against verified docs (POST https://api-pay-sandbox.sumopod.com/api/v1/payments, X-Api-Key, QRIS, Svix webhook), but live sandbox NOT exercised. Mock provider covers the full journey locally. Required to resolve: Kei creates a Sandbox project in Sumopod Dashboard > Managed Payment and supplies API key + webhook secret/token via secure flow (never in chat).
2. No real AI provider key. AI chat uses MockAIProvider (labelled MOCK) unless OPENAI_API_KEY is set.
3. No Docker / Postgres / Redis in this VM. Containers ran on SimulatedRuntime, DB on SQLite fallback, cache in-memory. Postgres migrations + DockerRuntime compile and are present, but the Postgres/Docker paths were NOT live-tested here. Run `docker compose up` on a deploy host before calling those paths done.
4. Frontend Vite chunk >500kB warning - code-splitting not done yet.
5. Admin suspend is read-only in frontend (no suspend endpoint in API contract yet); settings toggles are local-only in this MVP.
