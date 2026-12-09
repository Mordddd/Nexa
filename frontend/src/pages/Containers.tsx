import { useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "react-router-dom";
import { Boxes, Play, Square, RotateCw, Trash2, Terminal } from "lucide-react";
import { get, post, del, unwrapList } from "../lib/api";
import { toast } from "../lib/store";
import { formatDateTime, timeAgo, statusTone } from "../lib/format";
import { Button, Card, PageHeader, Skeleton, Badge, EmptyState, StatusDot } from "../components/ui";
import type { ContainerItem, ContainerLog, ContainerUsagePoint } from "../lib/types";

export function ContainersPage() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ["containers"], queryFn: () => get<ContainerItem[] | { items: ContainerItem[] }>("/containers") });
  const [busy, setBusy] = useState<string | null>(null);
  async function act(id: string, action: "start" | "stop" | "restart") {
    setBusy(id + action);
    try { await post(`/containers/${id}/${action}`); toast.success(`Container ${action} requested`); qc.invalidateQueries({ queryKey: ["containers"] }); }
    catch (e) { toast.error("Action failed", e instanceof Error ? e.message : ""); }
    finally { setBusy(null); }
  }
  async function remove(id: string, name: string) {
    if (!window.confirm(`Delete container ${name}? This cannot be undone.`)) return;
    try { await del(`/containers/${id}`); toast.success("Container deleted"); qc.invalidateQueries({ queryKey: ["containers"] }); }
    catch (e) { toast.error("Delete failed", e instanceof Error ? e.message : ""); }
  }
  if (q.isPending) return <div className="space-y-4"><Skeleton className="h-8 w-56" />{[0, 1, 2].map((i) => <Skeleton key={i} className="h-20" />)}</div>;
  if (q.error) return <EmptyState icon={<Boxes size={20} strokeWidth={1.5} />} title="Containers could not load" body={q.error instanceof Error ? q.error.message : "The API did not respond."} action={<Button onClick={() => q.refetch()}>Retry</Button>} />;
  const list = unwrapList(q.data);
  return (
    <div>
      <PageHeader title="Containers" body={`${list.length} container${list.length === 1 ? "" : "s"} in your account.`} action={<Link to="/app/deploy"><Button>Deploy container</Button></Link>} />
      {list.length === 0 ? (
        <EmptyState icon={<Boxes size={20} strokeWidth={1.5} />} title="No containers yet" body="Deploy your first container from a template or a public Docker image." action={<Link to="/app/deploy"><Button>Deploy container</Button></Link>} />
      ) : (
        <div className="space-y-3">
          {list.map((c) => (
            <Card key={c.id} className="p-4 md:p-6">
              <div className="flex flex-wrap items-center gap-4">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-3"><Link to={`/app/containers/${c.id}`} className="font-mono text-[15px] text-ink hover:underline">{c.name}</Link><Badge tone={statusTone(c.status)}><StatusDot status={c.status} /></Badge></div>
                  <p className="mt-1.5 truncate font-mono text-xs text-muted">{c.image}{c.image_tag || c.tag ? `:${c.image_tag || c.tag}` : ""} · {typeof c.port_mapping === "string" ? c.port_mapping : c.port ? `:${c.port}` : ""} · created {formatDateTime(c.created_at)} ({timeAgo(c.created_at)})</p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <span className="mr-2 hidden font-mono text-xs text-faint lg:block">CPU {c.cpu_usage ?? "—"}% · MEM {c.memory_usage ?? "—"} MB</span>
                  <Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act(c.id, "start")}><Play size={14} strokeWidth={1.5} />Start</Button>
                  <Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act(c.id, "stop")}><Square size={14} strokeWidth={1.5} />Stop</Button>
                  <Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act(c.id, "restart")}><RotateCw size={14} strokeWidth={1.5} />Restart</Button>
                  <Link to={`/app/containers/${c.id}`}><Button size="sm" variant="secondary"><Terminal size={14} strokeWidth={1.5} />Logs</Button></Link>
                  <Button size="sm" variant="danger" disabled={busy !== null} onClick={() => remove(c.id, c.name)}><Trash2 size={14} strokeWidth={1.5} />Delete</Button>
                </div>
              </div>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}

export function ContainerDetailPage() {
  const { id } = useParams();
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ["container", id], queryFn: () => get<ContainerItem>(`/containers/${id}`) });
  const logsQ = useQuery({ queryKey: ["container-logs", id], queryFn: () => get<ContainerLog[] | { items: ContainerLog[] }>(`/containers/${id}/logs`), refetchInterval: 5000 });
  const usageQ = useQuery({ queryKey: ["container-usage", id], queryFn: () => get<ContainerUsagePoint[] | { items: ContainerUsagePoint[] }>(`/containers/${id}/usage`), refetchInterval: 10000 });
  const [busy, setBusy] = useState<string | null>(null);
  async function act(action: "start" | "stop" | "restart") {
    setBusy(action);
    try { await post(`/containers/${id}/${action}`); toast.success(`Container ${action} requested`); qc.invalidateQueries({ queryKey: ["container", id] }); }
    catch (e) { toast.error("Action failed", e instanceof Error ? e.message : ""); }
    finally { setBusy(null); }
  }
  if (q.isPending) return <Skeleton className="h-64" />;
  if (q.error || !q.data) return <EmptyState icon={<Boxes size={20} strokeWidth={1.5} />} title="Container not found" body={q.error instanceof Error ? q.error.message : "It may have been deleted."} action={<Link to="/app/containers"><Button variant="secondary">Back to containers</Button></Link>} />;
  const c = q.data;
  const logs = unwrapList(logsQ.data);
  const usage = unwrapList(usageQ.data);
  const latest = usage[usage.length - 1];
  return (
    <div>
      <PageHeader title={c.name} body={`${c.image}${c.image_tag ? `:${c.image_tag}` : ""} · created ${formatDateTime(c.created_at)}`} action={<div className="flex gap-2"><Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act("start")}>Start</Button><Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act("stop")}>Stop</Button><Button size="sm" variant="secondary" disabled={busy !== null} onClick={() => act("restart")}>Restart</Button></div>} />
      <div className="grid gap-4 md:grid-cols-4">
        <Card className="p-4"><p className="text-xs text-muted">Status</p><p className="mt-2 text-sm"><StatusDot status={c.status} /></p></Card>
        <Card className="p-4"><p className="text-xs text-muted">CPU usage</p><p className="tabular mt-2 font-mono text-lg">{latest ? `${latest.cpu_usage}%` : c.cpu_usage != null ? `${c.cpu_usage}%` : "—"}</p><p className="text-xs text-faint">Limit {c.cpu_limit ?? "—"} CPU</p></Card>
        <Card className="p-4"><p className="text-xs text-muted">Memory usage</p><p className="tabular mt-2 font-mono text-lg">{latest ? `${latest.memory_usage} MB` : c.memory_usage != null ? `${c.memory_usage} MB` : "—"}</p><p className="text-xs text-faint">Limit {c.memory_limit ?? "—"} MB</p></Card>
        <Card className="p-4"><p className="text-xs text-muted">Port</p><p className="tabular mt-2 font-mono text-lg">{typeof c.port_mapping === "string" ? c.port_mapping : c.port ?? "—"}</p><p className="text-xs text-faint">Runtime {c.runtime_id ? c.runtime_id.slice(0, 12) : "—"}</p></Card>
      </div>
      <Card className="mt-4 p-6">
        <div className="flex items-center justify-between"><h2 className="text-base font-medium">Logs</h2><span className="font-mono text-xs text-faint">refreshes every 5s</span></div>
        <div className="mt-4 max-h-80 overflow-y-auto rounded-lg bg-bg p-4 font-mono text-[13px] leading-6 text-muted">
          {logs.length === 0 ? <p>No logs yet.</p> : logs.map((l, i) => <p key={l.id || i}><span className="text-faint">{l.created_at ? timeAgo(l.created_at) : ""}</span> {l.message}</p>)}
        </div>
      </Card>
      <Card className="mt-4 p-6">
        <h2 className="text-base font-medium">Resource usage</h2>
        {usage.length === 0 ? <p className="mt-4 text-sm text-muted">No usage points recorded yet.</p> : (
          <ul className="mt-4 divide-y divide-line font-mono text-[13px]">{usage.slice(-10).map((u, i) => <li key={i} className="flex justify-between py-2 text-muted"><span>{formatDateTime(u.recorded_at)}</span><span>CPU {u.cpu_usage}% · MEM {u.memory_usage} MB</span></li>)}</ul>
        )}
      </Card>
    </div>
  );
}
