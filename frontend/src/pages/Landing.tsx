import { Link } from "react-router-dom";
import { motion } from "framer-motion";
import { Hexagon, ArrowRight, Boxes, Bot, Wallet, Terminal, Shield, Gauge, ChevronDown, Check } from "lucide-react";
import { Reveal } from "../components/Reveal";
import { Button } from "../components/ui";

const fade = { initial: { opacity: 0, y: 8 }, animate: { opacity: 1, y: 0 }, transition: { duration: 0.45, ease: [0.22, 1, 0.36, 1] as const } };

function DashboardPreview() {
  return (
    <div className="overflow-hidden rounded-lg border border-line bg-surface text-left shadow-card" aria-label="Nexora dashboard preview">
      <div className="flex items-center gap-2 border-b border-line px-4 py-3">
        <span className="h-2.5 w-2.5 rounded-full bg-elevated" /><span className="h-2.5 w-2.5 rounded-full bg-elevated" /><span className="h-2.5 w-2.5 rounded-full bg-elevated" />
        <span className="ml-3 font-mono text-xs text-faint">app.nexora.cloud/dashboard</span>
        <span className="ml-auto font-mono text-[11px] text-success">● running</span>
      </div>
      <div className="grid grid-cols-3 gap-4 p-4 md:p-6">
        {[{ l: "Wallet balance", v: "Rp125.000", s: "IDR" }, { l: "Active containers", v: "4", s: "of 6" }, { l: "AI tokens today", v: "48.210", s: "tokens" }].map((c) => (
          <div key={c.l} className="rounded-lg border border-line bg-elevated p-4">
            <p className="text-xs text-muted">{c.l}</p>
            <p className="tabular mt-2 font-mono text-lg text-ink md:text-2xl">{c.v}</p>
            <p className="mt-1 font-mono text-[11px] text-faint">{c.s}</p>
          </div>
        ))}
      </div>
      <div className="px-4 pb-4 md:px-6 md:pb-6">
        <div className="rounded-lg border border-line bg-elevated p-4">
          <div className="flex items-center justify-between"><p className="text-sm text-ink">Spending, last 14 days</p><p className="font-mono text-xs text-muted">Rp86.400 total</p></div>
          <svg viewBox="0 0 560 140" className="mt-4 w-full" role="img" aria-label="Spending chart preview">
            <g stroke="rgba(245,247,255,0.08)"><line x1="0" y1="35" x2="560" y2="35" /><line x1="0" y1="70" x2="560" y2="70" /><line x1="0" y1="105" x2="560" y2="105" /></g>
            <polyline points="0,110 70,96 140,102 210,78 280,84 350,58 420,66 490,40 560,30" fill="none" stroke="#8B7CFF" strokeWidth="2" />
            <circle cx="560" cy="30" r="3.5" fill="#8B7CFF" />
          </svg>
          <div className="mt-2 flex justify-between font-mono text-[11px] text-faint"><span>1 Dec</span><span>7 Dec</span><span>14 Dec</span></div>
        </div>
      </div>
    </div>
  );
}

const PLANS = [
  { name: "Starter", price: "Rp0", per: "to start", items: ["1 container, 0.5 CPU / 512 MB", "Rp10.000 minimum top up", "Community AI models", "Usage dashboard"] },
  { name: "Builder", price: "Rp50.000", per: "credit pack", items: ["Up to 6 containers", "2 CPU / 2 GB per container", "All AI marketplace models", "API keys and usage billing"] },
  { name: "Team", price: "Rp250.000", per: "credit pack", items: ["Up to 25 containers", "Priority deploy queue", "Admin dashboard and audit log", "Shared wallet and roles"] },
];
const FAQS = [
  { q: "How does top up work?", a: "Top up your wallet in rupiah, starting at Rp10.000. Payments go through the Sumopod Managed Payment sandbox (QRIS) while it is in sandbox mode, or the mock provider in local development. Your balance is credited exactly once per payment." },
  { q: "What can I deploy?", a: "Any public Docker image, or one of the provided templates: Nginx, Node.js, Python, PostgreSQL, Redis, or a static web server. Every container runs with CPU, memory, and PID limits." },
  { q: "How is AI billed?", a: "AI requests are billed by tokens used, from your wallet. The estimated cost is reserved before the request runs, then reconciled against the actual usage." },
  { q: "Do I need a credit card?", a: "No. Top up with QRIS through the payment provider. There is no card on file." },
  { q: "Can I use my own AI provider key?", a: "Provider keys are configured by an admin on the backend and are never exposed to the browser. The playground and API keys go through Nexora billing." },
];

