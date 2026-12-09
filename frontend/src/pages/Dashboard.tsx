import { useMemo } from "react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Boxes, Wallet, Receipt, ArrowUpCircle } from "lucide-react";
import { get, unwrapList } from "../lib/api";
import { useAnimatedNumber } from "../lib/hooks";
import { formatIDR, formatNumber, formatDate, timeAgo, statusTone } from "../lib/format";
import { Button, Card, PageHeader, Skeleton, Badge, EmptyState } from "../components/ui";
import { UsageChart } from "../components/UsageChart";
import type { Wallet as WalletT, Transaction, ContainerItem, AiUsageRow } from "../lib/types";

function Stat({ label, value, sub }: { label: string; value: number; sub: string }) {
  const animated = useAnimatedNumber(value);
  return (
    <Card className="p-6">
      <p className="text-sm text-muted">{label}</p>
      <p className="tabular mt-3 font-mono text-3xl text-ink">{formatIDR(Math.round(animated))}</p>
      <p className="mt-2 text-[13px] text-faint">{sub}</p>
    </Card>
  );
}
function CountStat({ label, value, sub }: { label: string; value: number; sub: string }) {
  const animated = useAnimatedNumber(value);
  return (
    <Card className="p-6">
      <p className="text-sm text-muted">{label}</p>
      <p className="tabular mt-3 font-mono text-3xl text-ink">{formatNumber(Math.round(animated))}</p>
      <p className="mt-2 text-[13px] text-faint">{sub}</p>
    </Card>
  );
}

