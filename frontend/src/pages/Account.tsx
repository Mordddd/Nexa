import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Bell, BookOpen, User as UserIcon, Settings as SettingsIcon } from "lucide-react";
import { get, unwrapList } from "../lib/api";
import { useAuth } from "../lib/store";
import { formatDateTime, timeAgo } from "../lib/format";
import { Button, Card, PageHeader, Skeleton, EmptyState } from "../components/ui";
import type { NotificationItem } from "../lib/types";

export function ProfilePage() {
  const { user } = useAuth();
  return (
    <div>
      <PageHeader title="Profile" body="Your account details." />
      <Card className="max-w-xl p-6">
        <div className="flex items-center gap-4"><span className="flex h-12 w-12 items-center justify-center rounded-full bg-elevated font-mono text-lg text-accent">{(user?.name || "N").slice(0, 1).toUpperCase()}</span><div><p className="text-base font-medium">{user?.name}</p><p className="text-sm text-muted">{user?.email}</p></div></div>
        <dl className="mt-6 space-y-3 font-mono text-sm">
          <div className="flex justify-between"><dt className="text-muted">Role</dt><dd>{user?.role}</dd></div>
          <div className="flex justify-between"><dt className="text-muted">Email verified</dt><dd>{user?.email_verified_at ? formatDateTime(user.email_verified_at) : "Not verified"}</dd></div>
          <div className="flex justify-between"><dt className="text-muted">User ID</dt><dd className="truncate pl-4">{user?.id}</dd></div>
        </dl>
      </Card>
    </div>
  );
}
export function SettingsPage() {
  const [emailNotifs, setEmailNotifs] = useState(true);
  const [lowBalance, setLowBalance] = useState(true);
  return (
    <div>
      <PageHeader title="Settings" body="Preferences for your account. Changes here are stored locally in this MVP build." />
      <Card className="max-w-xl space-y-4 p-6">
        {[{ l: "Email notifications", d: "Top ups, deployments, and billing events.", v: emailNotifs, s: setEmailNotifs }, { l: "Low balance alerts", d: "Notify me when my wallet drops below Rp10.000.", v: lowBalance, s: setLowBalance }].map((r) => (
          <div key={r.l} className="flex items-center justify-between gap-4 border-b border-line pb-4 last:border-0 last:pb-0">
            <div><p className="text-sm font-medium">{r.l}</p><p className="mt-0.5 text-[13px] text-muted">{r.d}</p></div>
            <button role="switch" aria-checked={r.v} aria-label={r.l} onClick={() => r.s(!r.v)} className={r.v ? "h-6 w-11 rounded-full bg-accent p-0.5" : "h-6 w-11 rounded-full bg-elevated p-0.5"}><span className={r.v ? "ml-auto block h-5 w-5 rounded-full bg-white" : "block h-5 w-5 rounded-full bg-faint"} /></button>
          </div>
        ))}
      </Card>
    </div>
  );
}
export function NotificationsPage() {
  const q = useQuery({ queryKey: ["notifications"], queryFn: () => get<NotificationItem[] | { items: NotificationItem[] }>("/notifications").catch(() => [] as NotificationItem[]) });
  if (q.isPending) return <Skeleton className="h-48" />;
  const items = unwrapList(q.data);
  return (
    <div>
      <PageHeader title="Notifications" body="Top ups, deployments, and billing events." />
      {items.length === 0 ? <EmptyState icon={<Bell size={20} strokeWidth={1.5} />} title="No notifications" body="When something happens on your account, it will show up here." /> : (
        <Card className="p-6"><ul className="divide-y divide-line">{items.map((n) => <li key={n.id} className="py-3"><p className="text-sm font-medium">{n.title}</p><p className="mt-0.5 text-sm text-muted">{n.message}</p><p className="mt-1 font-mono text-xs text-faint">{timeAgo(n.created_at)}</p></li>)}</ul></Card>
      )}
    </div>
  );
}
export function DocsPage() {
  return (
    <div>
      <PageHeader title="Documentation" body="Nexora REST API, versioned under /api/v1." />
      <Card className="max-w-3xl space-y-6 p-6">
        <section><h2 className="text-base font-medium">Authentication</h2><p className="mt-2 text-sm leading-6 text-muted">Register and log in to receive a JWT access token (15 minutes). Refresh tokens rotate and are stored as HttpOnly cookies. Send the access token as an <code className="font-mono text-[13px] text-ink">Authorization: Bearer</code> header.</p></section>
        <section><h2 className="text-base font-medium">Endpoints</h2>
          <div className="mt-3 space-y-2 font-mono text-[13px] leading-6 text-muted">
            <p><span className="text-success">POST</span> /auth/register · /auth/login · /auth/refresh · /auth/logout</p>
            <p><span className="text-success">GET</span> /wallet · /wallet/transactions</p>
            <p><span className="text-success">POST</span> /wallet/topups · /payments/create</p>
            <p><span className="text-success">GET</span> /containers · <span className="text-success">POST</span> /containers · /containers/:id/start|stop|restart</p>
            <p><span className="text-success">GET</span> /ai/models · <span className="text-success">POST</span> /ai/chat · /ai/api-keys</p>
            <p><span className="text-success">GET</span> /marketplace/products · /marketplace/subscriptions</p>
          </div></section>
        <section><h2 className="text-base font-medium">Payments</h2><p className="mt-2 text-sm leading-6 text-muted">Top ups go through the Sumopod Managed Payment sandbox (QRIS, fee 0.7% + Rp300) when a Sumopod API key is configured on the backend, otherwise the mock provider in development. The mock confirm endpoint is development-only.</p></section>
        <section><h2 className="text-base font-medium">OpenAPI</h2><p className="mt-2 text-sm leading-6 text-muted">The backend serves the OpenAPI 3.1 document. Ask the backend owner for its URL, or see the root ARCHITECTURE.md in the repository.</p></section>
      </Card>
    </div>
  );
}
export function NotFoundPage() {
  return <EmptyState icon={<BookOpen size={20} strokeWidth={1.5} />} title="Page not found" body="The page you are looking for does not exist." action={<Button onClick={() => window.history.back()}>Go back</Button>} />;
}
export function AccountIcons() { return { UserIcon, SettingsIcon }; }
