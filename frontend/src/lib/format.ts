export function formatIDR(n: number): string {
  return "Rp" + Math.round(n).toLocaleString("id-ID");
}
export function formatNumber(n: number): string { return n.toLocaleString("en-US"); }
export function formatDate(s?: string): string {
  if (!s) return "—";
  const d = new Date(s);
  return Number.isNaN(d.getTime()) ? s : d.toLocaleDateString("en-GB", { day: "numeric", month: "short", year: "numeric" });
}
export function formatDateTime(s?: string): string {
  if (!s) return "—";
  const d = new Date(s);
  return Number.isNaN(d.getTime()) ? s : d.toLocaleString("en-GB", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
}
export function timeAgo(s?: string): string {
  if (!s) return "—";
  const d = new Date(s).getTime();
  if (Number.isNaN(d)) return s;
  const sec = Math.max(0, Math.floor((Date.now() - d) / 1000));
  if (sec < 60) return sec + "s ago";
  if (sec < 3600) return Math.floor(sec / 60) + "m ago";
  if (sec < 86400) return Math.floor(sec / 3600) + "h ago";
  return Math.floor(sec / 86400) + "d ago";
}
export function statusTone(s: string): "success" | "warning" | "error" | "muted" {
  const v = s.toLowerCase();
  if (["running", "completed", "active", "success", "paid"].includes(v)) return "success";
  if (["creating", "deploying", "pending", "starting"].includes(v)) return "warning";
  if (["failed", "error", "terminated", "cancelled", "suspended", "revoked"].includes(v)) return "error";
  return "muted";
}
