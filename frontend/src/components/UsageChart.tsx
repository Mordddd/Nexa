import { useMemo } from "react";
export function UsageChart({ points, label }: { points: { label: string; value: number }[]; label: string }) {
  const max = Math.max(1, ...points.map((p) => p.value));
  const path = useMemo(() => {
    if (points.length < 2) return "";
    const w = 560, h = 140, pad = 8;
    return points.map((p, i) => `${i === 0 ? "M" : "L"}${(pad + (i * (w - pad * 2)) / (points.length - 1)).toFixed(1)},${(h - pad - (p.value / max) * (h - pad * 2)).toFixed(1)}`).join(" ");
  }, [points, max]);
  if (points.length === 0) return <p className="py-12 text-center text-sm text-muted">No usage recorded yet.</p>;
  return (
    <div>
      <svg viewBox="0 0 560 140" className="w-full" role="img" aria-label={label}>
        <g stroke="rgba(245,247,255,0.08)"><line x1="0" y1="35" x2="560" y2="35" /><line x1="0" y1="70" x2="560" y2="70" /><line x1="0" y1="105" x2="560" y2="105" /></g>
        <path d={path} fill="none" stroke="#8B7CFF" strokeWidth="2" />
        {points.length > 0 && <circle cx={560 - 8} cy={140 - 8 - (points[points.length - 1].value / max) * 124} r="3.5" fill="#8B7CFF" />}
      </svg>
      <div className="mt-2 flex justify-between font-mono text-[11px] text-faint">
        <span>{points[0]?.label}</span><span>{points[Math.floor(points.length / 2)]?.label}</span><span>{points[points.length - 1]?.label}</span>
      </div>
    </div>
  );
}
