const BASE = (import.meta.env.VITE_API_URL as string | undefined)?.replace(/\/$/, "") || "http://localhost:8080/api/v1";

let accessToken: string | null = null;
export function setAccessToken(t: string | null) { accessToken = t; }
export function getAccessToken() { return accessToken; }

export class ApiException extends Error {
  status: number; code?: string;
  constructor(status: number, message: string, code?: string) { super(message); this.status = status; this.code = code; }
}

interface Envelope<T> { data?: T; error?: { message?: string; code?: string } | string }

async function parse<T>(res: Response): Promise<T> {
  const text = await res.text();
  let json: Envelope<T> | T | null = null;
  try { json = text ? JSON.parse(text) : null; } catch { json = null; }
  if (!res.ok) {
    const msg = (json as Envelope<T>)?.error
      ? typeof (json as Envelope<T>).error === "string" ? (json as Envelope<T>).error as string : ((json as Envelope<T>).error as { message?: string }).message
      : `Request failed (${res.status})`;
    throw new ApiException(res.status, msg || `Request failed (${res.status})`);
  }
  if (json && typeof json === "object" && "data" in (json as Record<string, unknown>)) return (json as Envelope<T>).data as T;
  return json as T;
}

let refreshing: Promise<boolean> | null = null;
async function tryRefresh(): Promise<boolean> {
  if (!refreshing) {
    refreshing = (async () => {
      try {
        const res = await fetch(`${BASE}/auth/refresh`, { method: "POST", credentials: "include", headers: { "Content-Type": "application/json" } });
        if (!res.ok) return false;
        const data = await parse<{ access_token?: string; token?: string }>(res);
        const tok = data?.access_token || data?.token || null;
        if (tok) setAccessToken(tok);
        return true;
      } catch { return false; } finally { refreshing = null; }
    })();
  }
  return refreshing;
}

export async function api<T>(path: string, init: RequestInit = {}, retried = false): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json", ...(init.headers as Record<string, string> | undefined) };
  if (accessToken) headers.Authorization = `Bearer ${accessToken}`;
  const res = await fetch(`${BASE}${path}`, { ...init, headers, credentials: "include" });
  if (res.status === 401 && !retried && !path.startsWith("/auth/")) {
    const ok = await tryRefresh();
    if (ok) return api<T>(path, init, true);
  }
  return parse<T>(res);
}
export const get = <T,>(p: string) => api<T>(p);
export const post = <T,>(p: string, body?: unknown) => api<T>(p, { method: "POST", body: body === undefined ? undefined : JSON.stringify(body) });
export const patch = <T,>(p: string, body?: unknown) => api<T>(p, { method: "PATCH", body: JSON.stringify(body) });
export const del = <T,>(p: string) => api<T>(p, { method: "DELETE" });
export function unwrapList<T>(v: T[] | { items?: T[]; data?: T[] } | null | undefined): T[] {
  if (!v) return [];
  if (Array.isArray(v)) return v;
  if (typeof v === "object") return (v as { items?: T[]; data?: T[] }).items || (v as { data?: T[] }).data || [];
  return [];
}
