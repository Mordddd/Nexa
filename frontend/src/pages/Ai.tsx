import { useMemo, useRef, useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Bot, Copy, Trash2, Send, KeyRound, Plus } from "lucide-react";
import { get, post, del, unwrapList } from "../lib/api";
import { toast } from "../lib/store";
import { formatIDR, formatNumber, formatDate, statusTone } from "../lib/format";
import { Button, Card, Input, Label, PageHeader, Skeleton, Badge, EmptyState } from "../components/ui";
import type { AiModel, AiUsageRow, ChatMessage, AiApiKey } from "../lib/types";

export function PlaygroundPage() {
  const qc = useQueryClient();
  const modelsQ = useQuery({ queryKey: ["ai-models"], queryFn: () => get<AiModel[] | { items: AiModel[] }>("/ai/models") });
  const usageQ = useQuery({ queryKey: ["ai-usage"], queryFn: () => get<AiUsageRow[] | { items: AiUsageRow[] }>("/ai/usage") });
  const walletQ = useQuery({ queryKey: ["wallet"], queryFn: () => get<{ balance: number }>("/wallet") });
  const models = unwrapList(modelsQ.data).filter((m) => m.enabled !== false);
  const [modelId, setModelId] = useState("");
  const [input, setInput] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [lastUsage, setLastUsage] = useState<{ input_tokens: number; output_tokens: number; cost: number } | null>(null);
  const bottomRef = useRef<HTMLDivElement>(null);

  const selected = models.find((m) => m.id === modelId) || models[0];
  const chat = useMutation({
    mutationFn: async (msgs: ChatMessage[]) => {
      const res = await post<{ content?: string; message?: { content?: string }; choices?: { message?: { content?: string } }[]; input_tokens?: number; output_tokens?: number; cost?: number; usage?: { input_tokens?: number; output_tokens?: number; cost?: number } }>("/ai/chat", { model_id: selected?.id, messages: msgs });
      const content = res.content || res.message?.content || res.choices?.[0]?.message?.content || "";
      const u = { input_tokens: res.usage?.input_tokens ?? res.input_tokens ?? 0, output_tokens: res.usage?.output_tokens ?? res.output_tokens ?? 0, cost: res.usage?.cost ?? res.cost ?? 0 };
      return { content, usage: u };
    },
    onSuccess: ({ content, usage }) => {
      setMessages((m) => [...m, { role: "assistant", content }]);
      setLastUsage(usage);
      qc.invalidateQueries({ queryKey: ["ai-usage"] });
      qc.invalidateQueries({ queryKey: ["wallet"] });
      window.setTimeout(() => bottomRef.current?.scrollIntoView({ behavior: "smooth" }), 50);
    },
    onError: (e) => toast.error("AI request failed", e instanceof Error ? e.message : ""),
  });

  function send() {
    const text = input.trim();
    if (!text || !selected || chat.isPending) return;
    const msgs: ChatMessage[] = [...messages, { role: "user", content: text }];
    setMessages(msgs);
    setInput("");
    chat.mutate(msgs);
  }
  const usage = unwrapList(usageQ.data);
  const totalCost = usage.reduce((s, u) => s + (u.cost || 0), 0);
  const totalTokens = usage.reduce((s, u) => s + (u.input_tokens || 0) + (u.output_tokens || 0), 0);

  return (
    <div>
      <PageHeader title="AI Playground" body="Send a prompt to a model. Usage is billed from your wallet." />
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="flex flex-col p-6 lg:col-span-2">
          <div className="flex flex-wrap items-center gap-3">
            <Label htmlFor="model" className="mb-0">Model</Label>
            {modelsQ.isPending ? <Skeleton className="h-10 w-64" /> : models.length === 0 ? <span className="text-sm text-muted">No models are available. Ask an admin to configure a provider.</span> : (
              <select id="model" value={selected?.id || ""} onChange={(e) => setModelId(e.target.value)} className="h-10 min-w-64 rounded-lg border border-line bg-elevated px-3 text-sm">
                {models.map((m) => <option key={m.id} value={m.id}>{m.name} — {m.model_identifier || m.id}</option>)}
              </select>
            )}
            <div className="ml-auto flex gap-2"><Button size="sm" variant="secondary" onClick={() => { setMessages([]); setLastUsage(null); }}>Clear</Button></div>
          </div>
          <div className="mt-6 min-h-72 flex-1 space-y-4 overflow-y-auto">
            {messages.length === 0 && <EmptyState icon={<Bot size={20} strokeWidth={1.5} />} title="Start a conversation" body="Pick a model above, type a prompt, and send it. Responses, tokens, and cost are recorded." />}
            {messages.map((m, i) => (
              <div key={i} className={m.role === "user" ? "ml-auto max-w-[85%] rounded-lg bg-elevated p-4 text-sm leading-6" : "max-w-[85%] rounded-lg border border-line bg-surface p-4 text-sm leading-6"}>
                <p className="mb-1 font-mono text-[11px] text-faint">{m.role === "user" ? "You" : selected?.name || "Assistant"}</p>
                <p className="whitespace-pre-wrap">{m.content}</p>
                {m.role === "assistant" && <button onClick={() => { navigator.clipboard.writeText(m.content); toast.success("Copied"); }} className="mt-2 inline-flex items-center gap-1.5 text-xs text-muted hover:text-ink"><Copy size={13} strokeWidth={1.5} />Copy response</button>}
              </div>
            ))}
            {chat.isPending && <p className="text-sm text-muted">Generating response…</p>}
            <div ref={bottomRef} />
          </div>
          <div className="mt-6 flex gap-2">
            <Input value={input} onChange={(e) => setInput(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); send(); } }} placeholder="Type a prompt" aria-label="Prompt" disabled={!selected} />
            <Button onClick={send} disabled={chat.isPending || !selected || !input.trim()}><Send size={16} strokeWidth={1.5} />Send</Button>
          </div>
        </Card>
        <div className="space-y-4">
          <Card className="p-6">
            <h2 className="text-base font-medium">Usage</h2>
            <dl className="mt-4 space-y-3 font-mono text-sm">
              <div className="flex justify-between"><dt className="text-muted">Wallet balance</dt><dd>{formatIDR(walletQ.data?.balance ?? 0)}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Last request</dt><dd>{lastUsage ? `${formatNumber(lastUsage.input_tokens + lastUsage.output_tokens)} tokens` : "—"}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Last cost</dt><dd>{lastUsage ? formatIDR(lastUsage.cost) : "—"}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Total tokens</dt><dd>{formatNumber(totalTokens)}</dd></div>
              <div className="flex justify-between"><dt className="text-muted">Total AI cost</dt><dd>{formatIDR(totalCost)}</dd></div>
            </dl>
            <p className="mt-4 text-[13px] leading-5 text-faint">Cost is reserved before the request runs, then reconciled against actual usage.</p>
          </Card>
          <Card className="p-6">
            <h2 className="text-base font-medium">Recent AI usage</h2>
            {usage.length === 0 ? <p className="mt-3 text-sm text-muted">No AI requests yet.</p> : (
              <ul className="mt-3 space-y-2 font-mono text-xs text-muted">{usage.slice(0, 6).map((u, i) => <li key={u.id || i} className="flex justify-between gap-2"><span>{u.model_id || u.model || "model"}</span><span>{formatNumber((u.input_tokens || 0) + (u.output_tokens || 0))} tok · {formatIDR(u.cost)}</span></li>)}</ul>
            )}
          </Card>
        </div>
      </div>
    </div>
  );
}

