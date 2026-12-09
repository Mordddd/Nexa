import { useMemo, useState } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { useMutation } from "@tanstack/react-query";
import { post } from "../lib/api";
import { toast } from "../lib/store";
import { formatIDR } from "../lib/format";
import { Button, Card, Input, Label, PageHeader } from "../components/ui";
import { TEMPLATES } from "./Templates";
import { cn } from "../lib/cn";

type Form = { name: string; image: string; tag: string; cpu: number; memory: number; port: number; restart: string; envText: string };
const STEPS = ["Type", "Configure", "Review", "Cost", "Deploy"];

export function DeployPage() {
  const [params] = useSearchParams();
  const navigate = useNavigate();
  const preset = TEMPLATES.find((t) => t.name === params.get("template"));
  const [step, setStep] = useState(preset ? 1 : 0);
  const [kind, setKind] = useState<"template" | "image">(preset ? "template" : "template");
  const [templateName, setTemplateName] = useState(preset?.name || "Node.js");
  const [form, setForm] = useState<Form>(() => preset ? { name: `${preset.name.toLowerCase()}-app`, image: preset.image, tag: preset.tag, cpu: preset.cpu, memory: preset.memory, port: preset.port, restart: "unless-stopped", envText: "" } : { name: "my-app", image: "node", tag: "22-alpine", cpu: 1, memory: 512, port: 3000, restart: "unless-stopped", envText: "" });
  const [progress, setProgress] = useState<string[]>([]);
  const [error, setError] = useState("");

  const env = useMemo(() => {
    const out: Record<string, string> = {};
    form.envText.split("\n").forEach((line) => { const i = line.indexOf("="); if (i > 0) out[line.slice(0, i).trim()] = line.slice(i + 1).trim(); });
    return out;
  }, [form.envText]);
  const monthlyCost = Math.round(form.cpu * 25000 + (form.memory / 1024) * 15000);

  const deploy = useMutation({
    mutationFn: async () => {
      setProgress(["Validating configuration", "Reserving resources", "Pulling image"]);
      const res = await post<{ id: string }>("/containers", { name: form.name, image: form.image, image_tag: form.tag, cpu_limit: form.cpu, memory_limit: form.memory, port_mapping: String(form.port), restart_policy: form.restart, environment_variables: env });
      setProgress((p) => [...p, "Container created", "Starting container"]);
      return res;
    },
    onSuccess: (res) => { toast.success("Container deployed", `${form.name} is starting.`); navigate(`/app/containers/${res.id}`); },
    onError: (e) => setError(e instanceof Error ? e.message : "Deployment failed"),
  });

  function pickTemplate(name: string) {
    const t = TEMPLATES.find((x) => x.name === name);
    if (!t) return;
    setTemplateName(name);
    setForm((f) => ({ ...f, image: t.image, tag: t.tag, cpu: t.cpu, memory: t.memory, port: t.port }));
  }
  const set = <K extends keyof Form>(k: K, v: Form[K]) => setForm((f) => ({ ...f, [k]: v }));

  return (
    <div>
      <PageHeader title="Deploy a container" body="Five steps: type, configuration, review, cost, deploy." />
      <div className="mb-8 flex flex-wrap gap-2">
        {STEPS.map((s, i) => (
          <span key={s} className={cn("rounded-md border px-3 py-1.5 font-mono text-xs", i === step ? "border-accent/40 bg-accent/10 text-accent" : i < step ? "border-line bg-elevated text-muted" : "border-line bg-surface text-faint")}>{i + 1}. {s}</span>
        ))}
      </div>

      {step === 0 && (
        <Card className="p-6">
          <h2 className="text-base font-medium">Choose a deployment type</h2>
          <div className="mt-6 grid gap-4 md:grid-cols-2">
            <button onClick={() => { setKind("template"); setStep(1); }} className={cn("rounded-lg border p-6 text-left transition-colors", kind === "template" ? "border-accent/50 bg-elevated" : "border-line bg-surface hover:bg-elevated")}>
              <h3 className="font-medium">Predefined template</h3><p className="mt-1.5 text-sm leading-6 text-muted">Nginx, Node.js, Python, PostgreSQL, Redis, or a static web server, with approved images and limits.</p>
            </button>
            <button onClick={() => { setKind("image"); setStep(1); }} className={cn("rounded-lg border p-6 text-left transition-colors", kind === "image" ? "border-accent/50 bg-elevated" : "border-line bg-surface hover:bg-elevated")}>
              <h3 className="font-medium">Public Docker image</h3><p className="mt-1.5 text-sm leading-6 text-muted">Any public image from a registry. Images are validated; privileged containers are not allowed.</p>
            </button>
          </div>
        </Card>
      )}

      {step === 1 && (
        <Card className="p-6">
          <h2 className="text-base font-medium">Configure</h2>
          <div className="mt-6 grid gap-4 md:grid-cols-2">
            {kind === "template" && (
              <div className="md:col-span-2"><Label htmlFor="template">Template</Label>
                <select id="template" value={templateName} onChange={(e) => pickTemplate(e.target.value)} className="h-10 w-full rounded-lg border border-line bg-elevated px-3 text-sm">
                  {TEMPLATES.map((t) => <option key={t.name} value={t.name}>{t.name} — {t.image}:{t.tag}</option>)}
                </select></div>
            )}
            <div><Label htmlFor="name">Container name</Label><Input id="name" value={form.name} onChange={(e) => set("name", e.target.value)} /></div>
            <div><Label htmlFor="image">Docker image</Label><Input id="image" value={form.image} onChange={(e) => set("image", e.target.value)} /></div>
            <div><Label htmlFor="tag">Image tag</Label><Input id="tag" value={form.tag} onChange={(e) => set("tag", e.target.value)} /></div>
            <div><Label htmlFor="port">Port</Label><Input id="port" type="number" min={1} max={65535} value={form.port} onChange={(e) => set("port", Number(e.target.value))} /></div>
            <div><Label htmlFor="cpu">CPU limit (cores)</Label><Input id="cpu" type="number" min={0.25} max={4} step={0.25} value={form.cpu} onChange={(e) => set("cpu", Number(e.target.value))} /></div>
            <div><Label htmlFor="memory">Memory limit (MB)</Label><Input id="memory" type="number" min={128} max={8192} step={128} value={form.memory} onChange={(e) => set("memory", Number(e.target.value))} /></div>
            <div><Label htmlFor="restart">Restart policy</Label>
              <select id="restart" value={form.restart} onChange={(e) => set("restart", e.target.value)} className="h-10 w-full rounded-lg border border-line bg-elevated px-3 text-sm">
                <option value="unless-stopped">Unless stopped</option><option value="always">Always</option><option value="on-failure">On failure</option><option value="no">No</option>
              </select></div>
            <div className="md:col-span-2"><Label htmlFor="env">Environment variables (one KEY=value per line)</Label>
              <textarea id="env" rows={4} value={form.envText} onChange={(e) => set("envText", e.target.value)} placeholder={"NODE_ENV=production\nPORT=3000"} className="w-full rounded-lg border border-line bg-elevated p-3 font-mono text-sm placeholder:text-faint focus:border-accent focus:outline-none" /></div>
          </div>
          {error && <p className="mt-4 text-sm text-error">{error}</p>}
          <div className="mt-6 flex gap-3"><Button variant="secondary" onClick={() => setStep(0)}>Back</Button><Button onClick={() => { if (!form.name.trim()) { setError("Enter a container name."); return; } setError(""); setStep(2); }}>Review</Button></div>
        </Card>
      )}

      {step === 2 && (
        <Card className="p-6">
          <h2 className="text-base font-medium">Review configuration</h2>
          <dl className="mt-6 space-y-3 font-mono text-sm">
            {[["Name", form.name], ["Image", `${form.image}:${form.tag}`], ["CPU", `${form.cpu} cores`], ["Memory", `${form.memory} MB`], ["Port", String(form.port)], ["Restart", form.restart], ["Environment", Object.keys(env).length ? Object.keys(env).join(", ") : "none"]].map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4 border-b border-line pb-3"><dt className="text-muted">{k}</dt><dd className="text-right text-ink">{v}</dd></div>
            ))}
          </dl>
          <div className="mt-6 flex gap-3"><Button variant="secondary" onClick={() => setStep(1)}>Back</Button><Button onClick={() => setStep(3)}>See cost estimate</Button></div>
        </Card>
      )}

      {step === 3 && (
        <Card className="p-6">
          <h2 className="text-base font-medium">Estimated cost</h2>
          <p className="tabular mt-6 font-mono text-3xl">{formatIDR(monthlyCost)}<span className="text-base text-muted"> / month</span></p>
          <p className="mt-2 text-sm text-muted">Estimate only, from CPU ({form.cpu} cores) and memory ({form.memory} MB). Actual usage is billed from recorded container usage, and the charge appears in your wallet transactions.</p>
          <div className="mt-6 flex gap-3"><Button variant="secondary" onClick={() => setStep(2)}>Back</Button><Button onClick={() => setStep(4)}>Confirm deployment</Button></div>
        </Card>
      )}

      {step === 4 && (
        <Card className="p-6">
          <h2 className="text-base font-medium">Deploy</h2>
          {progress.length > 0 && (
            <ul className="mt-6 space-y-2 font-mono text-sm text-muted">{progress.map((p, i) => <li key={i}>· {p}</li>)}</ul>
          )}
          {error && <p className="mt-4 text-sm text-error">{error}</p>}
          <div className="mt-6 flex gap-3"><Button variant="secondary" onClick={() => setStep(3)} disabled={deploy.isPending}>Back</Button><Button onClick={() => deploy.mutate()} disabled={deploy.isPending}>{deploy.isPending ? "Deploying…" : "Deploy container"}</Button></div>
          <p className="mt-4 text-[13px] text-faint">Deployment runs on a controlled runtime with CPU, memory, and PID limits. No privileged containers and no host mounts.</p>
        </Card>
      )}
    </div>
  );
}
