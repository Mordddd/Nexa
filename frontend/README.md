# Nexora Cloud — Frontend

React 19 + TypeScript + Vite + Tailwind CSS (dark-first) frontend for Nexora Cloud, a Sumopod-inspired cloud + AI marketplace MVP.

## Design direction (unslop)

Direction, from `~/workspace/custom-skills/unslop/SKILL.md` (Damir Sokolovsky, CC-BY-4.0):

- Product: a cloud + AI platform for developers, students, and small teams, to deploy containers and use AI models from one wallet.
- Character: calm, exact, technical.
- World: a server room at night — instruments, terminals, status lights.
- Moments: the usage chart (one accent line) and the code-built dashboard preview in the hero.
- Signature: mono figures and a small live status dot.

Applied as: quiet chrome, one accent `#8B7CFF`, no purple-gradient page backgrounds, no glows, no gradient text, no emoji icons (Lucide only, 16/18px, 1.5 stroke), Inter for UI + JetBrains Mono for technical data, 4px spacing, sentence-case labels, no hype copy ("AI-powered" etc.), motion limited to transform/opacity with `prefers-reduced-motion` respected.

## Run

```bash
cp .env.example .env   # set VITE_API_URL, default http://localhost:8080/api/v1
npm install
npm run dev            # http://localhost:5173
npm run build          # tsc + vite build -> dist/
npm run preview        # serve the production build
```

## Docker

```bash
docker build -t nexora-frontend .
docker run -p 8080:80 nexora-frontend
```

`VITE_API_URL` is baked in at build time (Vite). For a different API URL, rebuild with `--build-arg VITE_API_URL=...`.

## Routes

- `/` landing, `/login`, `/register`, `/forgot-password`, `/reset-password`
- `/app` dashboard, `/app/containers`, `/app/containers/:id`, `/app/deploy`, `/app/templates`
- `/app/playground`, `/app/marketplace`, `/app/api-keys`
- `/app/wallet`, `/app/topup`, `/app/transactions`
- `/app/profile`, `/app/settings`, `/app/notifications`, `/app/docs`
- `/admin` (role ADMIN only)

## Auth

Access token is kept in memory (Zustand) and sent as `Authorization: Bearer`. Refresh tokens are HttpOnly cookies: on a 401 the client calls `POST /auth/refresh` once and retries. No token is stored in localStorage.

## Payments

Top up: `POST /wallet/topups` then `POST /payments/create`. The payment card shows `payment_link_url` / `payment_code` (QRIS, Sumopod sandbox). A mock-confirm button appears only when the provider is `mock`, and is labelled as dev-only.

## Notes / blockers

- The backend must be running for real data. Without it, pages show an error state with a retry button; dashboard metrics are never hardcoded.
- No Sumopod credentials are in this repo. The backend needs `SUMOPOD_API_KEY` for the real sandbox; otherwise it serves the mock provider.
- The `/notifications` endpoint is optional; if the backend does not implement it, the page shows an empty state.