export function Landing() {
  return (
    <div className="min-h-screen bg-bg text-ink">
      <header className="sticky top-0 z-40 border-b border-line bg-bg/95 backdrop-blur">
        <div className="mx-auto flex h-14 max-w-6xl items-center gap-6 px-4 md:px-8">
          <Link to="/" className="flex items-center gap-2 text-base font-medium"><Hexagon size={20} strokeWidth={1.5} className="text-accent" />Nexora</Link>
          <nav className="hidden items-center gap-6 text-sm text-muted md:flex">
            <a href="#infrastructure" className="hover:text-ink">Infrastructure</a>
            <a href="#ai" className="hover:text-ink">AI Marketplace</a>
            <a href="#pricing" className="hover:text-ink">Pricing</a>
            <a href="#faq" className="hover:text-ink">FAQ</a>
          </nav>
          <div className="ml-auto flex items-center gap-2">
            <Link to="/login" className="rounded-lg px-3 py-2 text-sm text-muted hover:text-ink">Log in</Link>
            <Link to="/register"><Button size="sm">Get started</Button></Link>
          </div>
        </div>
      </header>

      <main>
        <section className="mx-auto max-w-6xl px-4 pb-16 pt-24 md:px-8 md:pt-32">
          <motion.div {...fade}>
            <h1 className="max-w-3xl text-4xl font-medium leading-[1.05] tracking-[-0.02em] md:text-6xl">Deploy anything. Build everything.</h1>
            <p className="mt-6 max-w-xl text-lg leading-8 text-muted">Your cloud infrastructure and AI ecosystem, unified in one powerful platform.</p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link to="/register"><Button className="h-12 px-5">Get started <ArrowRight size={16} strokeWidth={1.5} /></Button></Link>
              <Link to="/app"><Button variant="secondary" className="h-12 px-5">Explore platform</Button></Link>
            </div>
          </motion.div>
          <motion.div {...fade} transition={{ ...fade.transition, delay: 0.1 }} className="mt-16">
            <DashboardPreview />
            <p className="mt-3 font-mono text-xs text-faint">Dashboard preview, built in code</p>
          </motion.div>
        </section>

        <section className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">One wallet, one dashboard, everything you run</h2>
            <p className="mt-4 max-w-2xl text-muted">Nexora is a cloud platform for developers, students, and small teams. Top up once, deploy containers, and pay for AI by use, without juggling providers.</p></Reveal>
            <div className="mt-12 grid gap-4 md:grid-cols-3">
              {[{ i: Boxes, t: "Containers, without the ops work", d: "Pick a template or a public image, set limits, deploy. Start, stop, restart, and read logs from the dashboard." },
                { i: Bot, t: "AI models as a service", d: "Chat, coding, image, embedding, and speech models in one marketplace, billed by tokens from the same wallet." },
                { i: Wallet, t: "A wallet that is a ledger", d: "Every top up, purchase, and usage charge is an immutable ledger entry. Balances are never edited by hand." }].map((f) => (
                <Reveal key={f.t}><div className="rounded-lg border border-line bg-surface p-6"><f.i size={18} strokeWidth={1.5} className="text-accent" /><h3 className="mt-4 text-base font-medium">{f.t}</h3><p className="mt-2 text-sm leading-6 text-muted">{f.d}</p></div></Reveal>
              ))}
            </div>
          </div>
        </section>

        <section id="infrastructure" className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">Infrastructure that stays out of the way</h2>
            <p className="mt-4 max-w-2xl text-muted">Deploy in minutes, with limits you can see and costs you can predict.</p></Reveal>
            <div className="mt-12 grid gap-4 md:grid-cols-2">
              <Reveal><div className="rounded-lg border border-line bg-surface p-6">
                <div className="flex items-center justify-between"><span className="font-mono text-sm text-ink">web-api</span><span className="font-mono text-xs text-success">● Running</span></div>
                <div className="mt-4 space-y-2 font-mono text-[13px] text-muted">
                  <div className="flex justify-between"><span>Image</span><span className="text-ink">node:22-alpine</span></div>
                  <div className="flex justify-between"><span>CPU / Memory</span><span className="text-ink">1.0 / 512 MB</span></div>
                  <div className="flex justify-between"><span>Port</span><span className="text-ink">:8080</span></div>
                  <div className="flex justify-between"><span>Uptime</span><span className="text-ink">3d 4h</span></div>
                </div>
                <div className="mt-4 flex gap-2"><span className="rounded-md border border-line bg-elevated px-2 py-1 font-mono text-[11px] text-muted">$ deploy log</span><span className="rounded-md border border-line bg-elevated px-2 py-1 font-mono text-[11px] text-muted">container started in 4.2s</span></div>
              </div></Reveal>
              <div className="grid gap-4">
                {[{ i: Shield, t: "Limits by default", d: "CPU, memory, and PID limits on every container. No privileged containers, no host mounts." },
                  { i: Gauge, t: "Usage you can check", d: "CPU and memory per container, recorded over time, with logs a poll away." },
                  { i: Terminal, t: "Templates, not YAML", d: "Nginx, Node.js, Python, PostgreSQL, Redis, and static sites, ready to deploy." }].map((f) => (
                  <Reveal key={f.t}><div className="flex gap-4 rounded-lg border border-line bg-surface p-6"><f.i size={18} strokeWidth={1.5} className="mt-0.5 shrink-0 text-accent" /><div><h3 className="text-base font-medium">{f.t}</h3><p className="mt-1 text-sm leading-6 text-muted">{f.d}</p></div></div></Reveal>
                ))}
              </div>
            </div>
          </div>
        </section>

        <section id="ai" className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">AI marketplace, billed by use</h2>
            <p className="mt-4 max-w-2xl text-muted">Browse models by category, try them in the playground, and buy only what you use.</p></Reveal>
            <div className="mt-12 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {[{ n: "Nexora Chat", c: "Chat Models", p: "Rp150 / 1K tokens" }, { n: "Nexora Code", c: "Coding Assistants", p: "Rp220 / 1K tokens" }, { n: "Nexora Vision", c: "Image Generation", p: "Rp1.200 / image" }, { n: "Nexora Embed", c: "Embeddings", p: "Rp40 / 1K tokens" }].map((m) => (
                <Reveal key={m.n}><div className="rounded-lg border border-line bg-surface p-6"><Bot size={18} strokeWidth={1.5} className="text-accent" /><h3 className="mt-4 text-base font-medium">{m.n}</h3><p className="mt-1 text-sm text-muted">{m.c}</p><p className="tabular mt-4 font-mono text-[13px] text-ink">{m.p}</p></div></Reveal>
              ))}
            </div>
          </div>
        </section>

        <section id="pricing" className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">Pricing</h2><p className="mt-4 max-w-2xl text-muted">Credit packs, not subscriptions you forget about. Containers and AI draw from the same balance.</p></Reveal>
            <div className="mt-12 grid gap-4 md:grid-cols-3">
              {PLANS.map((p) => (
                <Reveal key={p.name}><div className="flex h-full flex-col rounded-lg border border-line bg-surface p-6">
                  <h3 className="text-base font-medium">{p.name}</h3>
                  <p className="tabular mt-4 font-mono text-3xl">{p.price}</p><p className="mt-1 text-sm text-muted">{p.per}</p>
                  <ul className="mt-6 flex-1 space-y-2.5">{p.items.map((i) => <li key={i} className="flex gap-2 text-sm text-muted"><Check size={16} strokeWidth={1.5} className="mt-0.5 shrink-0 text-success" />{i}</li>)}</ul>
                  <Link to="/register" className="mt-8"><Button variant="secondary" className="w-full">Choose {p.name}</Button></Link>
                </div></Reveal>
              ))}
            </div>
          </div>
        </section>

        <section className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">Why Nexora</h2></Reveal>
            <div className="mt-12 grid gap-4 md:grid-cols-3">
              {[{ t: "Built for small teams", d: "Students and startups get the same dashboard as a platform team, without a platform team." },
                { t: "Costs you can audit", d: "Every charge links to a ledger entry, a container, or an AI request. Nothing is a black box." },
                { t: "Developer first", d: "API keys, a documented REST API, and a playground that shows tokens and cost per request." }].map((f) => (
                <Reveal key={f.t}><div className="rounded-lg border border-line bg-surface p-6"><h3 className="text-base font-medium">{f.t}</h3><p className="mt-2 text-sm leading-6 text-muted">{f.d}</p></div></Reveal>
              ))}
            </div>
          </div>
        </section>

        <section className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><div className="rounded-lg border border-line bg-surface p-8 md:p-12">
              <h2 className="text-2xl font-medium md:text-3xl">For developers</h2>
              <p className="mt-4 max-w-2xl text-muted">Create an API key, call the REST API, and check usage in the dashboard. The same endpoints power the playground and the marketplace.</p>
              <div className="mt-8 overflow-x-auto rounded-lg border border-line bg-bg p-4 font-mono text-[13px] leading-7 text-muted">
                <p><span className="text-success">POST</span> /api/v1/containers</p>
                <p><span className="text-success">POST</span> /api/v1/ai/chat</p>
                <p><span className="text-success">GET</span> /api/v1/wallet/transactions</p>
              </div>
              <Link to="/app/docs" className="mt-6 inline-block"><Button variant="secondary">Read the docs</Button></Link>
            </div></Reveal>
          </div>
        </section>

        <section id="faq" className="border-t border-line">
          <div className="mx-auto max-w-6xl px-4 py-20 md:px-8">
            <Reveal><h2 className="text-2xl font-medium md:text-3xl">FAQ</h2></Reveal>
            <div className="mt-8 divide-y divide-line border-y border-line">
              {FAQS.map((f) => (
                <details key={f.q} className="group py-5">
                  <summary className="flex cursor-pointer list-none items-center justify-between gap-4 text-base font-medium">{f.q}<ChevronDown size={16} strokeWidth={1.5} className="shrink-0 text-muted transition-transform group-open:rotate-180" /></summary>
                  <p className="mt-3 max-w-3xl text-sm leading-6 text-muted">{f.a}</p>
                </details>
              ))}
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t border-line">
        <div className="mx-auto flex max-w-6xl flex-col gap-8 px-4 py-12 md:flex-row md:items-start md:justify-between md:px-8">
          <div><p className="flex items-center gap-2 text-base font-medium"><Hexagon size={20} strokeWidth={1.5} className="text-accent" />Nexora</p><p className="mt-2 max-w-xs text-sm text-muted">Your infrastructure. Your intelligence. One platform.</p></div>
          <div className="flex gap-12 text-sm">
            <div><p className="mb-3 text-faint">Product</p><ul className="space-y-2 text-muted"><li><a href="#infrastructure" className="hover:text-ink">Containers</a></li><li><a href="#ai" className="hover:text-ink">AI Marketplace</a></li><li><a href="#pricing" className="hover:text-ink">Pricing</a></li></ul></div>
            <div><p className="mb-3 text-faint">Account</p><ul className="space-y-2 text-muted"><li><Link to="/login" className="hover:text-ink">Log in</Link></li><li><Link to="/register" className="hover:text-ink">Register</Link></li><li><Link to="/app/docs" className="hover:text-ink">Documentation</Link></li></ul></div>
          </div>
        </div>
        <div className="border-t border-line py-4 text-center font-mono text-xs text-faint">Nexora Cloud MVP. Sumopod is a functional reference only; no Sumopod branding is used.</div>
      </footer>
    </div>
  );
}