export function DashboardPage() {
  const walletQ = useQuery({ queryKey: ["wallet"], queryFn: () => get<WalletT>("/wallet") });
  const containersQ = useQuery({ queryKey: ["containers"], queryFn: () => get<ContainerItem[] | { items: ContainerItem[] }>("/containers") });
  const usageQ = useQuery({ queryKey: ["ai-usage"], queryFn: () => get<AiUsageRow[] | { items: AiUsageRow[] }>("/ai/usage") });
  const txQ = useQuery({ queryKey: ["transactions"], queryFn: () => get<Transaction[] | { items: Transaction[] }>("/wallet/transactions?limit=10") });

  const containers = unwrapList(containersQ.data);
  const txs = unwrapList(txQ.data);
  const usage = unwrapList(usageQ.data);
  const balance = walletQ.data?.balance ?? 0;
  const activeContainers = containers.filter((c) => c.status.toLowerCase() === "running").length;
  const spending = useMemo(() => txs.filter((t) => t.status === "COMPLETED" && ["PURCHASE", "CONTAINER_USAGE", "AI_USAGE"].includes(t.type)).reduce((s, t) => s + t.amount, 0), [txs]);
  const aiCost = useMemo(() => usage.reduce((s, u) => s + (u.cost || 0), 0), [usage]);
  const aiTokens = useMemo(() => usage.reduce((s, u) => s + (u.input_tokens || 0) + (u.output_tokens || 0), 0), [usage]);

  const chartPoints = useMemo(() => {
    const days: Record<string, number> = {};
    for (let i = 13; i >= 0; i--) { const d = new Date(Date.now() - i * 86400000); days[d.toISOString().slice(0, 10)] = 0; }
    txs.forEach((t) => { const k = (t.created_at || "").slice(0, 10); if (k in days && ["PURCHASE", "CONTAINER_USAGE", "AI_USAGE"].includes(t.type)) days[k] += t.amount; });
    return Object.entries(days).map(([k, v]) => ({ label: new Date(k + "T00:00:00").toLocaleDateString("en-GB", { day: "numeric", month: "short" }), value: v }));
  }, [txs]);

  const loading = walletQ.isPending || containersQ.isPending;
  const error = walletQ.error || containersQ.error;

  if (loading) return <div className="space-y-4"><Skeleton className="h-8 w-56" /><div className="grid gap-4 md:grid-cols-4">{[0, 1, 2, 3].map((i) => <Skeleton key={i} className="h-32" />)}</div><Skeleton className="h-64" /></div>;
  if (error) return <EmptyState icon={<Wallet size={20} strokeWidth={1.5} />} title="Dashboard could not load" body={error instanceof Error ? error.message : "The API did not respond. Check that the backend is running and VITE_API_URL is set."} action={<Button onClick={() => { walletQ.refetch(); containersQ.refetch(); }}>Retry</Button>} />;

  const isNew = containers.length === 0 && txs.length === 0 && usage.length === 0;
  return (
    <div>
      <PageHeader title="Dashboard" body="Your wallet, containers, and AI usage in one place." action={<Link to="/app/topup"><Button><ArrowUpCircle size={16} strokeWidth={1.5} />Top up</Button></Link>} />
      {isNew && (
        <Card className="mb-6 border-accent/30 p-6">
          <h2 className="text-base font-medium">Welcome to Nexora</h2>
          <p className="mt-1.5 text-sm leading-6 text-muted">Your account is ready. Top up your wallet to deploy your first container or try the AI playground.</p>
          <div className="mt-4 flex flex-wrap gap-3"><Link to="/app/topup"><Button size="sm">Top up wallet</Button></Link><Link to="/app/deploy"><Button size="sm" variant="secondary">Deploy a container</Button></Link><Link to="/app/playground"><Button size="sm" variant="secondary">Open AI Playground</Button></Link></div>
        </Card>
      )}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Stat label="Available balance" value={balance} sub={`${walletQ.data?.currency || "IDR"} wallet`} />
        <CountStat label="Active containers" value={activeContainers} sub={`${containers.length} total containers`} />
        <Stat label="AI usage cost" value={aiCost} sub={`${formatNumber(aiTokens)} tokens recorded`} />
        <Stat label="Total spending" value={spending} sub="Completed purchases and usage" />
      </div>

      <div className="mt-4 grid gap-4 lg:grid-cols-3">
        <Card className="p-6 lg:col-span-2">
          <div className="flex items-center justify-between"><h2 className="text-base font-medium">Spending, last 14 days</h2><span className="font-mono text-xs text-muted">{formatIDR(spending)} total</span></div>
          <div className="mt-6"><UsageChart points={chartPoints} label="Spending over the last 14 days" /></div>
        </Card>
        <Card className="p-6">
          <h2 className="text-base font-medium">Containers</h2>
          {containers.length === 0 ? (
            <p className="mt-4 text-sm leading-6 text-muted">No containers yet. Deploy one from a template or a public image.</p>
          ) : (
            <ul className="mt-4 space-y-3">{containers.slice(0, 5).map((c) => (
              <li key={c.id} className="flex items-center justify-between gap-3 text-sm"><span className="flex min-w-0 items-center gap-2"><Boxes size={16} strokeWidth={1.5} className="shrink-0 text-muted" /><span className="truncate font-mono text-[13px]">{c.name}</span></span><Badge tone={statusTone(c.status)}>{c.status}</Badge></li>
            ))}</ul>
          )}
          <Link to="/app/containers" className="mt-6 inline-block text-sm text-accent hover:underline">View all containers</Link>
        </Card>
      </div>

      <Card className="mt-4 p-6">
        <div className="flex items-center justify-between"><h2 className="text-base font-medium">Recent transactions</h2><Link to="/app/transactions" className="text-sm text-accent hover:underline">View all</Link></div>
        {txs.length === 0 ? (
          <p className="mt-4 text-sm text-muted">No transactions yet. Top ups and purchases will appear here.</p>
        ) : (
          <ul className="mt-4 divide-y divide-line">
            {txs.slice(0, 6).map((t) => (
              <li key={t.id} className="flex items-center justify-between gap-4 py-3 text-sm">
                <span className="flex min-w-0 items-center gap-3"><Receipt size={16} strokeWidth={1.5} className="shrink-0 text-muted" /><span className="min-w-0"><span className="block truncate">{t.description || t.type}</span><span className="font-mono text-xs text-faint">{formatDate(t.created_at)} · {timeAgo(t.created_at)}</span></span></span>
                <span className="flex shrink-0 items-center gap-3"><Badge tone={statusTone(t.status)}>{t.status}</Badge><span className="tabular font-mono text-[13px]">{formatIDR(t.amount)}</span></span>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
