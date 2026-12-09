import { useEffect } from "react";
import { BrowserRouter, Routes, Route, Navigate, Outlet } from "react-router-dom";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { AnimatePresence, motion } from "framer-motion";
import { useAuth } from "./lib/store";
import { api } from "./lib/api";
import { Landing } from "./pages/Landing";
import { LoginPage, RegisterPage, ForgotPage, ResetPage } from "./pages/Auth";
import { AppShell } from "./components/AppShell";
import { Toaster } from "./components/Toaster";
import { DashboardPage } from "./pages/Dashboard";
import { ContainersPage, ContainerDetailPage } from "./pages/Containers";
import { DeployPage } from "./pages/Deploy";
import { TemplatesPage } from "./pages/Templates";
import { WalletPage, TransactionsPage } from "./pages/Wallet";
import { TopUpPage } from "./pages/TopUp";
import { PlaygroundPage, MarketplacePage, ApiKeysPage } from "./pages/Ai";
import { AdminPage } from "./pages/Admin";
import { ProfilePage, SettingsPage, NotificationsPage, DocsPage, NotFoundPage } from "./pages/Account";
import type { User } from "./lib/types";

const queryClient = new QueryClient({ defaultOptions: { queries: { staleTime: 15000, retry: 1, refetchOnWindowFocus: false } } });

function Page({ children }: { children: React.ReactNode }) {
  return <motion.div initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ duration: 0.35, ease: [0.22, 1, 0.36, 1] }}>{children}</motion.div>;
}

function RequireAuth() {
  const { user, ready, setAuth, clear } = useAuth();
  useEffect(() => {
    if (ready) return;
    (async () => {
      try {
        const me = await api<{ user: User; access_token?: string }>("/auth/refresh", { method: "POST" });
        if (me.user) setAuth(me.user, me.access_token || null);
        else clear();
      } catch { clear(); }
    })();
  }, [ready, setAuth, clear]);
  if (!ready) return <div className="flex min-h-screen items-center justify-center bg-bg text-sm text-muted">Loading…</div>;
  if (!user) return <Navigate to="/login" replace />;
  return <Outlet />;
}

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <AnimatePresence mode="wait">
          <Routes>
            <Route path="/" element={<Landing />} />
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/forgot-password" element={<ForgotPage />} />
            <Route path="/reset-password" element={<ResetPage />} />
            <Route element={<RequireAuth />}>
              <Route element={<AppShell />}>
                <Route path="/app" element={<Page><DashboardPage /></Page>} />
                <Route path="/app/containers" element={<Page><ContainersPage /></Page>} />
                <Route path="/app/containers/:id" element={<Page><ContainerDetailPage /></Page>} />
                <Route path="/app/deploy" element={<Page><DeployPage /></Page>} />
                <Route path="/app/templates" element={<Page><TemplatesPage /></Page>} />
                <Route path="/app/playground" element={<Page><PlaygroundPage /></Page>} />
                <Route path="/app/marketplace" element={<Page><MarketplacePage /></Page>} />
                <Route path="/app/api-keys" element={<Page><ApiKeysPage /></Page>} />
                <Route path="/app/wallet" element={<Page><WalletPage /></Page>} />
                <Route path="/app/topup" element={<Page><TopUpPage /></Page>} />
                <Route path="/app/transactions" element={<Page><TransactionsPage /></Page>} />
                <Route path="/app/profile" element={<Page><ProfilePage /></Page>} />
                <Route path="/app/settings" element={<Page><SettingsPage /></Page>} />
                <Route path="/app/notifications" element={<Page><NotificationsPage /></Page>} />
                <Route path="/app/docs" element={<Page><DocsPage /></Page>} />
              </Route>
              <Route path="/admin" element={<Page><AdminPage /></Page>} />
            </Route>
            <Route path="*" element={<NotFoundPage />} />
          </Routes>
        </AnimatePresence>
        <Toaster />
      </BrowserRouter>
    </QueryClientProvider>
  );
}
