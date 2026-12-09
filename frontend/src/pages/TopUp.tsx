import { useEffect, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { QrCode, CheckCircle2 } from "lucide-react";
import { get, post } from "../lib/api";
import { toast } from "../lib/store";
import { formatIDR } from "../lib/format";
import { Button, Card, Input, Label, PageHeader } from "../components/ui";
import { cn } from "../lib/cn";
import type { Payment, Transaction } from "../lib/types";

const AMOUNTS = [10000, 25000, 50000, 100000];
export function TopUpPage() {
  const qc = useQueryClient();
  const [amount, setAmount] = useState<number | null>(50000);
  const [custom, setCustom] = useState("");
  const [payment, setPayment] = useState<Payment | null>(null);
  const [txId, setTxId] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [done, setDone] = useState(false);

  const chosen = amount ?? (custom ? Number(custom) : 0);
  const paymentQ = useQuery({ queryKey: ["payment", payment?.id], queryFn: () => get<Payment>(`/payments/${payment!.id}`), enabled: !!payment?.id && !done, refetchInterval: 3000 });
  useEffect(() => {
    if (paymentQ.data?.status?.toLowerCase() === "completed" || paymentQ.data?.status?.toUpperCase() === "COMPLETED") {
      setDone(true);
      qc.invalidateQueries({ queryKey: ["wallet"] });
      toast.success("Top up completed", "Your wallet has been credited.");
    }
  }, [paymentQ.data, qc]);

  async function createTopUp() {
    if (!chosen || chosen < 10000) { setError("Minimum top up is Rp10.000."); return; }
    setError(""); setBusy(true);
    try {
      const tx = await post<Transaction>("/wallet/topups", { amount_idr: chosen });
      setTxId(tx.id);
      const pay = await post<Payment>("/payments/create", { transaction_id: tx.id });
      setPayment(pay);
      toast.info("Payment created", "Complete the payment to credit your wallet.");
    } catch (e) { setError(e instanceof Error ? e.message : "Top up failed"); }
    finally { setBusy(false); }
  }
  async function mockConfirm() {
    if (!payment) return;
    setBusy(true);
    try { await post("/payments/mock/confirm", { payment_id: payment.id, transaction_id: txId }); setDone(true); qc.invalidateQueries({ queryKey: ["wallet"] }); toast.success("Mock payment confirmed", "This is a development sandbox payment, not a real payment."); }
    catch (e) { setError(e instanceof Error ? e.message : "Mock confirm failed"); }
    finally { setBusy(false); }
  }
  const isMock = payment?.provider?.toLowerCase().includes("mock");

  if (done) return (
    <div>
      <PageHeader title="Top up" body="Payment completed." />
      <Card className="max-w-xl p-8 text-center">
        <CheckCircle2 size={28} strokeWidth={1.5} className="mx-auto text-success" />
        <h2 className="mt-4 text-lg font-medium">Wallet credited</h2>
        <p className="mt-2 text-sm text-muted">{formatIDR(chosen)} was added to your wallet exactly once.</p>
        <Button className="mt-6" onClick={() => { setPayment(null); setDone(false); setTxId(null); }}>Top up again</Button>
      </Card>
    </div>
  );

  return (
    <div>
      <PageHeader title="Top up" body="Add credit to your wallet. Minimum Rp10.000." />
      <div className="grid max-w-3xl gap-4">
        <Card className="p-6">
          <Label>Amount</Label>
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {AMOUNTS.map((a) => (
              <button key={a} onClick={() => { setAmount(a); setCustom(""); }} className={cn("h-12 rounded-lg border font-mono text-sm transition-colors", amount === a ? "border-accent/50 bg-accent/10 text-ink" : "border-line bg-elevated text-muted hover:text-ink")}>{formatIDR(a)}</button>
            ))}
          </div>
          <div className="mt-4"><Label htmlFor="custom">Custom amount (IDR)</Label><Input id="custom" type="number" min={10000} placeholder="e.g. 75000" value={custom} onChange={(e) => { setCustom(e.target.value); setAmount(null); }} /></div>
          <p className="mt-4 font-mono text-sm text-muted">Selected: <span className="text-ink">{formatIDR(chosen || 0)}</span>{payment && " · QRIS fee 0.7% + Rp300 applies at the provider"}</p>
          {error && <p className="mt-3 text-sm text-error">{error}</p>}
          <Button className="mt-6 w-full sm:w-auto" onClick={createTopUp} disabled={busy || !chosen}>{busy ? "Creating payment…" : "Create payment"}</Button>
        </Card>

        {payment && (
          <Card className="p-6">
            <h2 className="text-base font-medium">Complete payment</h2>
            <p className="mt-1.5 text-sm text-muted">Provider: <span className="font-mono text-[13px] text-ink">{payment.provider || "—"}</span> · Status: <span className="font-mono text-[13px] text-ink">{paymentQ.data?.status || payment.status}</span></p>
            {payment.payment_link_url && <a href={payment.payment_link_url} target="_blank" rel="noreferrer" className="mt-4 inline-block text-sm text-accent hover:underline">Open payment link</a>}
            {payment.payment_code && (
              <div className="mt-4 flex items-start gap-4 rounded-lg border border-line bg-bg p-4">
                <QrCode size={20} strokeWidth={1.5} className="mt-0.5 shrink-0 text-muted" />
                <div><p className="text-sm text-muted">QRIS payment code</p><p className="mt-1 break-all font-mono text-sm text-ink">{payment.payment_code}</p><p className="mt-1 text-xs text-faint">Scan or copy this code in the Sumopod sandbox checkout.</p></div>
              </div>
            )}
            {isMock && (
              <div className="mt-4 rounded-lg border border-warning/30 bg-warning/5 p-4">
                <p className="text-sm font-medium text-warning">Development sandbox — mock provider</p>
                <p className="mt-1 text-[13px] leading-6 text-muted">No real money moves here. Use the button below only in local development to simulate a completed payment.</p>
                <Button className="mt-3" variant="secondary" onClick={mockConfirm} disabled={busy}>{busy ? "Confirming…" : "Confirm mock payment (dev only)"}</Button>
              </div>
            )}
            {!isMock && <p className="mt-4 text-[13px] text-faint">Waiting for the provider webhook. This page polls the payment status every 3 seconds.</p>}
          </Card>
        )}
      </div>
    </div>
  );
}
