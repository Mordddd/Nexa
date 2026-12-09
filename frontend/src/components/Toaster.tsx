import { X, CheckCircle2, AlertCircle, Info } from "lucide-react";
import { useToasts } from "../lib/store";
export function Toaster() {
  const { toasts, dismiss } = useToasts();
  return (
    <div className="fixed bottom-4 right-4 z-50 flex w-[calc(100vw-32px)] max-w-sm flex-col gap-2" role="status" aria-live="polite">
      {toasts.map((t) => (
        <div key={t.id} className="flex items-start gap-3 rounded-lg border border-line bg-elevated p-4 shadow-card">
          {t.tone === "success" ? <CheckCircle2 size={18} strokeWidth={1.5} className="mt-0.5 shrink-0 text-success" /> : t.tone === "error" ? <AlertCircle size={18} strokeWidth={1.5} className="mt-0.5 shrink-0 text-error" /> : <Info size={18} strokeWidth={1.5} className="mt-0.5 shrink-0 text-accent" />}
          <div className="min-w-0 flex-1"><p className="text-sm font-medium text-ink">{t.title}</p>{t.body && <p className="mt-0.5 text-[13px] text-muted">{t.body}</p>}</div>
          <button onClick={() => dismiss(t.id)} aria-label="Dismiss notification" className="text-muted hover:text-ink"><X size={16} strokeWidth={1.5} /></button>
        </div>
      ))}
    </div>
  );
}
