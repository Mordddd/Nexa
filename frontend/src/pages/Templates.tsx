import { Link } from "react-router-dom";
import { PageHeader, Card, Button } from "../components/ui";
export const TEMPLATES = [
  { name: "Nginx", image: "nginx", tag: "latest", desc: "Static web server and reverse proxy.", cpu: 0.5, memory: 256, port: 80 },
  { name: "Node.js", image: "node", tag: "22-alpine", desc: "JavaScript runtime for APIs and web apps.", cpu: 1, memory: 512, port: 3000 },
  { name: "Python", image: "python", tag: "3.12-slim", desc: "Python runtime for scripts and APIs.", cpu: 1, memory: 512, port: 8000 },
  { name: "PostgreSQL", image: "postgres", tag: "16-alpine", desc: "Isolated development database. Not for production data.", cpu: 1, memory: 1024, port: 5432 },
  { name: "Redis", image: "redis", tag: "7-alpine", desc: "Isolated development cache and queue.", cpu: 0.5, memory: 256, port: 6379 },
  { name: "Static web server", image: "nginx", tag: "alpine", desc: "Serve a static site from an Nginx image.", cpu: 0.25, memory: 128, port: 80 },
];
export function TemplatesPage() {
  return (
    <div>
      <PageHeader title="Templates" body="Approved images with sensible resource limits. Pick one to start a deployment." />
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {TEMPLATES.map((t) => (
          <Card key={t.name} className="flex flex-col p-6">
            <h2 className="font-mono text-base">{t.name}</h2>
            <p className="mt-2 flex-1 text-sm leading-6 text-muted">{t.desc}</p>
            <p className="mt-4 font-mono text-xs text-faint">{t.image}:{t.tag} · {t.cpu} CPU · {t.memory} MB · :{t.port}</p>
            <Link to={`/app/deploy?template=${encodeURIComponent(t.name)}`} className="mt-6"><Button variant="secondary" className="w-full">Deploy this template</Button></Link>
          </Card>
        ))}
      </div>
    </div>
  );
}
