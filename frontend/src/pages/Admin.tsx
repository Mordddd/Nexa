import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { Shield, Users, Receipt, Boxes, BarChart3 } from "lucide-react";
import { get, post, patch, unwrapList } from "../lib/api";
import { toast } from "../lib/store";
import { formatIDR, formatDate, formatNumber } from "../lib/format";
import { Button, Card, Input, Label, PageHeader, Skeleton, Badge } from "../components/ui";
import type { User, Transaction, ContainerItem, AdminAnalytics, Product } from "../lib/types";
import { useAuth } from "../lib/store";
import { Navigate } from "react-router-dom";

export function AdminPage() {
  const { user } = useAuth();
  const qc = useQueryClient();
  const [search, setSearch] = useState("");
  const [tab, setTab] = useState<"users" | "payments" | "containers" | "analytics" | "products">("users");
  const usersQ = useQuery({ queryKey: ["admin-users"], queryFn: () => get<User[] | { items: User[] }>("/admin/users"), enabled: tab === "users" });
  const txQ = useQuery({ queryKey: ["admin-tx"], queryFn: () => get<Transaction[] | { items: Transaction[] }>("/admin/transactions"), enabled: tab === "payments" });
  const contQ = useQuery({ queryKey: ["admin-containers"], queryFn: () => get<ContainerItem[] | { items: ContainerItem[] }>("/admin/containers"), enabled: tab === "containers" });
  const analyticsQ = useQuery({ queryKey: ["admin-analytics"], queryFn: () => get<AdminAnalytics>("/admin/analytics"), enabled: tab === "analytics" });
  const productsQ = useQuery({ queryKey: ["admin-products"], queryFn: () => get<Product[] | { items: Product[] }>("/marketplace/products"), enabled: tab === "products" });
  const [pName, setPName] = useState(""); const [pDesc, setPDesc] = useState(""); const [pPrice, setPPrice] = useState(""); const [pCat, setPCat] = useState("Chat Models");

  if (user && user.role !== "ADMIN") return <Navigate to="/app" replace />;
  const users = unwrapList(usersQ.data).filter((u) => !search || u.name.toLowerCase().includes(search.toLowerCase()) || u.email.toLowerCase().includes(search.toLowerCase()));
  const txs = unwrapList(txQ.data);
  const containers = unwrapList(contQ.data);
  const a = analyticsQ.data || {};
  const products = unwrapList(productsQ.data);

  const createProduct = useMutation({
    mutationFn: () => post("/admin/marketplace/products", { name: pName, description: pDesc, price: Number(pPrice), category: pCat, product_type: "pay-as-you-go", enabled: true }),
    onSuccess: () => { toast.success("Product created"); setPName(""); setPDesc(""); setPPrice(""); qc.invalidateQueries({ queryKey: ["admin-products"] }); },
    onError: (e) => toast.error("Create failed", e instanceof Error ? e.message : ""),
  });
  async function toggleProduct(p: Product) {
    try { await patch(`/admin/marketplace/products/${p.id}`, { enabled: !p.enabled }); toast.success(p.enabled ? "Product disabled" : "Product enabled"); qc.invalidateQueries({ queryKey: ["admin-products"] }); }
    catch (e) { toast.error("Update failed", e instanceof Error ? e.message : ""); }
  }

  const tabs = [{ k: "users", l: "Users", i: Users }, { k: "payments", l: "Payments", i: Receipt }, { k: "containers", l: "Containers", i: Boxes }, { k: "analytics", l: "Analytics", i: BarChart3 }, { k: "products", l: "Marketplace", i: Shield }] as const;
  return (
    <div>
      <PageHeader title="Admin" body="Platform administration. Admin actions are recorded in the audit log." />
      <div className="mb-6 flex flex-wrap gap-2">{tabs.map((t) => <button key={t.k} onClick={() => setTab(t.k)} className={tab === t.k ? "rounded-lg bg-accent px-3 py-1.5 text-[13px] font-medium text-white" : "rounded-lg border border-line bg-surface px-3 py-1.5 text-[13px] text-muted hover:text-ink"}>{t.l}</button>)}</div>

      {tab === "users" && (
        <Card className="p-6">
          <Input placeholder="Search users" value={search} onChange={(e) => setSearch(e.target.value)} aria-label="Search users" />
          {usersQ.isPending ? <Skeleton className="mt-4 h-32" /> : users.length === 0 ? <p className="mt-4 text-sm text-muted">No users found.</p> : (
            <ul className="mt-4 divide-y divide-line">{users.map((u) => (
              <li key={u.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm">
                <span><span className="block">{u.name}</span><span className="font-mono text-xs text-faint">{u.email} · {u.role} · {u.status || "active"}</span></span>
                <span className="font-mono text-xs text-faint">Joined {formatDate(u.created_at)}</span>
              </li>
            ))}</ul>
          )}
          <p className="mt-4 text-[13px] text-faint">Account suspension is handled through the backend admin API; the list above is read-only in this MVP build.</p>
        </Card>
      )}
      {tab === "payments" && (
        <Card className="p-6">{txQ.isPending ? <Skeleton className="h-32" /> : txs.length === 0 ? <p className="text-sm text-muted">No transactions yet.</p> : (
          <ul className="divide-y divide-line">{txs.map((t) => <li key={t.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm"><span>{t.description || t.type}<span className="block font-mono text-xs text-faint">{t.id.slice(0, 8)} · {formatDate(t.created_at)}</span></span><span className="flex items-center gap-3"><Badge>{t.status}</Badge><span className="tabular font-mono text-[13px]">{formatIDR(t.amount)}</span></span></li>)}</ul>
        )}</Card>
      )}
      {tab === "containers" && (
        <Card className="p-6">{contQ.isPending ? <Skeleton className="h-32" /> : containers.length === 0 ? <p className="text-sm text-muted">No containers deployed.</p> : (
          <ul className="divide-y divide-line">{containers.map((c) => <li key={c.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm"><span className="font-mono text-[13px]">{c.name} <span className="text-faint">· {c.image}</span></span><Badge>{c.status}</Badge></li>)}</ul>
        )}</Card>
      )}
      {tab === "analytics" && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {[["Total users", a.total_users], ["Active users", a.active_users], ["Total transactions", a.total_transactions], ["Total revenue (IDR)", a.total_revenue], ["Active containers", a.active_containers], ["AI usage", a.ai_usage]].map(([l, v]) => (
            <Card key={l as string} className="p-6"><p className="text-sm text-muted">{l}</p><p className="tabular mt-3 font-mono text-3xl">{typeof v === "number" ? formatNumber(v) : "—"}</p></Card>
          ))}
          {analyticsQ.isPending && <p className="text-sm text-muted">Loading analytics…</p>}
        </div>
      )}
      {tab === "products" && (
        <div className="grid gap-4">
          <Card className="p-6">
            <h2 className="text-base font-medium">Create product</h2>
            <div className="mt-4 grid gap-4 md:grid-cols-2">
              <div><Label htmlFor="p-name">Name</Label><Input id="p-name" value={pName} onChange={(e) => setPName(e.target.value)} /></div>
              <div><Label htmlFor="p-price">Price (IDR)</Label><Input id="p-price" type="number" value={pPrice} onChange={(e) => setPPrice(e.target.value)} /></div>
              <div className="md:col-span-2"><Label htmlFor="p-desc">Description</Label><Input id="p-desc" value={pDesc} onChange={(e) => setPDesc(e.target.value)} /></div>
              <div><Label htmlFor="p-cat">Category</Label><select id="p-cat" value={pCat} onChange={(e) => setPCat(e.target.value)} className="h-10 w-full rounded-lg border border-line bg-elevated px-3 text-sm">{["Chat Models", "Coding Assistants", "Image Generation", "Embeddings", "Speech-to-Text", "Text-to-Speech", "AI API Services", "AI Agents"].map((c) => <option key={c}>{c}</option>)}</select></div>
            </div>
            <Button className="mt-4" onClick={() => createProduct.mutate()} disabled={createProduct.isPending || !pName || !pPrice}>{createProduct.isPending ? "Creating…" : "Create product"}</Button>
          </Card>
          <Card className="p-6">
            <h2 className="text-base font-medium">Products</h2>
            {productsQ.isPending ? <Skeleton className="mt-4 h-24" /> : products.length === 0 ? <p className="mt-3 text-sm text-muted">No products yet.</p> : (
              <ul className="mt-4 divide-y divide-line">{products.map((p) => <li key={p.id} className="flex flex-wrap items-center justify-between gap-3 py-3 text-sm"><span>{p.name}<span className="block font-mono text-xs text-faint">{formatIDR(p.price)} · {p.category || ""}</span></span><Button size="sm" variant="secondary" onClick={() => toggleProduct(p)}>{p.enabled === false ? "Enable" : "Disable"}</Button></li>)}</ul>
            )}
          </Card>
        </div>
      )}
    </div>
  );
}
