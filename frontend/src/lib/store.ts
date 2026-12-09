import { create } from "zustand";
import type { User } from "./types";
import { setAccessToken } from "./api";

interface AuthState { user: User | null; ready: boolean; setAuth: (u: User | null, token?: string | null) => void; clear: () => void; setReady: () => void }
export const useAuth = create<AuthState>()((set) => ({
  user: null, ready: false,
  setAuth: (user, token) => { if (token !== undefined) setAccessToken(token); set({ user, ready: true }); },
  clear: () => { setAccessToken(null); set({ user: null, ready: true }); },
  setReady: () => set({ ready: true }),
}));

export interface Toast { id: number; title: string; body?: string; tone: "success" | "error" | "info" }
interface ToastState { toasts: Toast[]; push: (t: Omit<Toast, "id">) => void; dismiss: (id: number) => void }
let toastId = 0;
export const useToasts = create<ToastState>()((set) => ({
  toasts: [],
  push: (t) => { const id = ++toastId; set((s) => ({ toasts: [...s.toasts, { ...t, id }] })); window.setTimeout(() => set((s) => ({ toasts: s.toasts.filter((x) => x.id !== id) })), 5000); },
  dismiss: (id) => set((s) => ({ toasts: s.toasts.filter((x) => x.id !== id) })),
}));
export const toast = {
  success: (title: string, body?: string) => useToasts.getState().push({ title, body, tone: "success" }),
  error: (title: string, body?: string) => useToasts.getState().push({ title, body, tone: "error" }),
  info: (title: string, body?: string) => useToasts.getState().push({ title, body, tone: "info" }),
};