export function MarketplacePage() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ["products"], queryFn: () => get<import("../lib/types").Product[] | { items: import("../lib/types").Product[] }>("/marketplace/products") });
  const subsQ = useQuery({ queryKey: ["subscriptions"], queryFn: () => get<import("../lib/types").Subscription[] | { items: import("../lib/types").Subscription[] }>("/marketplace/subscriptions") });
  const [cat, setCat] = useState("All");
  const [busy, setBusy] = useState<string | null>(null);
  const products = unwrapList(q.data).filter((p) => p.enabled !== false);
  const cats = useMemo(() => ["All", ...Array.from(new Set(products.map((p) => p.category || "AI API Services")))], [products]);
  const shown = cat === "All" ? products : products.filter((p) => (p.category || "AI API Services") === cat);
  const subs = unwrapList(subsQ.data);

  async function purchase(id: string, name: string) {
    setBusy(id);
    try { await post("/marketplace/purchase", { product_id: id }); toast.success("Purchased", `${name} is now active on your account.`); qc.invalidateQueries({ queryKey: ["subscriptions"] }); qc.invalidateQueries({ queryKey: ["wallet"] }); }
    catch (e) { toast.error("Purchase failed", e instanceof Error ? e.message : ""); }
    finally { setBusy(null); }
  }
  if (q.isPending) return <div className="grid gap-4 md:grid-cols-3">{[0, 1, 2].map((i) => <Skeleton key={i} className="h-48" />)}</div>;
  if (q.error) return <EmptyState icon={<Bot size={20} strokeWidth={1.5} />} title="Marketplace could not load" body={q.error instanceof Error ? q.error.message : "The API did not respond."} action={<Button onClick={() => q.refetch()}>Retry</Button>} />;
  return (
    <div>
      <PageHeader title="Marketplace" body="AI services by category. Prices are charged to your wallet." />
      <div className="mb-6 flex flex-wrap gap-2">{cats.map((c) => <button key={c} onClick={() => setCat(c)} className={c === cat ? "rounded-lg bg-accent px-3 py-1.5 text-[13px] font-medium text-white" : "rounded-lg border border-line bg-surface px-3 py-1.5 text-[13px] text-muted hover:text-ink"}>{c}</button>)}</div>
      {shown.length === 0 ? <EmptyState icon={<Bot size={20} strokeWidth={1.5} />} title="No products in this category" body="Try another category, or ask an admin to publish a product." /> : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {shown.map((p) => (
            <Card key={p.id} className="flex flex-col p-6">
              <div className="flex items-start justify-between gap-3"><h2 className="text-base font-medium">{p.name}</h2><Badge tone="muted">{p.category || p.product_type || p.type || "AI"}</Badge></div>
              <p className="mt-2 flex-1 text-sm leading-6 text-muted">{p.description}</p>
              {p.model_identifier && <p className="mt-3 font-mono text-xs text-faint">{p.model_identifier}{p.provider ? ` · ${p.provider}` : ""}</p>}
              <p className="tabular mt-4 font-mono text-lg">{formatIDR(p.price)}</p>
              <Button className="mt-4 w-full" variant="secondary" disabled={busy === p.id} onClick={() => purchase(p.id, p.name)}>{busy === p.id ? "Purchasing…" : "Purchase"}</Button>
            </Card>
          ))}
        </div>
      )}
      <Card className="mt-8 p-6">
        <h2 className="text-base font-medium">Your subscriptions</h2>
        {subs.length === 0 ? <p className="mt-3 text-sm text-muted">No active subscriptions.</p> : (
          <ul className="mt-4 divide-y divide-line">{subs.map((s) => <li key={s.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm"><span>{s.product?.name || s.product_id}</span><span className="flex items-center gap-3"><Badge tone={statusTone(s.status)}>{s.status}</Badge><span className="font-mono text-xs text-faint">{s.expires_at ? `until ${formatDate(s.expires_at)}` : ""}</span></span></li>)}</ul>
        )}
      </Card>
    </div>
  );
}

export function ApiKeysPage() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ["api-keys"], queryFn: () => get<AiApiKey[] | { items: AiApiKey[] }>("/ai/api-keys") });
  const [name, setName] = useState("");
  const [newKey, setNewKey] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const keys = unwrapList(q.data);
  async function create() {
    if (!name.trim()) { setError("Enter a name for the key."); return; }
    setError(""); setBusy(true);
    try { const k = await post<AiApiKey>("/ai/api-keys", { name: name.trim() }); setNewKey(k.key || null); setName(""); qc.invalidateQueries({ queryKey: ["api-keys"] }); toast.success("API key created", "Copy it now. It will not be shown again."); }
    catch (e) { setError(e instanceof Error ? e.message : "Create failed"); }
    finally { setBusy(false); }
  }
  async function revoke(id: string) {
    if (!window.confirm("Revoke this API key? Requests using it will stop working.")) return;
    try { await del(`/ai/api-keys/${id}`); toast.success("API key revoked"); qc.invalidateQueries({ queryKey: ["api-keys"] }); }
    catch (e) { toast.error("Revoke failed", e instanceof Error ? e.message : ""); }
  }
  return (
    <div>
      <PageHeader title="API Keys" body="Keys call Nexora APIs and are billed to your wallet. Keys are stored hashed on the backend." />
      {newKey && (
        <Card className="mb-4 border-warning/30 bg-warning/5 p-6">
          <h2 className="text-base font-medium text-warning">Copy your new key now</h2>
          <p className="mt-1 text-sm text-muted">It is shown in full only once.</p>
          <p className="mt-3 break-all rounded-lg bg-bg p-3 font-mono text-sm">{newKey}</p>
          <Button className="mt-4" variant="secondary" size="sm" onClick={() => { navigator.clipboard.writeText(newKey); toast.success("Copied"); }}>Copy key</Button>
        </Card>
      )}
      <Card className="mb-4 p-6">
        <div className="flex flex-wrap items-end gap-3">
          <div className="min-w-64 flex-1"><Label htmlFor="key-name">Key name</Label><Input id="key-name" value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. production" /></div>
          <Button onClick={create} disabled={busy}><Plus size={16} strokeWidth={1.5} />Create key</Button>
        </div>
        {error && <p className="mt-3 text-sm text-error">{error}</p>}
      </Card>
      <Card className="p-6">
        {q.isPending ? <Skeleton className="h-24" /> : keys.length === 0 ? <p className="text-sm text-muted">No API keys yet.</p> : (
          <ul className="divide-y divide-line">{keys.map((k) => (
            <li key={k.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
              <span className="flex items-center gap-3"><KeyRound size={16} strokeWidth={1.5} className="text-muted" /><span>{k.name}</span><span className="font-mono text-xs text-faint">{k.prefix || k.id.slice(0, 12)}…</span></span>
              <span className="flex items-center gap-3"><span className="font-mono text-xs text-faint">Last used {k.last_used_at ? formatDate(k.last_used_at) : "never"}</span>{k.revoked_at ? <Badge tone="error">Revoked</Badge> : <Button size="sm" variant="danger" onClick={() => revoke(k.id)}><Trash2 size={14} strokeWidth={1.5} />Revoke</Button>}</span>
            </li>
          ))}</ul>
        )}
      </Card>
    </div>
  );
}
