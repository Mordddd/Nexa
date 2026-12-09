import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router-dom";
import { Wallet as WalletIcon, ArrowUpCircle } from "lucide-react";
import { get, unwrapList } from "../lib/api";
import { formatIDR, formatDate, timeAgo, statusTone } from "../lib/format";
import { Button, Card, PageHeader, Skeleton, Badge, EmptyState } from "../components/ui";
import type { Wallet as WalletT, Transaction } from "../lib/types";

export function WalletPage() {
  const q = useQuery({ queryKey: ["wallet"], queryFn: () => get<WalletT>("/wallet") });
  const txQ = useQuery({ queryKey: ["transactions"], queryFn: () => get<Transaction[] | { items: Transaction[] }>("/wallet/transactions?limit=8") });
  if (q.isPending) return <Skeleton className="h-64" />;
  if (q.error || !q.data) return <EmptyState icon={<WalletIcon size={20} strokeWidth={1.5} />} title="Wallet could not load" body={q.error instanceof Error ? q.error.message : "The API did not respond."} action={<Button onClick={() => q.refetch()}>Retry</Button>} />;
  const w = q.data;
  const txs = unwrapList(txQ.data);
  const topups = txs.filter((t) => t.type === "TOPUP" && t.status === "COMPLETED").reduce((s, t) => s + t.amount, 0);
  const spending = txs.filter((t) => ["PURCHASE", "CONTAINER_USAGE", "AI_USAGE"].includes(t.type) && t.status === "COMPLETED").reduce((s, t) => s + t.amount, 0);
  return (
    <div>
      <PageHeader title="Wallet" body="Balance, top ups, and spending from your ledger." action={<Link to="/app/topup"><Button><ArrowUpCircle size={16} strokeWidth={1.5} />Top up</Button></Link>} />
      <div className="grid gap-4 sm:grid-cols-3">
        <Card className="p-6"><p className="text-sm text-muted">Current balance</p><p className="tabular mt-3 font-mono text-3xl">{formatIDR(w.balance)}</p><p className="mt-2 text-[13px] text-faint">{w.currency || "IDR"}</p></Card>
        <Card className="p-6"><p className="text-sm text-muted">Total top ups</p><p className="tabular mt-3 font-mono text-3xl">{formatIDR(w.total_topups ?? topups)}</p><p className="mt-2 text-[13px] text-faint">Completed top ups</p></Card>
        <Card className="p-6"><p className="text-sm text-muted">Total spending</p><p className="tabular mt-3 font-mono text-3xl">{formatIDR(w.total_spending ?? spending)}</p><p className="mt-2 text-[13px] text-faint">Purchases and usage</p></Card>
      </div>
      <Card className="mt-4 p-6">
        <div className="flex items-center justify-between"><h2 className="text-base font-medium">Recent transactions</h2><Link to="/app/transactions" className="text-sm text-accent hover:underline">View all</Link></div>
        {txs.length === 0 ? <p className="mt-4 text-sm text-muted">No transactions yet.</p> : (
          <ul className="mt-4 divide-y divide-line">{txs.map((t) => (
            <li key={t.id} className="flex items-center justify-between gap-4 py-3 text-sm">
              <span className="min-w-0"><span className="block truncate">{t.description || t.type}</span><span className="font-mono text-xs text-faint">{formatDate(t.created_at)} · {timeAgo(t.created_at)}</span></span>
              <span className="flex shrink-0 items-center gap-3"><Badge tone={statusTone(t.status)}>{t.status}</Badge><span className="tabular font-mono text-[13px]">{formatIDR(t.amount)}</span></span>
            </li>
          ))}</ul>
        )}
      </Card>
    </div>
  );
}

export function TransactionsPage() {
  const q = useQuery({ queryKey: ["transactions-all"], queryFn: () => get<Transaction[] | { items: Transaction[] }>("/wallet/transactions?limit=50") });
  if (q.isPending) return <div className="space-y-3">{[0, 1, 2].map((i) => <Skeleton key={i} className="h-16" />)}</div>;
  if (q.error) return <EmptyState icon={<WalletIcon size={20} strokeWidth={1.5} />} title="Transactions could not load" body={q.error instanceof Error ? q.error.message : "The API did not respond."} action={<Button onClick={() => q.refetch()}>Retry</Button>} />;
  const txs = unwrapList(q.data);
  return (
    <div>
      <PageHeader title="Transactions" body="Every entry is an immutable ledger record." />
      {txs.length === 0 ? <EmptyState icon={<WalletIcon size={20} strokeWidth={1.5} />} title="No transactions yet" body="Top ups, purchases, and usage charges will appear here." action={<Link to="/app/topup"><Button>Top up</Button></Link>} /> : (
        <Card className="p-6"><ul className="divide-y divide-line">{txs.map((t) => (
          <li key={t.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
            <span className="min-w-0"><span className="block truncate">{t.description || t.type}</span><span className="font-mono text-xs text-faint">{t.id.slice(0, 8)} · {formatDate(t.created_at)}</span></span>
            <span className="flex items-center gap-3"><span className="font-mono text-xs text-faint">{t.type}</span><Badge tone={statusTone(t.status)}>{t.status}</Badge><span className="tabular font-mono text-[13px]">{formatIDR(t.amount)}</span></span>
          </li>
        ))}</ul></Card>
      )}
    </div>
  );
}
