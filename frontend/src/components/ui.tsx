import * as React from "react";
import { cn } from "../lib/cn";

export function Button({ className, variant = "primary", size = "md", ...props }: React.ButtonHTMLAttributes<HTMLButtonElement> & { variant?: "primary" | "secondary" | "ghost" | "danger"; size?: "sm" | "md" }) {
  return (
    <button
      className={cn(
        "inline-flex items-center justify-center gap-2 rounded-lg font-medium transition-colors transition-transform duration-150 focus-visible:outline-none disabled:opacity-50 disabled:pointer-events-none active:scale-[0.98]",
        size === "sm" ? "h-8 px-3 text-[13px]" : "h-10 px-4 text-sm",
        variant === "primary" && "bg-accent text-white hover:bg-accentDark",
        variant === "secondary" && "bg-elevated text-ink border border-line hover:bg-surface",
        variant === "ghost" && "text-muted hover:text-ink hover:bg-elevated",
        variant === "danger" && "bg-error/10 text-error border border-error/30 hover:bg-error/20",
        className,
      )}
      {...props}
    />
  );
}
export function Card({ className, ...props }: React.HTMLAttributes<HTMLDivElement>) {
  return <div className={cn("rounded-lg border border-line bg-surface shadow-card", className)} {...props} />;
}
export function Input({ className, ...props }: React.InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn("h-10 w-full rounded-lg border border-line bg-elevated px-3 text-sm text-ink placeholder:text-faint focus:border-accent focus:outline-none", className)} {...props} />;
}
export function Label({ className, ...props }: React.LabelHTMLAttributes<HTMLLabelElement>) {
  return <label className={cn("mb-2 block text-[13px] font-medium text-muted", className)} {...props} />;
}
export function Badge({ tone = "muted", children, className }: { tone?: "success" | "warning" | "error" | "muted" | "accent"; children: React.ReactNode; className?: string }) {
  const tones: Record<string, string> = {
    success: "bg-success/10 text-success border-success/25",
    warning: "bg-warning/10 text-warning border-warning/25",
    error: "bg-error/10 text-error border-error/25",
    muted: "bg-elevated text-muted border-line",
    accent: "bg-accent/10 text-accent border-accent/25",
  };
  return <span className={cn("inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 font-mono text-[11px]", tones[tone], className)}>{children}</span>;
}
export function StatusDot({ status }: { status: string }) {
  const tone = status.toLowerCase();
  const color = ["running", "completed", "active"].includes(tone) ? "bg-success" : ["creating", "deploying", "pending"].includes(tone) ? "bg-warning" : ["failed", "error", "terminated"].includes(tone) ? "bg-error" : "bg-faint";
  return <span className="inline-flex items-center gap-2"><span className={cn("h-2 w-2 rounded-full", color)} /><span className="capitalize">{status}</span></span>;
}
export function Skeleton({ className }: { className?: string }) {
  return <div className={cn("animate-pulse rounded-lg bg-elevated", className)} />;
}
export function FieldError({ msg }: { msg?: string }) {
  if (!msg) return null;
  return <p className="mt-1.5 text-[13px] text-error">{msg}</p>;
}
export function EmptyState({ icon, title, body, action }: { icon: React.ReactNode; title: string; body: string; action?: React.ReactNode }) {
  return (
    <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-line bg-surface px-6 py-16 text-center">
      <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-lg bg-elevated text-muted">{icon}</div>
      <h3 className="text-base font-medium text-ink">{title}</h3>
      <p className="mt-2 max-w-sm text-sm text-muted">{body}</p>
      {action && <div className="mt-6">{action}</div>}
    </div>
  );
}
export function PageHeader({ title, body, action }: { title: string; body?: string; action?: React.ReactNode }) {
  return (
    <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div><h1 className="text-2xl font-medium text-ink">{title}</h1>{body && <p className="mt-1 text-sm text-muted">{body}</p>}</div>
      {action}
    </div>
  );
}
