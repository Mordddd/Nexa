import { useState } from "react";
import { NavLink, Outlet, useNavigate, Link } from "react-router-dom";
import { LayoutDashboard, Boxes, Rocket, LayoutTemplate, Bot, Store, KeyRound, Wallet, ArrowUpCircle, Receipt, User, Settings, Bell, BookOpen, Shield, Menu, X, LogOut, ChevronLeft, ChevronRight, Hexagon } from "lucide-react";
import { useAuth, toast } from "../lib/store";
import { post } from "../lib/api";
import { cn } from "../lib/cn";

const SECTIONS: { label: string; items: { to: string; label: string; icon: typeof LayoutDashboard; admin?: boolean }[] }[] = [
  { label: "Overview", items: [{ to: "/app", label: "Dashboard", icon: LayoutDashboard }] },
  { label: "Infrastructure", items: [
    { to: "/app/containers", label: "Containers", icon: Boxes },
    { to: "/app/deploy", label: "Deployments", icon: Rocket },
    { to: "/app/templates", label: "Templates", icon: LayoutTemplate },
  ]},
  { label: "AI Platform", items: [
    { to: "/app/playground", label: "AI Playground", icon: Bot },
    { to: "/app/marketplace", label: "Marketplace", icon: Store },
    { to: "/app/api-keys", label: "API Keys", icon: KeyRound },
  ]},
  { label: "Billing", items: [
    { to: "/app/wallet", label: "Wallet", icon: Wallet },
    { to: "/app/topup", label: "Top Up", icon: ArrowUpCircle },
    { to: "/app/transactions", label: "Transactions", icon: Receipt },
  ]},
  { label: "Account", items: [
    { to: "/app/profile", label: "Profile", icon: User },
    { to: "/app/settings", label: "Settings", icon: Settings },
    { to: "/app/notifications", label: "Notifications", icon: Bell },
    { to: "/app/docs", label: "Documentation", icon: BookOpen },
  ]},
];

export function AppShell() {
  const { user, clear } = useAuth();
  const navigate = useNavigate();
  const [collapsed, setCollapsed] = useState(false);
  const [mobileOpen, setMobileOpen] = useState(false);
  const isAdmin = user?.role === "ADMIN";

  async function logout() {
    try { await post("/auth/logout"); } catch { /* session already ended */ }
    clear();
    toast.info("Logged out", "Your session has ended.");
    navigate("/login");
  }

  const nav = (
    <nav className="flex-1 overflow-y-auto px-3 py-4">
      {SECTIONS.map((s) => (
        <div key={s.label} className="mb-6">
          {!collapsed && <p className="mb-2 px-2 text-xs font-medium text-faint">{s.label}</p>}
          <ul className="space-y-0.5">
            {s.items.map((it) => (
              <li key={it.to}>
                <NavLink to={it.to} end={it.to === "/app"} onClick={() => setMobileOpen(false)}
                  className={({ isActive }) => cn("flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm transition-colors", isActive ? "bg-elevated text-ink" : "text-muted hover:bg-elevated hover:text-ink")}>
                  <it.icon size={16} strokeWidth={1.5} className="shrink-0" />
                  {!collapsed && <span className="truncate">{it.label}</span>}
                </NavLink>
              </li>
            ))}
          </ul>
        </div>
      ))}
      {isAdmin && (
        <div className="mb-6">
          {!collapsed && <p className="mb-2 px-2 text-xs font-medium text-faint">Administration</p>}
          <NavLink to="/admin" onClick={() => setMobileOpen(false)} className={({ isActive }) => cn("flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-sm transition-colors", isActive ? "bg-elevated text-ink" : "text-muted hover:bg-elevated hover:text-ink")}>
            <Shield size={16} strokeWidth={1.5} className="shrink-0" />{!collapsed && <span>Admin</span>}
          </NavLink>
        </div>
      )}
    </nav>
  );

  return (
    <div className="flex min-h-screen bg-bg">
      <aside className={cn("fixed inset-y-0 left-0 z-40 hidden flex-col border-r border-line bg-surface md:flex", collapsed ? "w-16" : "w-64")}>
        <div className="flex h-14 items-center gap-2 border-b border-line px-4">
          <Hexagon size={20} strokeWidth={1.5} className="shrink-0 text-accent" />
          {!collapsed && <Link to="/" className="text-base font-medium text-ink">Nexora</Link>}
          <button onClick={() => setCollapsed(!collapsed)} aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"} className="ml-auto text-muted hover:text-ink">
            {collapsed ? <ChevronRight size={16} strokeWidth={1.5} /> : <ChevronLeft size={16} strokeWidth={1.5} />}
          </button>
        </div>
        {nav}
        <div className="border-t border-line p-3">
          <div className="flex items-center gap-2.5 px-1.5">
            <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-elevated font-mono text-xs text-accent">{(user?.name || "N").slice(0, 1).toUpperCase()}</span>
            {!collapsed && <div className="min-w-0 flex-1"><p className="truncate text-sm text-ink">{user?.name}</p><p className="truncate text-xs text-faint">{user?.email}</p></div>}
            {!collapsed && <button onClick={logout} aria-label="Log out" className="text-muted hover:text-ink"><LogOut size={16} strokeWidth={1.5} /></button>}
          </div>
        </div>
      </aside>

      {mobileOpen && (
        <div className="fixed inset-0 z-50 bg-black/60 md:hidden" onClick={() => setMobileOpen(false)}>
          <aside className="flex h-full w-64 flex-col bg-surface" onClick={(e) => e.stopPropagation()}>
            <div className="flex h-14 items-center justify-between border-b border-line px-4">
              <span className="flex items-center gap-2 text-base font-medium"><Hexagon size={20} strokeWidth={1.5} className="text-accent" />Nexora</span>
              <button onClick={() => setMobileOpen(false)} aria-label="Close menu"><X size={18} strokeWidth={1.5} /></button>
            </div>
            {nav}
          </aside>
        </div>
      )}

      <div className={cn("flex min-w-0 flex-1 flex-col", collapsed ? "md:pl-16" : "md:pl-64")}>
        <header className="sticky top-0 z-30 flex h-14 items-center gap-4 border-b border-line bg-bg/95 px-4 backdrop-blur md:px-8">
          <button className="md:hidden" onClick={() => setMobileOpen(true)} aria-label="Open menu"><Menu size={18} strokeWidth={1.5} /></button>
          <span className="font-mono text-xs text-faint">nexora.cloud</span>
          <div className="ml-auto flex items-center gap-2">
            <Link to="/app/topup" className="hidden h-8 items-center rounded-lg bg-accent px-3 text-[13px] font-medium text-white sm:inline-flex">Top up</Link>
            <button onClick={logout} className="inline-flex h-8 items-center gap-2 rounded-lg border border-line px-3 text-[13px] text-muted hover:text-ink"><LogOut size={14} strokeWidth={1.5} />Log out</button>
          </div>
        </header>
        <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-8 md:px-8">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
